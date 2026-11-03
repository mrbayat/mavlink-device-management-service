import { randomBytes, randomUUID } from 'node:crypto';

export const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
export const RFC3339_UTC_RE = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/;
export const FINGERPRINT_RE = /^[0-9a-f]{64}$/;

/** A well-formed UUIDv4; the service issues v7 ids, so it never exists. */
export function missingId() {
  return randomUUID();
}

/** Lowercase alphanumeric token for unique display names / search filters. */
export function uniqueToken() {
  return `it${Date.now().toString(36)}${randomBytes(5).toString('hex')}`;
}

/** Response timestamps are RFC3339 at second precision. */
export function toRfc3339Seconds(date) {
  return `${date.toISOString().slice(0, 19)}Z`;
}
