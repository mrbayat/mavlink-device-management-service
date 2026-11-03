import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { dmLinkApi } from '../src/dm-link-client.js';
import { dmLinkScope } from '../src/dm-link-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('DMLinks/Delete', () => {
  test('soft-deletes a dm link', async (t) => {
    const s = dmLinkScope(t);
    const link = await s.create();
    const res = await dmLinkApi.delete(link.id);
    assert.equal(res.status, 204);
    await expectHttpError(dmLinkApi.get(link.id), { status: 404 });
  });
});
