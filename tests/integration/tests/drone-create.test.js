import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { droneApi } from '../src/drone-client.js';
import { droneScope, RFC3339_UTC_RE, UUID_RE } from '../src/drone-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';
import { missingId } from '../src/fixtures.js';

describe('Drones/Create', () => {
  test('creates an ACTIVE drone with server-assigned fields', async (t) => {
    const s = droneScope(t);
    const drone = await s.create({ description: 'note' });

    assert.match(drone.id, UUID_RE);
    assert.equal(drone.status, 'ACTIVE');
    assert.equal(drone.type, 'VTOL');
    assert.equal(drone.description, 'note');
    assert.match(drone.created_by, UUID_RE);
    assert.equal(drone.updated_by, drone.created_by);
    assert.match(drone.created_at, RFC3339_UTC_RE);
    assert.equal(drone.updated_at, drone.created_at);

    const fetched = await droneApi.get(drone.id);
    assert.deepEqual(fetched, drone);
  });

  test('rejects unknown fields', async (t) => {
    const s = droneScope(t);
    await expectHttpError(
      s.tryCreate({ display_name: s.name(), type: 'VTOL', status: 'ACTIVE' }),
      { status: 400 },
    );
  });

  test('rejects unknown drone type', async (t) => {
    const s = droneScope(t);
    await expectHttpError(
      s.tryCreate({ display_name: s.name(), type: 'NOT_A_TYPE' }),
      { status: 400 },
    );
  });

  test('get missing id returns 404', async () => {
    await expectHttpError(droneApi.get(missingId()), { status: 404 });
  });
});
