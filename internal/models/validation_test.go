package models

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// ─── CreatePageRequest ───

func TestCreatePageRequest_Valid(t *testing.T) {
	req := CreatePageRequest{Name: "Home", Route: "/home"}
	if err := req.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestCreatePageRequest_EmptyName(t *testing.T) {
	req := CreatePageRequest{Name: "", Route: "/home"}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for empty name")
	}
	assertValidationError(t, err, "Page name is required")
}

func TestCreatePageRequest_WhitespaceName(t *testing.T) {
	req := CreatePageRequest{Name: "   ", Route: "/home"}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for whitespace-only name")
	}
	assertValidationError(t, err, "Page name is required")
}

func TestCreatePageRequest_EmptyRoute(t *testing.T) {
	req := CreatePageRequest{Name: "Home", Route: ""}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for empty route")
	}
	assertValidationError(t, err, "Page route is required")
}

func TestCreatePageRequest_RouteNoSlash(t *testing.T) {
	req := CreatePageRequest{Name: "Home", Route: "home"}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for route without /")
	}
	assertValidationError(t, err, "Page route must start with /")
}

func TestCreatePageRequest_TrimsWhitespace(t *testing.T) {
	req := CreatePageRequest{Name: "  Home  ", Route: "  /home  "}
	if err := req.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if req.Name != "Home" {
		t.Errorf("expected trimmed name 'Home', got '%s'", req.Name)
	}
	if req.Route != "/home" {
		t.Errorf("expected trimmed route '/home', got '%s'", req.Route)
	}
}

// ─── UpdatePageRequest ───

func TestUpdatePageRequest_Valid(t *testing.T) {
	name := "Updated"
	req := UpdatePageRequest{Name: &name}
	if err := req.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestUpdatePageRequest_EmptyName(t *testing.T) {
	name := ""
	req := UpdatePageRequest{Name: &name}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for empty name")
	}
	assertValidationError(t, err, "Page name cannot be empty")
}

func TestUpdatePageRequest_EmptyRoute(t *testing.T) {
	route := ""
	req := UpdatePageRequest{Route: &route}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for empty route")
	}
	assertValidationError(t, err, "Page route cannot be empty")
}

func TestUpdatePageRequest_RouteNoSlash(t *testing.T) {
	route := "noslash"
	req := UpdatePageRequest{Route: &route}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for route without /")
	}
	assertValidationError(t, err, "Page route must start with /")
}

func TestUpdatePageRequest_NilFields(t *testing.T) {
	req := UpdatePageRequest{} // all nil — valid (no updates)
	if err := req.Validate(); err != nil {
		t.Errorf("expected no error for nil fields, got %v", err)
	}
}

// ─── CreateWidgetRequest ───

func TestCreateWidgetRequest_Valid(t *testing.T) {
	for _, wtype := range []string{"banner", "product_grid", "text", "image", "spacer"} {
		req := CreateWidgetRequest{Type: wtype}
		if err := req.Validate(); err != nil {
			t.Errorf("expected no error for type %q, got %v", wtype, err)
		}
	}
}

func TestCreateWidgetRequest_EmptyType(t *testing.T) {
	req := CreateWidgetRequest{Type: ""}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for empty type")
	}
	assertValidationError(t, err, "Widget type is required")
}

func TestCreateWidgetRequest_InvalidType(t *testing.T) {
	req := CreateWidgetRequest{Type: "carousel"}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for invalid type")
	}
	assertValidationError(t, err, "Widget type must be one of: banner, product_grid, text, image, spacer")
}

func TestCreateWidgetRequest_ValidConfig(t *testing.T) {
	raw := json.RawMessage(`{"title": "Hello"}`)
	req := CreateWidgetRequest{Type: "banner", Config: &raw}
	if err := req.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestCreateWidgetRequest_InvalidConfig(t *testing.T) {
	raw := json.RawMessage(`{invalid json}`)
	req := CreateWidgetRequest{Type: "banner", Config: &raw}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for invalid JSON config")
	}
	assertValidationError(t, err, "Widget config must be valid JSON")
}

func TestCreateWidgetRequest_NilConfig(t *testing.T) {
	req := CreateWidgetRequest{Type: "spacer", Config: nil}
	if err := req.Validate(); err != nil {
		t.Errorf("expected no error for nil config, got %v", err)
	}
}

// ─── UpdateWidgetRequest ───

func TestUpdateWidgetRequest_ValidType(t *testing.T) {
	wtype := "text"
	req := UpdateWidgetRequest{Type: &wtype}
	if err := req.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestUpdateWidgetRequest_EmptyType(t *testing.T) {
	wtype := ""
	req := UpdateWidgetRequest{Type: &wtype}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for empty type")
	}
	assertValidationError(t, err, "Widget type cannot be empty")
}

func TestUpdateWidgetRequest_InvalidType(t *testing.T) {
	wtype := "slider"
	req := UpdateWidgetRequest{Type: &wtype}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for invalid type")
	}
}

func TestUpdateWidgetRequest_InvalidConfig(t *testing.T) {
	raw := json.RawMessage(`not json`)
	req := UpdateWidgetRequest{Config: &raw}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for invalid config")
	}
	assertValidationError(t, err, "Widget config must be valid JSON")
}

func TestUpdateWidgetRequest_NilFields(t *testing.T) {
	req := UpdateWidgetRequest{}
	if err := req.Validate(); err != nil {
		t.Errorf("expected no error for nil fields, got %v", err)
	}
}

// ─── ReorderRequest ───

func TestReorderRequest_Valid(t *testing.T) {
	req := ReorderRequest{WidgetIDs: []uuid.UUID{uuid.New(), uuid.New()}}
	if err := req.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestReorderRequest_Empty(t *testing.T) {
	req := ReorderRequest{WidgetIDs: []uuid.UUID{}}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for empty widget_ids")
	}
	assertValidationError(t, err, "widget_ids is required and must not be empty")
}

func TestReorderRequest_Nil(t *testing.T) {
	req := ReorderRequest{WidgetIDs: nil}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for nil widget_ids")
	}
}

func TestReorderRequest_Duplicates(t *testing.T) {
	id := uuid.New()
	req := ReorderRequest{WidgetIDs: []uuid.UUID{id, id}}
	err := req.Validate()
	if err == nil {
		t.Fatal("expected error for duplicate IDs")
	}
	assertValidationError(t, err, "Duplicate widget ID in reorder list")
}

// ─── Helper ───

func assertValidationError(t *testing.T, err error, expectedMsg string) {
	t.Helper()
	appErr, ok := err.(*AppError)
	if !ok {
		t.Fatalf("expected *AppError, got %T", err)
	}
	if appErr.Code != "VALIDATION_ERROR" {
		t.Errorf("expected code VALIDATION_ERROR, got %s", appErr.Code)
	}
	if appErr.Status != 400 {
		t.Errorf("expected status 400, got %d", appErr.Status)
	}
	if appErr.Message != expectedMsg {
		t.Errorf("expected message %q, got %q", expectedMsg, appErr.Message)
	}
}
