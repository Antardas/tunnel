package tunnel

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DB interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Repository provides PostgreSQL operations for tunnels and their routes.
type Repository struct {
	db DB
}

func NewRepository(db DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateTunnel(ctx context.Context, name, tokenHash string) (Tunnel, error) {
	var tunnel Tunnel

	err := r.db.QueryRow(ctx, `
		INSERT INTO tunnels (name, token_hash)
		VALUES ($1, $2)
		RETURNING id, name, token_hash, status, created_at, updated_at
	`, name, tokenHash).Scan(
		&tunnel.ID,
		&tunnel.Name,
		&tunnel.TokenHash,
		&tunnel.Status,
		&tunnel.CreatedAt,
		&tunnel.UpdatedAt,
	)
	if err != nil {
		return Tunnel{}, fmt.Errorf("create tunnel: %w", err)
	}

	return tunnel, nil
}

func (r *Repository) GetTunnelByID(ctx context.Context, id uuid.UUID) (Tunnel, error) {
	var tunnel Tunnel

	err := r.db.QueryRow(ctx, `
		SELECT id, name, token_hash, status, created_at, updated_at
		FROM tunnels
		WHERE id = $1
	`, id).Scan(
		&tunnel.ID,
		&tunnel.Name,
		&tunnel.TokenHash,
		&tunnel.Status,
		&tunnel.CreatedAt,
		&tunnel.UpdatedAt,
	)
	if err != nil {
		return Tunnel{}, fmt.Errorf("get tunnel by ID: %w", err)
	}

	return tunnel, nil
}

func (r *Repository) GetTunnelByTokenHash(ctx context.Context, tokenHash string) (Tunnel, error) {
	var tunnel Tunnel

	err := r.db.QueryRow(ctx, `
		SELECT id, name, token_hash, status, created_at, updated_at
		FROM tunnels
		WHERE token_hash = $1
	`, tokenHash).Scan(
		&tunnel.ID,
		&tunnel.Name,
		&tunnel.TokenHash,
		&tunnel.Status,
		&tunnel.CreatedAt,
		&tunnel.UpdatedAt,
	)
	if err != nil {
		return Tunnel{}, fmt.Errorf("get tunnel by token hash: %w", err)
	}

	return tunnel, nil
}

func (r *Repository) UpdateTunnelStatus(ctx context.Context, id uuid.UUID, status Status) error {
	if status != StatusActive && status != StatusRevoked {
		return fmt.Errorf("invalid tunnel status %q", status)
	}

	tag, err := r.db.Exec(ctx, `
		UPDATE tunnels
		SET status = $2, updated_at = NOW()
		WHERE id = $1
	`, id, status)
	if err != nil {
		return fmt.Errorf("update tunnel status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("update tunnel status: tunnel %s not found", id)
	}

	return nil
}

func (r *Repository) CreateRoute(ctx context.Context, tunnelID uuid.UUID, hostname string, localPort int) (Route, error) {
	var route Route

	err := r.db.QueryRow(ctx, `
		INSERT INTO routes (tunnel_id, hostname, local_port)
		VALUES ($1, $2, $3)
		RETURNING id, tunnel_id, hostname, local_port, created_at
	`, tunnelID, hostname, localPort).Scan(
		&route.ID,
		&route.TunnelID,
		&route.Hostname,
		&route.LocalPort,
		&route.CreatedAt,
	)
	if err != nil {
		return Route{}, fmt.Errorf("create route: %w", err)
	}

	return route, nil
}

func (r *Repository) GetRouteByHostname(ctx context.Context, hostname string) (Route, error) {
	var route Route

	err := r.db.QueryRow(ctx, `
		SELECT id, tunnel_id, hostname, local_port, created_at
		FROM routes
		WHERE hostname = $1
	`, hostname).Scan(
		&route.ID,
		&route.TunnelID,
		&route.Hostname,
		&route.LocalPort,
		&route.CreatedAt,
	)
	if err != nil {
		return Route{}, fmt.Errorf("get route by hostname: %w", err)
	}

	return route, nil
}

func (r *Repository) ListRoutesByTunnelID(ctx context.Context, tunnelID uuid.UUID) ([]Route, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, tunnel_id, hostname, local_port, created_at
		FROM routes
		WHERE tunnel_id = $1
		ORDER BY created_at, id
	`, tunnelID)
	if err != nil {
		return nil, fmt.Errorf("list routes by tunnel ID: %w", err)
	}
	defer rows.Close()

	routes := make([]Route, 0)
	for rows.Next() {
		var route Route
		if err := rows.Scan(
			&route.ID,
			&route.TunnelID,
			&route.Hostname,
			&route.LocalPort,
			&route.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan route: %w", err)
		}
		routes = append(routes, route)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate routes: %w", err)
	}

	return routes, nil
}

func (r *Repository) DeleteRoute(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM routes
		WHERE id = $1
	`, id)
	if err != nil {
		return fmt.Errorf("delete route: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("delete route: route %s not found", id)
	}

	return nil
}
