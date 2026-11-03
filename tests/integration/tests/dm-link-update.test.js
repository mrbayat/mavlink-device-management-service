import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { dmLinkApi } from '../src/dm-link-client.js';
import { dmLinkScope } from '../src/dm-link-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('DMLinks/Update', () => {
  test('updates display_name and description', async (t) => {
    const s = dmLinkScope(t);
    const link = await s.create();
    const next = s.name('upd');
    const updated = await dmLinkApi.update(link.id, { display_name: next, description: 'changed' });
    assert.equal(updated.display_name, next);
    assert.equal(updated.description, 'changed');
    assert.equal(updated.fingerprint, link.fingerprint);
  });

  test('rejects unknown fields', async (t) => {
    const s = dmLinkScope(t);
    const link = await s.create();
    await expectHttpError(
      dmLinkApi.update(link.id, { display_name: s.name(), status: 'ACTIVE' }),
      { status: 400 },
    );
  });
});
