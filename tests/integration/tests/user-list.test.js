import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { userApi } from '../src/user-client.js';
import { userScope } from '../src/user-fixtures.js';

describe('Users/List', () => {
  test('filters by username token', async (t) => {
    const s = userScope(t);
    const a = await s.create();
    await s.create();
    const needle = a.username.slice(1, 13); // token fragment from userScope
    const page = await userApi.list({ username: needle });
    assert.equal(typeof page.count, 'number');
    assert.ok(page.count >= page.items.length);
    assert.ok(page.items.length >= 1);
    assert.ok(page.items.some((u) => u.id === a.id));
    assert.ok(!JSON.stringify(page).includes('password'));
  });
});
