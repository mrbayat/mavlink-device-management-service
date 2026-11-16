import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { fetchSchemaMigrations, fetchUsersColumnNames, requireDb } from '../src/db.js';

describe('Migrations (DB)', () => {
  test('schema_migrations has rows and is not dirty', async (t) => {
    const db = requireDb(t);
    if (!db) return;

    const rows = await fetchSchemaMigrations(db);
    assert.ok(rows.length > 0, 'expected at least one schema_migrations row');
    for (const row of rows) {
      assert.equal(row.dirty, false, `version ${row.version} is dirty`);
    }
  });

  test('users table has online and last_activity_at columns', async (t) => {
    const db = requireDb(t);
    if (!db) return;

    const cols = await fetchUsersColumnNames(db);
    assert.ok(cols.includes('online'), `cols=${cols.join(',')}`);
    assert.ok(cols.includes('last_activity_at'), `cols=${cols.join(',')}`);
  });
});
