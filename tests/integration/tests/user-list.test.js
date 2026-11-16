import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { userApi } from '../src/user-client.js';
import { RFC3339_UTC_RE, userScope } from '../src/user-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';
import { request, sessionJar } from '../src/http-client.js';
import { ensureSession } from '../src/auth.js';

describe('Users/List', () => {
  test('filters by username token and exposes presence fields', async (t) => {
    const s = userScope(t);
    const a = await s.create();
    await s.create();
    const needle = a.username.slice(1, 13); // token fragment from userScope
    const page = await userApi.list({ username: needle });
    assert.equal(typeof page.count, 'number');
    assert.ok(page.count >= page.items.length);
    assert.ok(page.items.length >= 1);
    const hit = page.items.find((u) => u.id === a.id);
    assert.ok(hit);
    assert.equal(hit.online, false);
    assert.equal(hit.last_activity_at, null);
    assert.ok(!JSON.stringify(page).includes('password'));
    for (const u of page.items) {
      assert.equal(typeof u.online, 'boolean');
      assert.ok('last_activity_at' in u);
      if (u.last_activity_at !== null) {
        assert.match(u.last_activity_at, RFC3339_UTC_RE);
      }
    }
  });

  test('filters by online=false and rejects bad online query', async (t) => {
    const s = userScope(t);
    const created = await s.create();
    const page = await userApi.list({ online: 'false', username: created.username });
    assert.ok(page.items.some((u) => u.id === created.id));
    assert.ok(page.items.every((u) => u.online === false));

    await ensureSession();
    await expectHttpError(
      request(sessionJar, { method: 'GET', path: '/api/management/v1/users?online=maybe' }),
      { status: 400 },
    );
  });
});
