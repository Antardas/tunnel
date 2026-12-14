
CREATE TABLE routes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    tunnel_id UUID NOT NULL
        REFERENCES tunnels(id)
        ON DELETE CASCADE,

    hostname VARCHAR(255) NOT NULL UNIQUE,

    local_port INTEGER NOT NULL
        CHECK (local_port BETWEEN 1 AND 65535),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_routes_tunnel_id
    ON routes(tunnel_id);
