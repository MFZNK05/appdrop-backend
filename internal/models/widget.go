package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Allowed widget types.
var ValidWidgetTypes = map[string]bool{
	"banner":       true,
	"product_grid": true,
	"text":         true,
	"image":        true,
	"spacer":       true,
}

// Widget represents a UI component on a page.
type Widget struct {
	ID        uuid.UUID        `json:"id"`
	PageID    uuid.UUID        `json:"page_id"`
	Type      string           `json:"type"`
	Position  int              `json:"position"`
	Config    *json.RawMessage `json:"config,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

// CreateWidgetRequest is the payload for adding a widget to a page.
type CreateWidgetRequest struct {
	Type   string           `json:"type"`
	Config *json.RawMessage `json:"config,omitempty"`
}

// Validate checks required fields for creating a widget.
func (r *CreateWidgetRequest) Validate() error {
	if r.Type == "" {
		return ValidationError("Widget type is required")
	}
	if !ValidWidgetTypes[r.Type] {
		return ValidationError("Widget type must be one of: banner, product_grid, text, image, spacer")
	}
	if r.Config != nil {
		if !json.Valid([]byte(*r.Config)) {
			return ValidationError("Widget config must be valid JSON")
		}
	}
	return nil
}

// UpdateWidgetRequest is the payload for updating a widget.
type UpdateWidgetRequest struct {
	Type   *string          `json:"type"`
	Config *json.RawMessage `json:"config"`
}

// Validate checks fields for updating a widget.
func (r *UpdateWidgetRequest) Validate() error {
	if r.Type != nil {
		if *r.Type == "" {
			return ValidationError("Widget type cannot be empty")
		}
		if !ValidWidgetTypes[*r.Type] {
			return ValidationError("Widget type must be one of: banner, product_grid, text, image, spacer")
		}
	}
	if r.Config != nil {
		if !json.Valid([]byte(*r.Config)) {
			return ValidationError("Widget config must be valid JSON")
		}
	}
	return nil
}

// ReorderRequest is the payload for reordering widgets.
type ReorderRequest struct {
	WidgetIDs []uuid.UUID `json:"widget_ids"`
}

// Validate checks the reorder request.
func (r *ReorderRequest) Validate() error {
	if len(r.WidgetIDs) == 0 {
		return ValidationError("widget_ids is required and must not be empty")
	}
	// Check for duplicates
	seen := make(map[uuid.UUID]bool)
	for _, id := range r.WidgetIDs {
		if seen[id] {
			return ValidationError("Duplicate widget ID in reorder list")
		}
		seen[id] = true
	}
	return nil
}
