import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { authApi } from '../src/auth-client.js';
import { config } from '../src/config.js';
import { RFC3339_UTC_RE, UUID_RE } from '../src/fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('Auth/Login', () => {
  test('valid credentials set access and refresh cookies without raw JWTs in body', async () => {
    const jar = authApi.newJar();
    const body = await authApi.login(jar, config.testUsername, config.testPassword);

    assert.match(body.session_id, UUID_RE);
    assert.equal(body.role, 'SUPERADMIN');
    assert.match(body.access_expires_at, RFC3339_UTC_RE);
    assert.match(body.refresh_expires_at, RFC3339_UTC_RE);
    assert.equal(body.access_token, undefined);
    assert.equal(body.refresh_token, undefined);
    assert.ok(jar.has(config.accessCookieName));
    assert.ok(jar.has(config.refreshCookieName));
  });

  test('bad credentials return 401 with empty body', async () => {
    const jar = authApi.newJar();
    await expectHttpError(
      authApi.login(jar, config.testUsername, 'definitely-wrong-password'),
      { status: 401 },
    );
  });

  test('protected route without cookie returns 401', async () => {
    const { request } = await import('../src/http-client.js');
    const jar = authApi.newJar();
    await expectHttpError(
      request(jar, { method: 'GET', path: '/api/management/v1/drone-types' }),
      { status: 401 },
    );
  });
});
