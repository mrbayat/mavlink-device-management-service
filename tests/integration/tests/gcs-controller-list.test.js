import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { gcsControllerApi } from '../src/gcs-controller-client.js';
import { gcsControllerScope } from '../src/gcs-controller-fixtures.js';

describe('GCSControllers/List', () => {
  test('filters by display_name token', async (t) => {
    const s = gcsControllerScope(t);
    const a = await s.create();
    await s.create();
    const page = await gcsControllerApi.list({ display_name: s.token });
    assert.equal(typeof page.count, 'number');
    assert.ok(page.count >= page.items.length);
    assert.ok(page.items.length >= 2);
    assert.ok(page.items.every((c) => c.display_name.includes(s.token)));
    assert.ok(page.items.some((c) => c.id === a.id));
  });
});
