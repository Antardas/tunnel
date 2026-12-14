package tunnel_test

import (
	"context"
	"errors"
	"testing"
	"time"

	tunnel "antardas/tcp-tunnel/internal/tunnel"

	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v6"
)

func TestCreateTunnel(t *testing.T) {
	t.Run("returns created tunnel", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("create pgx mock: %v", err)
		}
		defer mock.Close()

		repo := tunnel.NewRepository(mock)

		id := uuid.New()
		now := time.Now().UTC()
		name := "test-tunnel"
		tokenHash := "test-token-hash"

		mock.ExpectQuery("INSERT INTO tunnels").
			WithArgs(name, tokenHash).
			WillReturnRows(mock.NewRows([]string{
				"id", "name", "token_hash", "status", "created_at", "updated_at",
			}).AddRow(id, name, tokenHash, tunnel.StatusActive, now, now))

		got, err := repo.CreateTunnel(context.Background(), name, tokenHash)
		if err != nil {
			t.Fatalf("CreateTunnel() error = %v", err)
		}

		if got.ID != id {
			t.Errorf("ID = %v, want %v", got.ID, id)
		}
		if got.Name != name {
			t.Errorf("Name = %q, want %q", got.Name, name)
		}
		if got.TokenHash != tokenHash {
			t.Errorf("TokenHash = %q, want %q", got.TokenHash, tokenHash)
		}
		if got.Status != tunnel.StatusActive {
			t.Errorf("Status = %q, want %q", got.Status, tunnel.StatusActive)
		}
		if !got.CreatedAt.Equal(now) {
			t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, now)
		}
		if !got.UpdatedAt.Equal(now) {
			t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, now)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet database expectations: %v", err)
		}
	})

	t.Run("returns database error", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("create pgx mock: %v", err)
		}
		defer mock.Close()

		repo := tunnel.NewRepository(mock)
		name := "test-tunnel"
		tokenHash := "test-token-hash"
		dbErr := errors.New("database unavailable")

		mock.ExpectQuery("INSERT INTO tunnels").
			WithArgs(name, tokenHash).
			WillReturnError(dbErr)

		got, err := repo.CreateTunnel(context.Background(), name, tokenHash)
		if err == nil {
			t.Fatal("CreateTunnel() error = nil, want database error")
		}
		if !errors.Is(err, dbErr) {
			t.Errorf("CreateTunnel() error = %v, want wrapped error %v", err, dbErr)
		}
		if got.ID != uuid.Nil {
			t.Errorf("returned tunnel ID = %v, want zero UUID", got.ID)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet database expectations: %v", err)
		}
	})

	t.Run("no rows returned", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("create pgx mock: %v", err)
		}

		defer mock.Close()

		repo := tunnel.NewRepository(mock)

		name := "test-tunnel"
		tokenHash := "test-token-hash"
		mock.ExpectQuery("INSERT INTO tunnels").
			WithArgs(name, tokenHash).
			WillReturnRows(mock.NewRows([]string{
				"id", "name", "token_hash", "status", "created_at", "updated_at",
			}))

		got, err := repo.CreateTunnel(context.Background(), name, tokenHash)

		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("error = %v, want = %v", err, pgx.ErrNoRows)
		}

		if got.ID != uuid.Nil {
			t.Errorf("ID = %v, want zero UUID", got.ID)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
	})

	t.Run("duplicate token hash", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("create pgx mock: %v", err)
		}

		defer mock.Close()

		repo := tunnel.NewRepository(mock)

		name := "test-tunnel"
		tokenHash := "test-token-hash"

		dupErr := &pgconn.PgError{
			Code:           pgerrcode.UniqueViolation,
			ConstraintName: "token_tunnels_hash_key",
			Message:        "duplicate key value violates unique constrait",
		}

		mock.ExpectQuery("INSERT INTO tunnels").
			WithArgs(name, tokenHash).
			WillReturnError(dupErr)

		got, err := repo.CreateTunnel(context.Background(), name, tokenHash)

		if err == nil {
			t.Fatal("expected duplicate token hash error, got nil")
		}

		var pgErr *pgconn.PgError

		if !errors.As(err, &pgErr) {
			t.Fatalf("expected PgError, got %T: %v", err, err)
		}

		if pgErr.Code != dupErr.Code {
			t.Errorf("error code = %q, want %q", pgErr.Code, dupErr.Code)
		}

		if got.ID != uuid.Nil {
			t.Errorf("expect zero UUID, got = %v", got.ID)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}

	})

}
