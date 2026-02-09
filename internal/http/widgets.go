package http

import (
	"net/http"

	"github.com/MFZNK05/appdrop-backend/internal/models"
)

// HandleCreateWidget handles POST /pages/{id}/widgets
func (h *Handler) HandleCreateWidget(w http.ResponseWriter, r *http.Request) {
	pageID, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	// Verify the page exists
	if _, err := h.Pages.GetByID(r.Context(), pageID); err != nil {
		writeError(w, err)
		return
	}

	var req models.CreateWidgetRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, err)
		return
	}

	widget, err := h.Widgets.Create(r.Context(), pageID, &req)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, widget)
}

// HandleUpdateWidget handles PUT /widgets/{id}
func (h *Handler) HandleUpdateWidget(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	var req models.UpdateWidgetRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, err)
		return
	}

	widget, err := h.Widgets.Update(r.Context(), id, &req)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, widget)
}

// HandleDeleteWidget handles DELETE /widgets/{id}
func (h *Handler) HandleDeleteWidget(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.Widgets.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "Widget deleted successfully"})
}

// HandleReorderWidgets handles POST /pages/{id}/widgets/reorder
func (h *Handler) HandleReorderWidgets(w http.ResponseWriter, r *http.Request) {
	pageID, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}

	// Verify the page exists
	if _, err := h.Pages.GetByID(r.Context(), pageID); err != nil {
		writeError(w, err)
		return
	}

	var req models.ReorderRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, err)
		return
	}

	if err := h.Widgets.Reorder(r.Context(), pageID, req.WidgetIDs); err != nil {
		writeError(w, err)
		return
	}

	// Return the reordered widgets
	widgets, err := h.Widgets.ListByPageID(r.Context(), pageID, "")
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, widgets)
}
