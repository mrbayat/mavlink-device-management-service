import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { droneApi } from '../src/drone-client.js';
import { droneScope } from '../src/drone-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('Drones/Update', () => {
  test('updates display_name type and description', async (t) => {
    const s = droneScope(t);
    const drone = await s.create();
    const nextName = s.name('upd');
    const updated = await droneApi.update(drone.id, {
      display_name: nextName,
      type: 'FIXED_WING',
      description: 'changed',
    });
    assert.equal(updated.display_name, nextName);
    assert.equal(updated.type, 'FIXED_WING');
    assert.equal(updated.description, 'changed');
    const fetched = await droneApi.get(drone.id);
    assert.deepEqual(fetched, updated);
  });

  test('rejects unknown fields', async (t) => {
    const s = droneScope(t);
    const drone = await s.create();
    await expectHttpError(
      droneApi.update(drone.id, { display_name: s.name(), type: 'VTOL', status: 'ACTIVE' }),
      { status: 400 },
    );
  });
});
