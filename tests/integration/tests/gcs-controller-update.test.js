import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { gcsControllerApi } from '../src/gcs-controller-client.js';
import { gcsControllerScope } from '../src/gcs-controller-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('GCSControllers/Update', () => {
  test('updates display_name and description', async (t) => {
    const s = gcsControllerScope(t);
    const ctrl = await s.create();
    const next = s.name('upd');
    const updated = await gcsControllerApi.update(ctrl.id, {
      display_name: next,
      description: 'changed',
      ip: '10.0.0.5',
      port: 5760,
    });
    assert.equal(updated.display_name, next);
    assert.equal(updated.description, 'changed');
    assert.equal(updated.ip, '10.0.0.5');
    assert.equal(updated.port, 5760);
    assert.equal(updated.fingerprint, ctrl.fingerprint);
  });

  test('rejects unknown fields', async (t) => {
    const s = gcsControllerScope(t);
    const ctrl = await s.create();
    await expectHttpError(
      gcsControllerApi.update(ctrl.id, { display_name: s.name(), ip: '127.0.0.1', port: 14550, status: 'ACTIVE' }),
      { status: 400 },
    );
  });
});
