import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { gcsControllerApi } from '../src/gcs-controller-client.js';
import { gcsControllerScope } from '../src/gcs-controller-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('GCSControllers/Status', () => {
  test('deactivate then activate', async (t) => {
    const s = gcsControllerScope(t);
    const ctrl = await s.create();
    const inactive = await gcsControllerApi.deactivate(ctrl.id);
    assert.equal(inactive.status, 'INACTIVE');
    await expectHttpError(gcsControllerApi.deactivate(ctrl.id), { status: 409 });
    const active = await gcsControllerApi.activate(ctrl.id);
    assert.equal(active.status, 'ACTIVE');
    await expectHttpError(gcsControllerApi.activate(ctrl.id), { status: 409 });
  });
});
