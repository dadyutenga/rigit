package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/dadyutenga/rigit/internal/app"
	"github.com/dadyutenga/rigit/internal/auth"
	"github.com/dadyutenga/rigit/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	pool       *pgxpool.Pool
	auth       *auth.Handler
	service    *auth.Service
	app        *app.Handler
	origins    []string
	apiLimiter *auth.RateLimiter
}

func New(pool *pgxpool.Pool, authHandler *auth.Handler, service *auth.Service, origins []string, store storage.Store, opts app.Options, apiLimit int, apiWindow time.Duration) *Server {
	if apiLimit <= 0 {
		apiLimit = 600
	}
	if apiWindow <= 0 {
		apiWindow = time.Minute
	}
	return &Server{
		pool:       pool,
		auth:       authHandler,
		service:    service,
		app:        app.NewHandler(pool, store, opts),
		origins:    origins,
		apiLimiter: auth.NewRateLimiter(apiLimit, apiWindow),
	}
}

func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(s.securityHeaders)
	r.Use(s.cors)
	r.Use(s.logRequests)

	r.Get("/health", s.health)
	r.Get("/ready", s.ready)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(s.rateLimit)
		r.Use(auth.CSRF)

		r.Get("/auth/csrf", s.auth.CSRF)
		r.Get("/auth/setup-status", s.auth.SetupStatus)
		r.Post("/auth/setup", s.auth.Setup)
		r.Post("/auth/login", s.auth.Login)
		r.Post("/auth/forgot-password", s.auth.ForgotPassword)
		r.Post("/auth/reset-password", s.auth.ResetPassword)
		r.Post("/auth/logout", s.auth.Logout)
		r.With(auth.OptionalAuth(s.service)).Get("/calendar.ics", s.app.CalendarICS)

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireAuth(s.service))
			r.Get("/auth/me", s.auth.Me)

			r.Get("/projects", s.app.ListProjects)
			r.Post("/projects", s.app.CreateProject)
			r.Get("/projects/{id}", s.app.GetProject)
			r.Patch("/projects/{id}", s.app.UpdateProject)
			r.Delete("/projects/{id}", s.app.DeleteProject)
			r.Post("/projects/{id}/restore", s.app.RestoreProject)

			r.Get("/tasks", s.app.ListTasks)
			r.Post("/tasks", s.app.CreateTask)
			r.Get("/tasks/{id}", s.app.GetTask)
			r.Patch("/tasks/{id}", s.app.UpdateTask)
			r.Delete("/tasks/{id}", s.app.DeleteTask)
			r.Post("/tasks/{id}/restore", s.app.RestoreTask)

			r.Get("/knowledge", s.app.ListKnowledge)
			r.Post("/knowledge", s.app.CreateKnowledge)
			r.Post("/knowledge/voice", s.app.CreateKnowledgeVoice)
			r.Get("/knowledge/{id}", s.app.GetKnowledge)
			r.Patch("/knowledge/{id}", s.app.UpdateKnowledge)
			r.Delete("/knowledge/{id}", s.app.DeleteKnowledge)
			r.Post("/knowledge/{id}/restore", s.app.RestoreKnowledge)
			r.Post("/knowledge/{id}/voice", s.app.AddKnowledgeVoice)
			r.Delete("/knowledge/{id}/voice/{fileId}", s.app.DeleteKnowledgeVoice)

			r.Get("/tags", s.app.ListTags)
			r.Post("/tags", s.app.CreateTag)
			r.Delete("/tags/{id}", s.app.DeleteTag)

			r.Get("/search", s.app.Search)
			r.Get("/dashboard", s.app.Dashboard)
			r.Get("/archive", s.app.Archive)
			r.Get("/export", s.app.Export)
			r.Get("/calendar", s.app.Calendar)
			r.Post("/calendar-feed", s.app.RotateCalendarFeed)
			r.Delete("/calendar-feed", s.app.RevokeCalendarFeed)
			r.Get("/preferences", s.app.GetPreferences)
			r.Patch("/preferences", s.app.UpdatePreferences)
			r.Post("/digest/test", s.app.TestDigest)
			r.Get("/today", s.app.Today)
			r.Get("/recommendations", s.app.Recommendations)
			r.Get("/tokens", s.app.ListTokens)
			r.Post("/tokens", s.app.CreateToken)
			r.Delete("/tokens/{id}", s.app.DeleteToken)

			r.Get("/folders", s.app.ListFolders)
			r.Post("/folders", s.app.CreateFolder)
			r.Patch("/folders/{id}", s.app.UpdateFolder)
			r.Delete("/folders/{id}", s.app.DeleteFolder)

			r.Get("/files", s.app.ListFiles)
			r.Post("/files", s.app.UploadFiles)
			r.Get("/files/{id}", s.app.GetFile)
			r.Patch("/files/{id}", s.app.UpdateFile)
			r.Delete("/files/{id}", s.app.DeleteFile)
			r.Post("/files/{id}/restore", s.app.RestoreFile)
			r.Get("/files/{id}/download", s.app.DownloadFile)
			r.Get("/files/{id}/preview", s.app.PreviewFile)
			r.Get("/files/{id}/thumb", s.app.ThumbFile)
			r.Get("/files/{id}/text", s.app.FileText)
			r.Post("/files/{id}/links", s.app.LinkFile)

			r.Get("/knowledge/{id}/versions", s.app.KnowledgeVersions)
			r.Post("/knowledge/{id}/versions/restore", s.app.RestoreKnowledgeVersion)
			r.Get("/knowledge/{id}/links", s.app.KnowledgeLinks)

			r.Get("/tasks/{id}/checklist", s.app.ListChecklist)
			r.Post("/tasks/{id}/checklist", s.app.AddChecklistItem)
			r.Patch("/checklist/{itemId}", s.app.UpdateChecklistItem)
			r.Delete("/checklist/{itemId}", s.app.DeleteChecklistItem)
			r.Get("/tasks/{id}/events", s.app.TaskEvents)
			r.Get("/tasks/{id}/subtasks", s.app.ListSubtasks)

			r.Get("/journal", s.app.GetJournal)
			r.Put("/journal", s.app.SaveJournal)
			r.Get("/reading", s.app.ListReading)
			r.Post("/reading", s.app.CreateReading)
			r.Patch("/reading/{id}", s.app.UpdateReading)
			r.Delete("/reading/{id}", s.app.DeleteReading)
			r.Get("/goals", s.app.ListGoals)
			r.Post("/goals", s.app.CreateGoal)
			r.Patch("/goals/{id}", s.app.UpdateGoal)
			r.Delete("/goals/{id}", s.app.DeleteGoal)
			r.Post("/goals/{id}/milestones", s.app.AddMilestone)
			r.Patch("/milestones/{itemId}", s.app.UpdateMilestone)
			r.Get("/templates", s.app.ListTemplates)
			r.Post("/templates", s.app.CreateTemplate)
			r.Delete("/templates/{id}", s.app.DeleteTemplate)
			r.Get("/reminders", s.app.ListReminders)
			r.Post("/reminders", s.app.CreateReminder)
			r.Patch("/reminders/{id}", s.app.UpdateReminder)
			r.Delete("/reminders/{id}", s.app.DeleteReminder)
			r.Get("/activity", s.app.Activity)
			r.Get("/trash", s.app.Trash)
			r.Get("/analytics", s.app.Analytics)
			r.Get("/storage", s.app.StorageStatus)
			r.Post("/import", s.app.ImportWorkspace)
		})
	})

	return r
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		Error(w, http.StatusServiceUnavailable, "not_ready", "Database is unavailable")
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) cors(next http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(s.origins))
	for _, origin := range s.origins {
		allowed[origin] = struct{}{}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if _, ok := allowed[origin]; ok {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token, Authorization, If-Match")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.apiLimiter.Allow(auth.ClientIP(r)) {
			Error(w, http.StatusTooManyRequests, "rate_limited", "Too many requests. Try again later.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", middleware.GetReqID(r.Context()),
		)
	})
}
