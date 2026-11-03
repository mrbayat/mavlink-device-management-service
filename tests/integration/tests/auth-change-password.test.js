import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { authApi } from '../src/auth-client.js';
import { config } from '../src/config.js';
import { expectHttpError } from '../src/http-errors.js';
import { userScope } from '../src/user-fixtures.js';

describe('Auth/ChangePassword', () => {
  test('rejects wrong current password with 401', async () => {
    const jar = authApi.newJar();
    await authApi.login(jar, config.testUsername, config.testPassword);
    await expectHttpError(
      authApi.changePassword(jar, 'not-the-current-password', 'Another-Pw-12345'),
      { status: 401 },
    );
  });

  test('changes password for a dedicated user then restores login with new password', async (t) => {
    const s = userScope(t);
    const password = `Pw-${s.token}-A1`;
    const next = `Pw-${s.token}-B2`;
    const user = await s.create({ password, role: 'ADMIN' });

    const jar = authApi.newJar();
    await authApi.login(jar, user.username, password);
    const res = await authApi.changePassword(jar, password, next);
    assert.equal(res.status, 204);

    // old password fails
    await expectHttpError(authApi.login(authApi.newJar(), user.username, password), { status: 401 });
    // new password works
    await authApi.login(authApi.newJar(), user.username, next);
  });
});
