import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { certApi } from '../src/cert-client.js';
import { FINGERPRINT_RE, RFC3339_UTC_RE, uniqueToken } from '../src/fixtures.js';

describe('Certs/Issue', () => {
  test('issues CA then client and server certificates', async () => {
    const ca = await certApi.issueCA();
    assert.match(ca.certificate, /BEGIN CERTIFICATE/);
    assert.match(ca.private_key, /BEGIN (?:RSA )?PRIVATE KEY|BEGIN EC PRIVATE KEY|BEGIN PRIVATE KEY/);
    assert.match(ca.fingerprint, FINGERPRINT_RE);
    assert.match(ca.not_before, RFC3339_UTC_RE);
    assert.match(ca.not_after, RFC3339_UTC_RE);

    const id = uniqueToken().slice(0, 32);
    const client = await certApi.issueClient({
      ca_certificate: ca.certificate,
      ca_private_key: ca.private_key,
      id,
      role: 'dm_link',
    });
    assert.equal(client.id, id);
    assert.equal(client.role, 'dm_link');
    assert.match(client.certificate, /BEGIN CERTIFICATE/);
    assert.match(client.fingerprint, FINGERPRINT_RE);

    const dns = `svc-${uniqueToken().slice(0, 12)}.example.test`;
    const server = await certApi.issueServer({
      ca_certificate: ca.certificate,
      ca_private_key: ca.private_key,
      dns,
    });
    assert.equal(server.dns, dns);
    assert.match(server.certificate, /BEGIN CERTIFICATE/);
    assert.match(server.fingerprint, FINGERPRINT_RE);
  });
});
