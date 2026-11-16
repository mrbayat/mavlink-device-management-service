import pg from 'pg';
import { config } from './config.js';

const { Pool } = pg;

/** @type {import('pg').Pool | null} */
let pool = null;

/** Returns the shared pool, or null when TEST_DATABASE_URL is empty. */
export function optionalDb() {
  if (!config.databaseUrl) return null;
  if (!pool) {
    pool = new Pool({ connectionString: config.databaseUrl, allowExitOnIdle: true });
    process.on('beforeExit', () => {
      pool?.end().catch(() => {});
    });
  }
  return pool;
}

/**
 * Returns the shared pool, or skips the test when TEST_DATABASE_URL is empty.
 * Callers must `return` when this yields null.
 */
export function requireDb(t) {
  if (!config.databaseUrl) {
    t.skip('TEST_DATABASE_URL is empty — DB assertions skipped');
    return null;
  }
  return optionalDb();
}

export async function hardDeleteConnections(db, ids) {
  if (ids.length === 0) return;
  await db.query('DELETE FROM connection_packages WHERE connection_id = ANY($1::uuid[])', [ids]);
  await db.query('DELETE FROM connections WHERE id = ANY($1::uuid[])', [ids]);
}

export async function hardDeleteDMLinks(db, ids) {
  if (ids.length === 0) return;
  await db.query(
    `DELETE FROM connection_packages WHERE connection_id IN (
       SELECT id FROM connections WHERE dm_link_id = ANY($1::uuid[])
     )`,
    [ids],
  );
  await db.query('DELETE FROM connections WHERE dm_link_id = ANY($1::uuid[])', [ids]);
  await db.query('DELETE FROM dm_links WHERE id = ANY($1::uuid[])', [ids]);
}

export async function hardDeleteGCSControllers(db, ids) {
  if (ids.length === 0) return;
  await db.query(
    `DELETE FROM connection_packages WHERE connection_id IN (
       SELECT id FROM connections WHERE gcs_controller_id = ANY($1::uuid[])
     )`,
    [ids],
  );
  await db.query('DELETE FROM connections WHERE gcs_controller_id = ANY($1::uuid[])', [ids]);
  await db.query('DELETE FROM gcs_controllers WHERE id = ANY($1::uuid[])', [ids]);
}

export async function hardDeleteDrones(db, ids) {
  if (ids.length === 0) return;
  await db.query(
    `DELETE FROM connection_packages WHERE connection_id IN (
       SELECT id FROM connections WHERE drone_id = ANY($1::uuid[])
     )`,
    [ids],
  );
  await db.query('DELETE FROM connections WHERE drone_id = ANY($1::uuid[])', [ids]);
  await db.query('DELETE FROM drones WHERE id = ANY($1::uuid[])', [ids]);
}

export async function hardDeleteUsers(db, ids) {
  if (ids.length === 0) return;
  await db.query(
    `DELETE FROM refresh_tokens WHERE family_id IN (
       SELECT family_id FROM refresh_token_families WHERE user_id = ANY($1::uuid[])
     )`,
    [ids],
  );
  await db.query('DELETE FROM refresh_token_families WHERE user_id = ANY($1::uuid[])', [ids]);
  await db.query('DELETE FROM users WHERE id = ANY($1::uuid[]) AND username <> $2', [ids, config.testUsername]);
}

export async function hardDeleteSoftwarePackages(db, ids) {
  if (ids.length === 0) return;
  await db.query('DELETE FROM software_packages WHERE id = ANY($1::uuid[])', [ids]);
}

export async function fetchSchemaMigrations(db) {
  const { rows } = await db.query(
    `SELECT version, dirty FROM schema_migrations ORDER BY version`,
  );
  return rows;
}

/** @param {import('pg').Pool} db @param {string} userId */
export async function fetchUserPresence(db, userId) {
  const { rows } = await db.query(
    `SELECT online, last_activity_at FROM users WHERE id = $1`,
    [userId],
  );
  return rows[0] || null;
}

/** @param {import('pg').Pool} db */
export async function fetchUsersColumnNames(db) {
  const { rows } = await db.query(
    `SELECT column_name
     FROM information_schema.columns
     WHERE table_schema = 'public' AND table_name = 'users'
     ORDER BY ordinal_position`,
  );
  return rows.map((r) => r.column_name);
}
