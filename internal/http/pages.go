package http

import (
	"net/http"
	"strconv"

	"github.com/MFZNK05/appdrop-backend/internal/db"
	"github.com/MFZNK05/appdrop-backend/internal/models"
)

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	Pages   *db.PageRepo
	Widgets *db.WidgetRepo
}

// HandleListPages handles GET /pages
// Supports optional pagination via ?page=1&limit=10
func (h *Handler) HandleListPages(w http.ResponseWriter, r *http.Request) {
	// Parse optional pagination params
	pageNum := 0 // 0 means no pagination
	limit := 0

	if p := r.URL.Query().Get("page"); p != "" {
		val, err := strconv.Atoi(p)
		if err != nil || val < 1 {
			writeError(w, models.ValidationError("page must be a positive integer"))
			return
		}
		pageNum = val
	}
	if l := r.URL.Query().Get("limit"); l != "" {
		val, err := strconv.Atoi(l)
		if err != nil || val < 1 {
			writeError(w, models.ValidationError("limit must be a positive integer"))
			return
		}
		limit = val
	}

	// Default limit when page is specified but limit is not
	if pageNum > 0 && limit == 0 {
		limit = 10
	}

	pages, total, err := h.Pages.List(r.Context(), pageNum, limit)
	if err != nil {
		writeError(w, err)
		return
	}

	// If pagination was requested, include metadata
	if pageNum > 0 {
		writeJSON(w, http.StatusOK, map[string]any{
			"data":  pages,
			"page":  pageNum,
			"limit": limit,
			"total": total,
		})
		return
	}

	writeJSON(w, http.StatusOK, pages)
}

// HandleGetPage handles GET /pages/{id} — returns page with its widgets.
func (h *Handler) HandleGetPage(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	page, err := h.Pages.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}

	// Fetch widgets for this page, optionally filtered by type
	widgetType := r.URL.Query().Get("widget_type")
	if widgetType != "" && !models.ValidWidgetTypes[widgetType] {
		writeError(w, models.ValidationError("widget_type must be one of: banner, product_grid, text, image, spacer"))
		return
	}

	widgets, err := h.Widgets.ListByPageID(r.Context(), id, widgetType)
	if err != nil {
		writeError(w, err)
		return
	}
	page.Widgets = widgets

	writeJSON(w, http.StatusOK, page)
}

// HandleCreatePage handles POST /pages
func (h *Handler) HandleCreatePage(w http.ResponseWriter, r *http.Request) {
	var req models.CreatePageRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, err)
		return
	}

	page, err := h.Pages.Create(r.Context(), &req)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, page)
}

// HandleUpdatePage handles PUT /pages/{id}
func (h *Handler) HandleUpdatePage(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	var req models.UpdatePageRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, err)
		return
	}

	page, err := h.Pages.Update(r.Context(), id, &req)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, page)
}

// HandleDeletePage handles DELETE /pages/{id}
func (h *Handler) HandleDeletePage(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.Pages.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "Page deleted successfully"})
}
