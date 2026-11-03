import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { authApi } from '../src/auth-client.js';
import { config } from '../src/config.js';
import { RFC3339_UTC_RE, UUID_RE } from '../src/fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('Auth/Refresh', () => {
  test('rotates cookies using the refresh cookie', async () => {
    const jar = authApi.newJar();
    await authApi.login(jar, config.testUsername, config.testPassword);
    const res = await authApi.refresh(jar);
    assert.match(res.json.session_id, UUID_RE);
    assert.match(res.json.access_expires_at, RFC3339_UTC_RE);
    assert.match(res.json.refresh_expires_at, RFC3339_UTC_RE);
    assert.ok(jar.has(config.accessCookieName));
    assert.ok(jar.has(config.refreshCookieName));
  });

  test('missing refresh cookie returns 401', async () => {
    const jar = authApi.newJar();
    await expectHttpError(authApi.refresh(jar), { status: 401 });
  });
});
