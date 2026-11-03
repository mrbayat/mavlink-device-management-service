import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { gcsControllerApi } from '../src/gcs-controller-client.js';
import { gcsControllerScope } from '../src/gcs-controller-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('GCSControllers/Delete', () => {
  test('soft-deletes a gcs controller', async (t) => {
    const s = gcsControllerScope(t);
    const ctrl = await s.create();
    const res = await gcsControllerApi.delete(ctrl.id);
    assert.equal(res.status, 204);
    await expectHttpError(gcsControllerApi.get(ctrl.id), { status: 404 });
  });
});
