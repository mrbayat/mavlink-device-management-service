import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { droneTypeApi } from '../src/drone-type-client.js';

describe('DroneTypes/List', () => {
  test('returns seeded drone types', async () => {
    const body = await droneTypeApi.list();
    assert.ok(Array.isArray(body.items));
    assert.ok(body.items.length >= 1);
    const names = body.items.map((t) => t.name);
    assert.ok(names.includes('VTOL'));
  });
});
