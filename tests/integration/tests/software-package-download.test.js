import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { softwarePackageApi } from '../src/software-package-client.js';
import { softwarePackageScope } from '../src/software-package-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('SoftwarePackages/Download', () => {
  test('downloads binary bytes for ACTIVE package', async (t) => {
    const s = softwarePackageScope(t);
    const content = Uint8Array.of(0x50, 0x4b, 0x03, 0x04, ...new TextEncoder().encode('download-me-please'));
    const pkg = await s.create({ content, filename: 'dl.zip' });
    const res = await softwarePackageApi.download(pkg.id);
    assert.equal(res.status, 200);
    assert.ok(Buffer.from(res.body, 'binary').equals(Buffer.from(content)));
  });

  test('download rejects INACTIVE package', async (t) => {
    const s = softwarePackageScope(t);
    const pkg = await s.create();
    await softwarePackageApi.deactivate(pkg.id);
    await expectHttpError(softwarePackageApi.download(pkg.id), { status: 409 });
  });
});
