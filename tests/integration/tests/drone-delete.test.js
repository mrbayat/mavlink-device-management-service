import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { droneApi } from '../src/drone-client.js';
import { droneScope } from '../src/drone-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('Drones/Delete', () => {
  test('soft-deletes a drone', async (t) => {
    const s = droneScope(t);
    const drone = await s.create();
    const res = await droneApi.delete(drone.id);
    assert.equal(res.status, 204);
    await expectHttpError(droneApi.get(drone.id), { status: 404 });
    await expectHttpError(droneApi.delete(drone.id), { status: 404 });
  });
});
