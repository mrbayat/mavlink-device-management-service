import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { authApi } from '../src/auth-client.js';
import { RFC3339_UTC_RE, UUID_RE, userScope } from '../src/user-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';
import { request } from '../src/http-client.js';

describe('Users/Create', () => {
  test('creates an ACTIVE ADMIN user', async (t) => {
    const s = userScope(t);
    const user = await s.create({ fullname: 'Ada Operator' });

    assert.match(user.id, UUID_RE);
    assert.equal(user.role, 'ADMIN');
    assert.equal(user.status, 'ACTIVE');
    assert.equal(user.fullname, 'Ada Operator');
    assert.match(user.created_at, RFC3339_UTC_RE);
    assert.equal(user.online, false);
    assert.equal(user.last_activity_at, null);
    assert.equal(user.password, undefined);
    assert.equal(user.password_hash, undefined);
  });

  test('ADMIN cannot create SUPERADMIN', async (t) => {
    const s = userScope(t);
    const password = `Pw-${s.token}-A1`;
    const admin = await s.create({ password, role: 'ADMIN' });
    const jar = authApi.newJar();
    await authApi.login(jar, admin.username, password);

    await expectHttpError(
      request(jar, {
        method: 'POST',
        path: '/api/management/v1/users',
        json: {
          username: s.username('sa'),
          password: 'secret-pass-99',
          fullname: 'Nope',
          role: 'SUPERADMIN',
        },
      }),
      { status: 403 },
    );
  });

  test('rejects unknown fields', async (t) => {
    const s = userScope(t);
    await expectHttpError(
      s.tryCreate({
        username: s.username(),
        password: 'secret-pass-99',
        fullname: 'X',
        role: 'ADMIN',
        extra: true,
      }),
      { status: 400 },
    );
  });
});
