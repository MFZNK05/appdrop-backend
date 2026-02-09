package http

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/MFZNK05/appdrop-backend/internal/db"
)

// NewRouter creates and configures a gorilla/mux router with all routes.
func NewRouter(pageRepo *db.PageRepo, widgetRepo *db.WidgetRepo) *mux.Router {
	h := &Handler{
		Pages:   pageRepo,
		Widgets: widgetRepo,
	}

	r := mux.NewRouter()

	// Middleware
	r.Use(RecoveryMiddleware)
	r.Use(LoggingMiddleware)

	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}).Methods("GET")

	// Page routes
	r.HandleFunc("/pages", h.HandleListPages).Methods("GET")
	r.HandleFunc("/pages", h.HandleCreatePage).Methods("POST")
	r.HandleFunc("/pages/{id}", h.HandleGetPage).Methods("GET")
	r.HandleFunc("/pages/{id}", h.HandleUpdatePage).Methods("PUT")
	r.HandleFunc("/pages/{id}", h.HandleDeletePage).Methods("DELETE")

	// Widget routes nested under pages
	r.HandleFunc("/pages/{id}/widgets", h.HandleCreateWidget).Methods("POST")
	r.HandleFunc("/pages/{id}/widgets/reorder", h.HandleReorderWidgets).Methods("POST")

	// Widget routes (top-level for update/delete)
	r.HandleFunc("/widgets/{id}", h.HandleUpdateWidget).Methods("PUT")
	r.HandleFunc("/widgets/{id}", h.HandleDeleteWidget).Methods("DELETE")

	return r
}
