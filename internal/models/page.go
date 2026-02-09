package models

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// Page represents a screen in the mobile app.
type Page struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Route     string    `json:"route"`
	IsHome    bool      `json:"is_home"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Widgets   []Widget  `json:"widgets,omitempty"`
}

// CreatePageRequest is the payload for creating a page.
type CreatePageRequest struct {
	Name   string `json:"name"`
	Route  string `json:"route"`
	IsHome *bool  `json:"is_home"` // pointer to distinguish false from missing
}

// Validate checks required fields for creating a page.
func (r *CreatePageRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Route = strings.TrimSpace(r.Route)

	if r.Name == "" {
		return ValidationError("Page name is required")
	}
	if r.Route == "" {
		return ValidationError("Page route is required")
	}
	if !strings.HasPrefix(r.Route, "/") {
		return ValidationError("Page route must start with /")
	}
	return nil
}

// UpdatePageRequest is the payload for updating a page.
type UpdatePageRequest struct {
	Name   *string `json:"name"` // pointer so we can tell if it was sent
	Route  *string `json:"route"`
	IsHome *bool   `json:"is_home"`
}

// Validate checks fields for updating a page.
func (r *UpdatePageRequest) Validate() error {
	if r.Name != nil {
		trimmed := strings.TrimSpace(*r.Name)
		r.Name = &trimmed
		if trimmed == "" {
			return ValidationError("Page name cannot be empty")
		}
	}
	if r.Route != nil {
		trimmed := strings.TrimSpace(*r.Route)
		r.Route = &trimmed
		if trimmed == "" {
			return ValidationError("Page route cannot be empty")
		}
		if !strings.HasPrefix(trimmed, "/") {
			return ValidationError("Page route must start with /")
		}
	}
	return nil
}
