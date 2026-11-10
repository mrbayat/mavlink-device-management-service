import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { dmLinkApi } from '../src/dm-link-client.js';
import { dmLinkScope, FINGERPRINT_RE, RFC3339_UTC_RE, UUID_RE } from '../src/dm-link-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';
import { missingId } from '../src/fixtures.js';

describe('DMLinks/Create', () => {
  test('creates an ACTIVE link with fingerprint and material', async (t) => {
    const s = dmLinkScope(t);
    const link = await s.create({ description: 'note' });

    assert.match(link.id, UUID_RE);
    assert.equal(link.status, 'ACTIVE');
    assert.match(link.fingerprint, FINGERPRINT_RE);
    assert.ok(link.identifier_id >= 1000);
    assert.match(link.created_at, RFC3339_UTC_RE);
    assert.deepEqual(link.client_link, { mode: 'serial', device: '/dev/ttyACM0', baud: 115200 });

    const fetched = await dmLinkApi.get(link.id);
    assert.deepEqual(fetched, link);

    const material = await dmLinkApi.getMaterial(link.id);
    assert.equal(material.id, link.id);
    assert.match(material.certificate, /BEGIN CERTIFICATE/);
    assert.match(material.private_key, /BEGIN PRIVATE KEY/);
    assert.equal(material.fingerprint, link.fingerprint);
  });

  test('rejects unknown fields', async (t) => {
    const s = dmLinkScope(t);
    await expectHttpError(
      s.tryCreate({ display_name: s.name(), identifier_id: 1 }),
      { status: 400 },
    );
  });

  test('get missing id returns 404', async () => {
    await expectHttpError(dmLinkApi.get(missingId()), { status: 404 });
  });
});
