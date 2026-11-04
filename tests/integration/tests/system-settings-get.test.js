import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { systemSettingsApi } from '../src/system-settings-client.js';
import { FINGERPRINT_RE, RFC3339_UTC_RE } from '../src/fixtures.js';

describe('SystemSettings/Get', () => {
  test('metadata omits private keys; material includes PEMs', async () => {
    const meta = await systemSettingsApi.get();
    assert.ok(meta.ca_config);
    assert.ok(meta.server_config);
    assert.match(meta.ca_config.fingerprint, FINGERPRINT_RE);
    assert.match(meta.server_config.fingerprint, FINGERPRINT_RE);
    assert.equal(meta.ca_config.private_key, undefined);
    assert.equal(meta.server_config.private_key, undefined);
    assert.equal(meta.ca_config.certificate, undefined);
    assert.equal(meta.agent_cert_config.ca_file, '/etc/mavlink-device-agent/certs/ca.pem');
    assert.equal(meta.agent_cert_config.cert_file, '/etc/mavlink-device-agent/certs/client.pem');
    assert.equal(meta.agent_cert_config.key_file, '/etc/mavlink-device-agent/certs/client.key');
    assert.equal(meta.gcs_connector_cert_config.ca_file, 'C:\\ProgramData\\mavlink-device-gcs-connector\\certs\\ca.pem');
    assert.equal(meta.gcs_connector_cert_config.cert_file, 'C:\\ProgramData\\mavlink-device-gcs-connector\\certs\\client.pem');
    assert.equal(meta.gcs_connector_cert_config.key_file, 'C:\\ProgramData\\mavlink-device-gcs-connector\\certs\\client.key');

    const material = await systemSettingsApi.getMaterial();
    assert.match(material.ca_config.certificate, /BEGIN CERTIFICATE/);
    assert.match(material.ca_config.private_key, /BEGIN/);
    assert.match(material.server_config.certificate, /BEGIN CERTIFICATE/);
    assert.match(material.server_config.private_key, /BEGIN/);
    assert.match(material.ca_config.fingerprint, FINGERPRINT_RE);
    assert.match(material.ca_config.not_before, RFC3339_UTC_RE);
    assert.equal(material.agent_cert_config.ca_file, '/etc/mavlink-device-agent/certs/ca.pem');
    assert.equal(material.gcs_connector_cert_config.ca_file, 'C:\\ProgramData\\mavlink-device-gcs-connector\\certs\\ca.pem');
  });
});
