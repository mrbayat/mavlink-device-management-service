import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { softwarePackageApi } from '../src/software-package-client.js';
import { softwarePackageScope } from '../src/software-package-fixtures.js';

describe('SoftwarePackages/List', () => {
  test('filters by software_type, os_type, and version', async (t) => {
    const s = softwarePackageScope(t);
    const pkg = await s.create({ software_type: 'DMLINK', os_type: 'LINUX' });
    const page = await softwarePackageApi.list({
      software_type: 'DMLINK',
      os_type: 'LINUX',
      version: pkg.version,
      status: 'ACTIVE',
    });
    assert.equal(typeof page.count, 'number');
    assert.ok(page.count >= page.items.length);
    assert.ok(page.items.some((p) => p.id === pkg.id));
    assert.ok(page.items.every((p) => p.software_type === 'DMLINK'));
  });
});
