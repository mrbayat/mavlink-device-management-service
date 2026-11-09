import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { config } from '../src/config.js';
import { droneApi } from '../src/drone-client.js';
import { droneScope } from '../src/drone-fixtures.js';

describe('Drones/List', () => {
  test('filters by display_name token', async (t) => {
    const s = droneScope(t);
    const a = await s.create();
    await s.create();

    const page = await droneApi.list({ display_name: s.token, limit: config.defaultLimit, page: 1 });
    assert.equal(page.limit, config.defaultLimit);
    assert.equal(page.page, 1);
    assert.equal(typeof page.count, 'number');
    assert.ok(page.count >= page.items.length);
    assert.ok(page.items.length >= 2);
    assert.ok(page.items.every((d) => d.display_name.includes(s.token)));
    assert.ok(page.items.some((d) => d.id === a.id));
  });
});
