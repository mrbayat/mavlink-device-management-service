import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { authApi } from '../src/auth-client.js';
import { config } from '../src/config.js';
import { request } from '../src/http-client.js';
import { expectHttpError } from '../src/http-errors.js';

describe('Auth/Logout', () => {
  test('clears session cookies and rejects subsequent protected calls', async () => {
    const jar = authApi.newJar();
    await authApi.login(jar, config.testUsername, config.testPassword);
    const res = await authApi.logout(jar);
    assert.equal(res.status, 204);

    await expectHttpError(
      request(jar, { method: 'GET', path: '/api/management/v1/drone-types' }),
      { status: 401 },
    );
  });
});
