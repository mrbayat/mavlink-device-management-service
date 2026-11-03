import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { dmLinkApi } from '../src/dm-link-client.js';
import { dmLinkScope } from '../src/dm-link-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('DMLinks/Status', () => {
  test('deactivate then activate', async (t) => {
    const s = dmLinkScope(t);
    const link = await s.create();
    const inactive = await dmLinkApi.deactivate(link.id);
    assert.equal(inactive.status, 'INACTIVE');
    await expectHttpError(dmLinkApi.deactivate(link.id), { status: 409 });
    const active = await dmLinkApi.activate(link.id);
    assert.equal(active.status, 'ACTIVE');
    await expectHttpError(dmLinkApi.activate(link.id), { status: 409 });
  });
});
