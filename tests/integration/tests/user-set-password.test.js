import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { authApi } from '../src/auth-client.js';
import { userApi } from '../src/user-client.js';
import { userScope } from '../src/user-fixtures.js';
import { config } from '../src/config.js';
import { expectHttpError } from '../src/http-errors.js';

describe('Users/SetPassword', () => {
  test('admin can set another user password', async (t) => {
    const s = userScope(t);
    const password = `Pw-${s.token}-A1`;
    const user = await s.create({ password });
    const next = `Pw-${s.token}-B2`;
    const res = await userApi.setPassword(user.id, next);
    assert.equal(res.status, 204);

    const jar = authApi.newJar();
    await authApi.login(jar, user.username, next);
    assert.ok(jar.has(config.accessCookieName));
  });

  test('cannot set superadmin password', async () => {
    const page = await userApi.list({ username: config.testUsername, role: 'SUPERADMIN' });
    const superadmin = page.items.find((u) => u.username === config.testUsername);
    assert.ok(superadmin);
    await expectHttpError(userApi.setPassword(superadmin.id, 'should-fail-xx'), { status: 403 });
  });
});
