import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { softwarePackageApi } from '../src/software-package-client.js';
import { RFC3339_UTC_RE, UUID_RE, softwarePackageScope } from '../src/software-package-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';
import { missingId } from '../src/fixtures.js';

describe('SoftwarePackages/Create', () => {
  test('multipart create returns ACTIVE package metadata', async (t) => {
    const s = softwarePackageScope(t);
    const content = Uint8Array.of(0x50, 0x4b, 0x03, 0x04, ...new TextEncoder().encode('hello-agent-bin'));
    const pkg = await s.create({
      description: 'note',
      content,
      filename: 'agent.zip',
      is_latest: true,
    });

    assert.match(pkg.id, UUID_RE);
    assert.equal(pkg.status, 'ACTIVE');
    assert.equal(pkg.software_type, 'DMLINK');
    assert.equal(pkg.os_type, 'LINUX');
    assert.equal(pkg.is_latest, true);
    assert.equal(pkg.file_format, 'zip');
    assert.equal(pkg.file_size, content.length);
    assert.match(pkg.checksum, /^[0-9a-f]{64}$/);
    assert.match(pkg.created_at, RFC3339_UTC_RE);
    assert.equal(pkg.binary_data, undefined);

    const fetched = await softwarePackageApi.get(pkg.id);
    assert.equal(fetched.id, pkg.id);
    assert.equal(fetched.version, pkg.version);
  });

  test('get missing id returns 404', async () => {
    await expectHttpError(softwarePackageApi.get(missingId()), { status: 404 });
  });
});
