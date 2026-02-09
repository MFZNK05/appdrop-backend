package db

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MFZNK05/appdrop-backend/internal/models"
)

// PageRepo handles all page-related database operations.
type PageRepo struct {
	pool *pgxpool.Pool
}

// NewPageRepo creates a new PageRepo.
func NewPageRepo(pool *pgxpool.Pool) *PageRepo {
	return &PageRepo{pool: pool}
}

// List returns all pages (without widgets). Supports optional pagination.
// If page and limit are both 0, all pages are returned.
func (r *PageRepo) List(ctx context.Context, page, limit int) ([]models.Page, int, error) {
	// Get total count
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM pages`).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT id, name, route, is_home, created_at, updated_at
		 FROM pages ORDER BY created_at DESC`

	var args []any
	if page > 0 && limit > 0 {
		offset := (page - 1) * limit
		query += fmt.Sprintf(" LIMIT $1 OFFSET $2")
		args = append(args, limit, offset)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var pages []models.Page
	for rows.Next() {
		var p models.Page
		if err := rows.Scan(&p.ID, &p.Name, &p.Route, &p.IsHome, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		pages = append(pages, p)
	}

	if pages == nil {
		pages = []models.Page{} // return empty array, not null
	}
	return pages, total, rows.Err()
}

// GetByID returns a single page by ID (without widgets).
func (r *PageRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Page, error) {
	var p models.Page
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, route, is_home, created_at, updated_at
		 FROM pages WHERE id = $1`, id).
		Scan(&p.ID, &p.Name, &p.Route, &p.IsHome, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrPageNotFound
		}
		return nil, err
	}
	return &p, nil
}

// Create inserts a new page. Handles is_home constraint in a transaction.
func (r *PageRepo) Create(ctx context.Context, req *models.CreatePageRequest) (*models.Page, error) {
	isHome := false
	if req.IsHome != nil {
		isHome = *req.IsHome
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// If setting as home, unset current home page first
	if isHome {
		if _, err := tx.Exec(ctx, `UPDATE pages SET is_home = false, updated_at = now() WHERE is_home = true`); err != nil {
			return nil, err
		}
	}

	var p models.Page
	err = tx.QueryRow(ctx,
		`INSERT INTO pages (name, route, is_home)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, route, is_home, created_at, updated_at`,
		req.Name, req.Route, isHome).
		Scan(&p.ID, &p.Name, &p.Route, &p.IsHome, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err, "idx_pages_route") {
			return nil, models.ErrRouteExists
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &p, nil
}

// Update modifies an existing page. Handles is_home swap in a transaction.
func (r *PageRepo) Update(ctx context.Context, id uuid.UUID, req *models.UpdatePageRequest) (*models.Page, error) {
	// First check the page exists
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Apply updates to existing values
	name := existing.Name
	route := existing.Route
	isHome := existing.IsHome

	if req.Name != nil {
		name = *req.Name
	}
	if req.Route != nil {
		route = *req.Route
	}
	if req.IsHome != nil {
		isHome = *req.IsHome
	}

	// If setting as home, unset current home page first
	if isHome && !existing.IsHome {
		if _, err := tx.Exec(ctx, `UPDATE pages SET is_home = false, updated_at = now() WHERE is_home = true`); err != nil {
			return nil, err
		}
	}

	var p models.Page
	err = tx.QueryRow(ctx,
		`UPDATE pages SET name = $1, route = $2, is_home = $3, updated_at = now()
		 WHERE id = $4
		 RETURNING id, name, route, is_home, created_at, updated_at`,
		name, route, isHome, id).
		Scan(&p.ID, &p.Name, &p.Route, &p.IsHome, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err, "idx_pages_route") {
			return nil, models.ErrRouteExists
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &p, nil
}

// Delete removes a page by ID. Fails if the page is the home page.
func (r *PageRepo) Delete(ctx context.Context, id uuid.UUID) error {
	page, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if page.IsHome {
		return models.ErrCannotDeleteHome
	}

	_, err = r.pool.Exec(ctx, `DELETE FROM pages WHERE id = $1`, id)
	return err
}

// isUniqueViolation checks if a postgres error is a unique constraint violation.
func isUniqueViolation(err error, constraintName string) bool {
	// pgx wraps postgres errors; check error message for constraint name
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "23505") || strings.Contains(msg, constraintName)
}
