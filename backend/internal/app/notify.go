package app

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	njiwamail "github.com/dadyutenga/rigit/internal/mail"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Scheduler struct {
	pool *pgxpool.Pool
	mail *njiwamail.Client
}

func NewScheduler(pool *pgxpool.Pool, mail *njiwamail.Client) *Scheduler {
	return &Scheduler{pool: pool, mail: mail}
}

func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	s.tick(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.tick(ctx)
		}
	}
}

func (s *Scheduler) tick(ctx context.Context) {
	if err := s.deliverReminders(ctx); err != nil {
		slog.Error("deliver reminders", "err", err)
	}
	if err := s.deliverDigests(ctx, time.Now().UTC()); err != nil {
		slog.Error("deliver digests", "err", err)
	}
}

func (s *Scheduler) deliverReminders(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `
		SELECT r.id, r.user_id, r.title, r.remind_at, r.delivery_attempts, u.email, u.reminder_emails_enabled
		FROM reminders r
		JOIN users u ON u.id = r.user_id
		WHERE r.is_done = FALSE
		  AND r.notified_at IS NULL
		  AND COALESCE(r.snoozed_until, r.remind_at) <= NOW()
		  AND (r.next_attempt_at IS NULL OR r.next_attempt_at <= NOW())
		ORDER BY r.remind_at
		LIMIT 50`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type due struct {
		id, userID pgtype.UUID
		title      string
		remind     time.Time
		attempts   int
		email      string
		enabled    bool
	}
	items := []due{}
	for rows.Next() {
		var item due
		var remind pgtype.Timestamptz
		if err := rows.Scan(&item.id, &item.userID, &item.title, &remind, &item.attempts, &item.email, &item.enabled); err != nil {
			return err
		}
		item.remind = remind.Time
		items = append(items, item)
	}
	rows.Close()

	for _, item := range items {
		if !item.enabled || s.mail == nil || !s.mail.Ready() {
			_, _ = s.pool.Exec(ctx, `
				UPDATE reminders
				SET notified_at = NOW(), notify_via = 'in_app', delivery_error = NULL
				WHERE id = $1 AND notified_at IS NULL`, item.id)
			continue
		}
		idem := fmt.Sprintf("reminder:%s:%d", uuidText(item.id), item.remind.Unix())
		_, err := s.mail.SendText(ctx, item.email, "Reminder: "+item.title, "Reminder: "+item.title+"\nDue "+item.remind.UTC().Format(time.RFC3339), idem)
		if err != nil {
			delay := time.Duration(1<<min(item.attempts, 5)) * time.Minute
			_, _ = s.pool.Exec(ctx, `
				UPDATE reminders
				SET delivery_attempts = delivery_attempts + 1,
				    delivery_error = $2,
				    next_attempt_at = NOW() + $3::interval
				WHERE id = $1 AND notified_at IS NULL`, item.id, err.Error(), fmt.Sprintf("%d seconds", int(delay.Seconds())))
			continue
		}
		_, _ = s.pool.Exec(ctx, `
			UPDATE reminders
			SET notified_at = NOW(), notify_via = 'email', delivery_error = NULL, next_attempt_at = NULL
			WHERE id = $1 AND notified_at IS NULL`, item.id)
	}
	return nil
}

func (s *Scheduler) deliverDigests(ctx context.Context, now time.Time) error {
	rows, err := s.pool.Query(ctx, `
		SELECT id, email, timezone, daily_digest_time, last_digest_sent_date
		FROM users
		WHERE daily_digest_enabled = TRUE`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type person struct {
		id       pgtype.UUID
		email    string
		timezone string
		clock    string
		last     pgtype.Date
	}
	people := []person{}
	for rows.Next() {
		var item person
		if err := rows.Scan(&item.id, &item.email, &item.timezone, &item.clock, &item.last); err != nil {
			return err
		}
		people = append(people, item)
	}
	rows.Close()

	for _, item := range people {
		loc, err := time.LoadLocation(item.timezone)
		if err != nil {
			loc = time.UTC
		}
		local := now.In(loc)
		if local.Format("15:04") < item.clock {
			continue
		}
		today := local.Format("2006-01-02")
		if item.last.Valid && item.last.Time.Format("2006-01-02") == today {
			continue
		}
		body, err := s.digestBody(ctx, item.id, today)
		if err != nil {
			return err
		}
		if s.mail != nil && s.mail.Ready() {
			if _, err := s.mail.SendText(ctx, item.email, "RigIT daily digest", body, "digest:"+uuidText(item.id)+":"+today); err != nil {
				slog.Error("send digest", "err", err)
				continue
			}
		}
		_, _ = s.pool.Exec(ctx, `
			UPDATE users SET last_digest_sent_date = $2
			WHERE id = $1 AND (last_digest_sent_date IS NULL OR last_digest_sent_date < $2)`, item.id, today)
	}
	return nil
}

func (s *Scheduler) digestBody(ctx context.Context, userID pgtype.UUID, today string) (string, error) {
	var b strings.Builder
	b.WriteString("Daily digest for " + today + "\n\n")
	writeLines := func(title, query string, args ...any) error {
		rows, err := s.pool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		b.WriteString(title + "\n")
		count := 0
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				return err
			}
			b.WriteString("- " + line + "\n")
			count++
		}
		if count == 0 {
			b.WriteString("- none\n")
		}
		b.WriteString("\n")
		return rows.Err()
	}
	if err := writeLines("Overdue tasks", `
		SELECT title FROM tasks
		WHERE user_id = $1 AND archived_at IS NULL AND deleted_at IS NULL AND status <> 'done'
		  AND due_date IS NOT NULL AND due_date < $2::date
		ORDER BY due_date LIMIT 20`, userID, today); err != nil {
		return "", err
	}
	if err := writeLines("Due today", `
		SELECT title FROM tasks
		WHERE user_id = $1 AND archived_at IS NULL AND deleted_at IS NULL AND status <> 'done' AND due_date = $2::date
		ORDER BY title LIMIT 20`, userID, today); err != nil {
		return "", err
	}
	if err := writeLines("Reminders", `
		SELECT title FROM reminders
		WHERE user_id = $1 AND is_done = FALSE AND COALESCE(snoozed_until, remind_at)::date = $2::date
		ORDER BY remind_at LIMIT 20`, userID, today); err != nil {
		return "", err
	}
	if err := writeLines("Upcoming milestones", `
		SELECT g.title || ': ' || m.title
		FROM goal_milestones m
		JOIN goals g ON g.id = m.goal_id
		WHERE g.user_id = $1 AND g.status = 'active' AND m.is_done = FALSE
		ORDER BY g.target_date NULLS LAST, m.position
		LIMIT 20`, userID); err != nil {
		return "", err
	}
	return b.String(), nil
}

func uuidText(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return fmt.Sprintf("%x", id.Bytes)
}
