DROP TRIGGER IF EXISTS trigger_presence_connections_updated_at ON presence_connections;
DROP INDEX IF EXISTS presence_connections_endpoint_history_idx;
DROP INDEX IF EXISTS presence_connections_open_endpoint_uk;
DROP TABLE IF EXISTS presence_connections;
DROP TABLE IF EXISTS presence_event_inbox;
