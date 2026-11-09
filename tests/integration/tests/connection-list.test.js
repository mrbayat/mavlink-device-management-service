import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { connectionApi } from '../src/connection-client.js';
import { connectionScope } from '../src/connection-fixtures.js';
import { config } from '../src/config.js';

describe('Connections/List', () => {
  test('lists created connections with endpoint display fields', async (t) => {
    const s = connectionScope(t);
    const a = await s.create();
    const b = await s.create();
    const page = await connectionApi.list({ limit: config.defaultLimit, page: 1 });
    assert.equal(page.limit, config.defaultLimit);
    assert.equal(page.page, 1);
    assert.equal(typeof page.count, 'number');
    assert.ok(page.count >= page.items.length);
    assert.ok(Array.isArray(page.items));
    const ids = new Set(page.items.map((i) => i.id));
    assert.ok(ids.has(a.id));
    assert.ok(ids.has(b.id));
    const row = page.items.find((i) => i.id === a.id);
    assert.ok(row.drone_display_name);
    assert.ok(row.dm_link_display_name);
    assert.ok(row.gcs_controller_display_name);
  });
});
