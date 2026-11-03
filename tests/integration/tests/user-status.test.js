import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { userApi } from '../src/user-client.js';
import { userScope } from '../src/user-fixtures.js';
import { config } from '../src/config.js';
import { expectHttpError } from '../src/http-errors.js';

describe('Users/Status', () => {
  test('deactivate then activate', async (t) => {
    const s = userScope(t);
    const user = await s.create();

    const deactivated = await userApi.deactivate(user.id);
    assert.equal(deactivated.status, 204);
    let page = await userApi.list({ username: user.username });
    assert.equal(page.items.find((u) => u.id === user.id)?.status, 'INACTIVE');
    await expectHttpError(userApi.deactivate(user.id), { status: 409 });

    const activated = await userApi.activate(user.id);
    assert.equal(activated.status, 204);
    page = await userApi.list({ username: user.username });
    assert.equal(page.items.find((u) => u.id === user.id)?.status, 'ACTIVE');
    await expectHttpError(userApi.activate(user.id), { status: 409 });
  });

  test('cannot deactivate superadmin', async () => {
    const page = await userApi.list({ username: config.testUsername, role: 'SUPERADMIN' });
    const superadmin = page.items.find((u) => u.username === config.testUsername);
    assert.ok(superadmin);
    await expectHttpError(userApi.deactivate(superadmin.id), { status: 403 });
  });
});
