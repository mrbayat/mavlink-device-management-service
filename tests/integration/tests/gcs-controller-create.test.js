import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { gcsControllerApi } from '../src/gcs-controller-client.js';
import { FINGERPRINT_RE, gcsControllerScope, RFC3339_UTC_RE, UUID_RE } from '../src/gcs-controller-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';
import { missingId } from '../src/fixtures.js';

describe('GCSControllers/Create', () => {
  test('creates an ACTIVE controller with fingerprint and material', async (t) => {
    const s = gcsControllerScope(t);
    const ctrl = await s.create({ description: 'note' });

    assert.match(ctrl.id, UUID_RE);
    assert.equal(ctrl.status, 'ACTIVE');
    assert.match(ctrl.fingerprint, FINGERPRINT_RE);
    assert.match(ctrl.created_at, RFC3339_UTC_RE);
    assert.equal(ctrl.ip, '127.0.0.1');
    assert.equal(ctrl.port, 14550);

    const fetched = await gcsControllerApi.get(ctrl.id);
    assert.deepEqual(fetched, ctrl);

    const material = await gcsControllerApi.getMaterial(ctrl.id);
    assert.equal(material.id, ctrl.id);
    assert.match(material.certificate, /BEGIN CERTIFICATE/);
    assert.match(material.private_key, /BEGIN PRIVATE KEY/);
  });

  test('rejects unknown fields', async (t) => {
    const s = gcsControllerScope(t);
    await expectHttpError(
      s.tryCreate({ display_name: s.name(), ip: '127.0.0.1', port: 14550, identifier_id: 1 }),
      { status: 400 },
    );
  });

  test('rejects invalid ip', async (t) => {
    const s = gcsControllerScope(t);
    await expectHttpError(
      s.tryCreate({ display_name: s.name(), ip: 'not-an-ip', port: 14550 }),
      { status: 400 },
    );
  });

  test('rejects invalid port', async (t) => {
    const s = gcsControllerScope(t);
    await expectHttpError(
      s.tryCreate({ display_name: s.name(), ip: '127.0.0.1', port: 0 }),
      { status: 400 },
    );
  });

  test('get missing id returns 404', async () => {
    await expectHttpError(gcsControllerApi.get(missingId()), { status: 404 });
  });
});
