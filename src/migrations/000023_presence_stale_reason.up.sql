ALTER TABLE presence_connections
    DROP CONSTRAINT IF EXISTS presence_connections_disconnect_reason_ck;

ALTER TABLE presence_connections
    ADD CONSTRAINT presence_connections_disconnect_reason_ck CHECK (
        disconnect_reason IS NULL
        OR disconnect_reason IN (
            'detach',
            'superseded',
            'router_shutdown',
            'reconciled',
            'stale'
        )
    );
