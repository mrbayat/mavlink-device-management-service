import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { droneApi } from '../src/drone-client.js';
import { droneScope } from '../src/drone-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('Drones/Status', () => {
  test('deactivate then activate', async (t) => {
    const s = droneScope(t);
    const drone = await s.create();

    const inactive = await droneApi.deactivate(drone.id);
    assert.equal(inactive.status, 'INACTIVE');
    assert.ok(inactive.deactivated_at);
    assert.ok(inactive.deactivated_by);

    await expectHttpError(droneApi.deactivate(drone.id), { status: 409 });

    const active = await droneApi.activate(drone.id);
    assert.equal(active.status, 'ACTIVE');
    assert.equal(active.deactivated_at, null);
    assert.equal(active.deactivated_by, null);

    await expectHttpError(droneApi.activate(drone.id), { status: 409 });
  });
});
