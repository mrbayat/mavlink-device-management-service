CREATE TABLE IF NOT EXISTS presence_endpoint_status (
    endpoint_type          TEXT NOT NULL,
    endpoint_id            UUID NOT NULL,
    online                 BOOLEAN NOT NULL,
    current_session_id     UUID NULL,
    router_instance_id     UUID NULL,
    last_connected_at      TIMESTAMPTZ NULL,
    last_disconnected_at   TIMESTAMPTZ NULL,
    last_disconnect_reason TEXT NULL,
    created_at             TIMESTAMPTZ NOT NULL,
    updated_at             TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (endpoint_type, endpoint_id),
    CONSTRAINT presence_endpoint_status_endpoint_type_ck CHECK (
        endpoint_type IN ('dm_link', 'gcs_controller')
    ),
    CONSTRAINT presence_endpoint_status_disconnect_reason_ck CHECK (
        last_disconnect_reason IS NULL
        OR last_disconnect_reason IN (
            'detach',
            'superseded',
            'router_shutdown',
            'reconciled',
            'stale'
        )
    ),
    CONSTRAINT presence_endpoint_status_online_session_ck CHECK (
        (online = TRUE AND current_session_id IS NOT NULL)
        OR (online = FALSE AND current_session_id IS NULL)
    )
);

CREATE INDEX IF NOT EXISTS presence_endpoint_status_online_idx
    ON presence_endpoint_status (endpoint_type, endpoint_id)
    WHERE online = TRUE;

DROP TRIGGER IF EXISTS trigger_presence_endpoint_status_updated_at ON presence_endpoint_status;

CREATE TRIGGER trigger_presence_endpoint_status_updated_at
BEFORE UPDATE ON presence_endpoint_status
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
