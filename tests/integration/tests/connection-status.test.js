import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { connectionApi } from '../src/connection-client.js';
import { connectionScope } from '../src/connection-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('Connections/Status', () => {
  test('deactivate then activate', async (t) => {
    const s = connectionScope(t);
    const conn = await s.create();

    const inactive = await connectionApi.deactivate(conn.id);
    assert.equal(inactive.status, 'INACTIVE');
    assert.ok(inactive.deactivated_at);
    assert.ok(inactive.deactivated_by);
    await expectHttpError(connectionApi.deactivate(conn.id), { status: 409 });

    const active = await connectionApi.activate(conn.id);
    assert.equal(active.status, 'ACTIVE');
    assert.equal(active.deactivated_at, null);
    assert.equal(active.deactivated_by, null);
    await expectHttpError(connectionApi.activate(conn.id), { status: 409 });
  });
});
