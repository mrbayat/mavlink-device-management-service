import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { connectionApi } from '../src/connection-client.js';
import { connectionScope } from '../src/connection-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';
import { HttpError } from '../src/http-client.js';

describe('Connections/Packages', () => {
  test('create package yields one-time download URL', async (t) => {
    const s = connectionScope(t);
    const conn = await s.create();

    const pkg = await connectionApi.createPackage(conn.id);
    assert.ok(typeof pkg.url === 'string' && pkg.url.length > 0);
    assert.match(pkg.url, /\/api\/management\/v1\/connection-packages\//);

    const first = await connectionApi.downloadPackage(pkg.url);
    assert.equal(first.status, 200);
    assert.ok(first.body.length > 0);
    assert.match(first.headers.get('content-type') || '', /application\/zip/);

    let secondErr;
    try {
      await connectionApi.downloadPackage(pkg.url);
    } catch (e) {
      secondErr = e;
    }
    assert.ok(secondErr instanceof HttpError);
    assert.equal(secondErr.status, 404);
  });

  test('package create rejects inactive connection', async (t) => {
    const s = connectionScope(t);
    const conn = await s.create();
    await connectionApi.deactivate(conn.id);
    await expectHttpError(connectionApi.createPackage(conn.id), { status: 400 });
  });
});
