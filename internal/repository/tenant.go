// Package repository provides database access for the Harnasuraya platform.
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/harnasuraya/platform/internal/core"
)

// TenantRepo handles tenant (school) database operations
type TenantRepo struct {
	db *sql.DB
}

// NewTenantRepo creates a new tenant repository
func NewTenantRepo(db *sql.DB) *TenantRepo {
	return &TenantRepo{db: db}
}

// setTenantContext sets the current tenant for RLS
func setTenantContext(ctx context.Context, db *sql.DB, tenantID string) error {
	_, err := db.ExecContext(ctx, "SET app.current_tenant = $1", tenantID)
	return err
}

// GetByID retrieves a tenant by ID
func (r *TenantRepo) GetByID(ctx context.Context, id uuid.UUID) (*core.Tenant, error) {
	query := `
		SELECT id, name, subdomain, plan, settings, created_at, updated_at
		FROM tenants
		WHERE id = $1
	`
	
	var tenant core.Tenant
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tenant.ID,
		&tenant.Name,
		&tenant.Subdomain,
		&tenant.Plan,
		&tenant.Settings,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("tenant not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}
	
	return &tenant, nil
}

// GetBySubdomain retrieves a tenant by subdomain
func (r *TenantRepo) GetBySubdomain(ctx context.Context, subdomain string) (*core.Tenant, error) {
	query := `
		SELECT id, name, subdomain, plan, settings, created_at, updated_at
		FROM tenants
		WHERE subdomain = $1
	`
	
	var tenant core.Tenant
	err := r.db.QueryRowContext(ctx, query, subdomain).Scan(
		&tenant.ID,
		&tenant.Name,
		&tenant.Subdomain,
		&tenant.Plan,
		&tenant.Settings,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("tenant not found: %s", subdomain)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}
	
	return &tenant, nil
}

// Create creates a new tenant
func (r *TenantRepo) Create(ctx context.Context, tenant *core.Tenant) error {
	query := `
		INSERT INTO tenants (name, subdomain, plan, settings)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	
	return r.db.QueryRowContext(ctx, query,
		tenant.Name,
		tenant.Subdomain,
		tenant.Plan,
		tenant.Settings,
	).Scan(&tenant.ID, &tenant.CreatedAt, &tenant.UpdatedAt)
}

// UserRepo handles user database operations
type UserRepo struct {
	db *sql.DB
}

// NewUserRepo creates a new user repository
func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

// ListByTenant retrieves all users for a tenant with pagination
func (r *UserRepo) ListByTenant(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]core.User, error) {
	// Set tenant context for RLS
	if err := setTenantContext(ctx, r.db, tenantID.String()); err != nil {
		return nil, err
	}
	
	query := `
		SELECT id, tenant_id, email, name, role, xp_total, avatar_inventory, created_at, updated_at
		FROM users
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	
	rows, err := r.db.QueryContext(ctx, query, tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()
	
	var users []core.User
	for rows.Next() {
		var user core.User
		err := rows.Scan(
			&user.ID,
			&user.TenantID,
			&user.Email,
			&user.Name,
			&user.Role,
			&user.XPTotal,
			&user.AvatarInventory,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}
	
	return users, nil
}

// GetByID retrieves a user by ID
func (r *UserRepo) GetByID(ctx context.Context, tenantID, userID uuid.UUID) (*core.User, error) {
	if err := setTenantContext(ctx, r.db, tenantID.String()); err != nil {
		return nil, err
	}
	
	query := `
		SELECT id, tenant_id, email, name, role, xp_total, avatar_inventory, created_at, updated_at
		FROM users
		WHERE id = $1 AND tenant_id = $2
	`
	
	var user core.User
	err := r.db.QueryRowContext(ctx, query, userID, tenantID).Scan(
		&user.ID,
		&user.TenantID,
		&user.Email,
		&user.Name,
		&user.Role,
		&user.XPTotal,
		&user.AvatarInventory,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found: %s", userID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return &user, nil
}

// Create creates a new user
func (r *UserRepo) Create(ctx context.Context, user *core.User) error {
	query := `
		INSERT INTO users (tenant_id, email, name, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	
	return r.db.QueryRowContext(ctx, query,
		user.TenantID,
		user.Email,
		user.Name,
		user.Role,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

// UpdateXP updates a user's XP total
func (r *UserRepo) UpdateXP(ctx context.Context, tenantID, userID uuid.UUID, xpDelta int) error {
	query := `
		UPDATE users
		SET xp_total = xp_total + $1
		WHERE id = $2 AND tenant_id = $3
	`
	
	result, err := r.db.ExecContext(ctx, query, xpDelta, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to update XP: %w", err)
	}
	
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found: %s", userID)
	}
	
	return nil
}
