package db

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MFZNK05/appdrop-backend/internal/models"
)

// WidgetRepo handles all widget-related database operations.
type WidgetRepo struct {
	pool *pgxpool.Pool
}

// NewWidgetRepo creates a new WidgetRepo.
func NewWidgetRepo(pool *pgxpool.Pool) *WidgetRepo {
	return &WidgetRepo{pool: pool}
}

// ListByPageID returns all widgets for a given page, ordered by position.
// If widgetType is non-empty, filters by that type.
func (r *WidgetRepo) ListByPageID(ctx context.Context, pageID uuid.UUID, widgetType string) ([]models.Widget, error) {
	query := `SELECT id, page_id, type, position, config, created_at, updated_at
		 FROM widgets WHERE page_id = $1`
	args := []any{pageID}

	if widgetType != "" {
		query += ` AND type = $2`
		args = append(args, widgetType)
	}

	query += ` ORDER BY position ASC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var widgets []models.Widget
	for rows.Next() {
		var w models.Widget
		if err := rows.Scan(&w.ID, &w.PageID, &w.Type, &w.Position, &w.Config, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		widgets = append(widgets, w)
	}

	if widgets == nil {
		widgets = []models.Widget{} // return empty array, not null
	}
	return widgets, rows.Err()
}

// GetByID returns a single widget by ID.
func (r *WidgetRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Widget, error) {
	var w models.Widget
	err := r.pool.QueryRow(ctx,
		`SELECT id, page_id, type, position, config, created_at, updated_at
		 FROM widgets WHERE id = $1`, id).
		Scan(&w.ID, &w.PageID, &w.Type, &w.Position, &w.Config, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrWidgetNotFound
		}
		return nil, err
	}
	return &w, nil
}

// Create inserts a new widget for a page. Auto-assigns the next position.
func (r *WidgetRepo) Create(ctx context.Context, pageID uuid.UUID, req *models.CreateWidgetRequest) (*models.Widget, error) {
	// Get next position
	var nextPos int
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(MAX(position), -1) + 1 FROM widgets WHERE page_id = $1`, pageID).
		Scan(&nextPos)
	if err != nil {
		return nil, err
	}

	var w models.Widget
	err = r.pool.QueryRow(ctx,
		`INSERT INTO widgets (page_id, type, position, config)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, page_id, type, position, config, created_at, updated_at`,
		pageID, req.Type, nextPos, req.Config).
		Scan(&w.ID, &w.PageID, &w.Type, &w.Position, &w.Config, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

// Update modifies an existing widget.
func (r *WidgetRepo) Update(ctx context.Context, id uuid.UUID, req *models.UpdateWidgetRequest) (*models.Widget, error) {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	widgetType := existing.Type
	config := existing.Config

	if req.Type != nil {
		widgetType = *req.Type
	}
	if req.Config != nil {
		config = req.Config
	}

	var w models.Widget
	err = r.pool.QueryRow(ctx,
		`UPDATE widgets SET type = $1, config = $2, updated_at = now()
		 WHERE id = $3
		 RETURNING id, page_id, type, position, config, created_at, updated_at`,
		widgetType, config, id).
		Scan(&w.ID, &w.PageID, &w.Type, &w.Position, &w.Config, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

// Delete removes a widget by ID.
func (r *WidgetRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM widgets WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return models.ErrWidgetNotFound
	}
	return nil
}

// Reorder updates the position of widgets for a page in a single transaction.
// widgetIDs must contain all widget IDs belonging to that page, in the desired order.
func (r *WidgetRepo) Reorder(ctx context.Context, pageID uuid.UUID, widgetIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Verify all widget IDs belong to this page
	var count int
	err = tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM widgets WHERE page_id = $1`, pageID).
		Scan(&count)
	if err != nil {
		return err
	}

	if count != len(widgetIDs) {
		return models.ValidationError("widget_ids must contain all widgets for this page")
	}

	// Verify each widget ID belongs to this page
	for _, wid := range widgetIDs {
		var exists bool
		err := tx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM widgets WHERE id = $1 AND page_id = $2)`,
			wid, pageID).Scan(&exists)
		if err != nil {
			return err
		}
		if !exists {
			return models.ValidationError("Widget " + wid.String() + " does not belong to this page")
		}
	}

	// Update positions
	for i, wid := range widgetIDs {
		_, err := tx.Exec(ctx,
			`UPDATE widgets SET position = $1, updated_at = now() WHERE id = $2`,
			i, wid)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
