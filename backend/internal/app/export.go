package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dadi/rigit/internal/httpx"
)

func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "json"
	}

	projects, err := h.q.ListAllProjectsForExport(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not export data")
		return
	}
	tasks, err := h.q.ListAllTasksForExport(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not export data")
		return
	}
	knowledge, err := h.q.ListAllKnowledgeForExport(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not export data")
		return
	}
	tags, err := h.q.ListTags(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not export data")
		return
	}

	projectViews := make([]projectView, 0, len(projects))
	for _, row := range projects {
		projectViews = append(projectViews, mapProject(row))
	}
	taskViews := make([]taskView, 0, len(tasks))
	for _, row := range tasks {
		item, err := h.mapTask(r, user.ID, row.ID, row.ProjectID, row.Title, row.Description, row.Status, row.Priority, row.DueDate, row.CompletedAt, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not export data")
			return
		}
		taskViews = append(taskViews, item)
	}
	knowledgeViews := make([]knowledgeView, 0, len(knowledge))
	for _, row := range knowledge {
		item, err := h.mapKnowledge(r, user.ID, row.ID, row.ProjectID, row.Type, row.Title, row.Content, row.SourceUrl, row.IsPinned, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not export data")
			return
		}
		knowledgeViews = append(knowledgeViews, item)
	}

	if format == "markdown" {
		var b strings.Builder
		b.WriteString("# RigIT export\n\n")
		b.WriteString("## Projects\n\n")
		for _, project := range projectViews {
			fmt.Fprintf(&b, "### %s\n\nStatus: %s\n\n", project.Name, project.Status)
			if project.Description != nil {
				fmt.Fprintf(&b, "%s\n\n", *project.Description)
			}
		}
		b.WriteString("## Tasks\n\n")
		for _, task := range taskViews {
			mark := " "
			if task.Status == "done" {
				mark = "x"
			}
			fmt.Fprintf(&b, "- [%s] %s (%s, %s)\n", mark, task.Title, task.Status, task.Priority)
			if task.Description != nil {
				fmt.Fprintf(&b, "  %s\n", *task.Description)
			}
		}
		b.WriteString("\n## Knowledge\n\n")
		for _, item := range knowledgeViews {
			fmt.Fprintf(&b, "### %s\n\nType: %s\n\n", item.Title, item.Type)
			if item.SourceURL != nil {
				fmt.Fprintf(&b, "Source: %s\n\n", *item.SourceURL)
			}
			if item.Content != nil {
				fmt.Fprintf(&b, "%s\n\n", *item.Content)
			}
		}
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="rigit-export.md"`)
		_, _ = w.Write([]byte(b.String()))
		return
	}

	payload := map[string]any{
		"exported_at": time.Now().UTC().Format(time.RFC3339),
		"projects":    projectViews,
		"tasks":       taskViews,
		"knowledge":   knowledgeViews,
		"tags":        mapTags(tags),
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="rigit-export.json"`)
	_ = json.NewEncoder(w).Encode(payload)
}
