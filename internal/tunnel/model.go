package tunnel

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusActive  Status = "active"
	StatusRevoked Status = "revoked"
)

type Tunnel struct {
	ID        uuid.UUID
	Name      string
	TokenHash string
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Route struct {
	ID        uuid.UUID
	TunnelID  uuid.UUID
	Hostname  string
	LocalPort int
	CreatedAt time.Time
}
