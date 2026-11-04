CREATE TABLE IF NOT EXISTS presence_event_inbox (
    event_id    UUID PRIMARY KEY,
    received_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS presence_connections (
    session_id            UUID PRIMARY KEY,
    endpoint_type         TEXT NOT NULL,
    endpoint_id           UUID NOT NULL,
    router_instance_id    UUID NOT NULL,
    connected_at          TIMESTAMPTZ NOT NULL,
    disconnected_at       TIMESTAMPTZ NULL,
    disconnect_reason     TEXT NULL,
    connected_event_id    UUID NOT NULL,
    disconnected_event_id UUID NULL,
    created_at            TIMESTAMPTZ NOT NULL,
    updated_at            TIMESTAMPTZ NOT NULL,
    CONSTRAINT presence_connections_endpoint_type_ck CHECK (
        endpoint_type IN ('dm_link', 'gcs_controller')
    ),
    CONSTRAINT presence_connections_disconnect_reason_ck CHECK (
        disconnect_reason IS NULL
        OR disconnect_reason IN ('detach', 'superseded', 'router_shutdown', 'reconciled')
    ),
    CONSTRAINT presence_connections_disconnect_pair_ck CHECK (
        (disconnected_at IS NULL AND disconnect_reason IS NULL AND disconnected_event_id IS NULL)
        OR (disconnected_at IS NOT NULL AND disconnect_reason IS NOT NULL)
    )
);

CREATE UNIQUE INDEX IF NOT EXISTS presence_connections_open_endpoint_uk
    ON presence_connections (endpoint_type, endpoint_id)
    WHERE disconnected_at IS NULL;

CREATE INDEX IF NOT EXISTS presence_connections_endpoint_history_idx
    ON presence_connections (endpoint_type, endpoint_id, connected_at DESC);

DROP TRIGGER IF EXISTS trigger_presence_connections_updated_at ON presence_connections;

CREATE TRIGGER trigger_presence_connections_updated_at
BEFORE UPDATE ON presence_connections
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
