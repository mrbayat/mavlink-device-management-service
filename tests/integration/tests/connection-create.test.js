import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { connectionApi } from '../src/connection-client.js';
import { connectionScope, RFC3339_UTC_RE, UUID_RE } from '../src/connection-fixtures.js';
import { droneApi } from '../src/drone-client.js';
import { expectHttpError } from '../src/http-errors.js';
import { missingId } from '../src/fixtures.js';

describe('Connections/Create', () => {
  test('creates an ACTIVE connection with ACTIVE parents', async (t) => {
    const s = connectionScope(t);
    const conn = await s.create({ description: 'wire-up' });

    assert.match(conn.id, UUID_RE);
    assert.equal(conn.status, 'ACTIVE');
    assert.equal(conn.description, 'wire-up');
    assert.match(conn.drone_id, UUID_RE);
    assert.match(conn.dm_link_id, UUID_RE);
    assert.match(conn.gcs_controller_id, UUID_RE);
    assert.match(conn.created_at, RFC3339_UTC_RE);
    assert.equal(conn.deactivated_at, null);

    const fetched = await connectionApi.get(conn.id);
    assert.deepEqual(fetched, conn);
  });

  test('rejects inactive parent', async (t) => {
    const s = connectionScope(t);
    const p = await s.freshParents();
    await droneApi.deactivate(p.drone.id);
    await expectHttpError(
      s.tryCreate({
        description: 'bad',
        drone_id: p.drone.id,
        dm_link_id: p.link.id,
        gcs_controller_id: p.gcs.id,
      }),
      { status: 400 },
    );
  });

  test('rejects unknown fields', async (t) => {
    const s = connectionScope(t);
    const p = await s.freshParents();
    await expectHttpError(
      s.tryCreate({
        description: 'x',
        drone_id: p.drone.id,
        dm_link_id: p.link.id,
        gcs_controller_id: p.gcs.id,
        status: 'ACTIVE',
      }),
      { status: 400 },
    );
  });

  test('get missing id returns 404', async () => {
    await expectHttpError(connectionApi.get(missingId()), { status: 404 });
  });
});
