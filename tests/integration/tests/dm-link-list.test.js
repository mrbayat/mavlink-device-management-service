import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { dmLinkApi } from '../src/dm-link-client.js';
import { dmLinkScope } from '../src/dm-link-fixtures.js';

describe('DMLinks/List', () => {
  test('filters by display_name token', async (t) => {
    const s = dmLinkScope(t);
    const a = await s.create();
    await s.create();
    const page = await dmLinkApi.list({ display_name: s.token });
    assert.equal(typeof page.count, 'number');
    assert.ok(page.count >= page.items.length);
    assert.ok(page.items.length >= 2);
    assert.ok(page.items.every((l) => l.display_name.includes(s.token)));
    assert.ok(page.items.every((l) => l.client_link === undefined));
    assert.ok(page.items.some((l) => l.id === a.id));
    assert.ok(!JSON.stringify(page).includes('material_enc'));
    assert.ok(!JSON.stringify(page).includes('client_link'));
  });
});
