import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { policyApi } from '../src/policy-client.js';
import { RFC3339_UTC_RE, UUID_RE } from '../src/fixtures.js';
import { expectHttpError } from '../src/http-errors.js';
import { missingId } from '../src/fixtures.js';

describe('Policy/Publish', () => {
  test('publish returns 202 body then list/get round-trip', async () => {
    const pub = await policyApi.publish();
    assert.match(pub.id, UUID_RE);
    assert.ok(typeof pub.revision === 'number' && pub.revision >= 1);
    assert.ok(['pending', 'published', 'failed'].includes(pub.status));
    assert.match(pub.published_at, RFC3339_UTC_RE);

    const page = await policyApi.list({ revision: pub.revision, limit: 10, page: 1 });
    assert.ok(page.items.some((i) => i.id === pub.id));

    const detail = await policyApi.get(pub.id);
    assert.equal(detail.id, pub.id);
    assert.equal(detail.revision, pub.revision);
    assert.ok(detail.snapshot !== undefined);
  });

  test('get missing publication returns 404', async () => {
    await expectHttpError(policyApi.get(missingId()), { status: 404 });
  });
});
