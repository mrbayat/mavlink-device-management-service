import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { softwarePackageApi } from '../src/software-package-client.js';
import { softwarePackageScope } from '../src/software-package-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('SoftwarePackages/Status', () => {
  test('deactivate then activate', async (t) => {
    const s = softwarePackageScope(t);
    const pkg = await s.create();
    const inactive = await softwarePackageApi.deactivate(pkg.id);
    assert.equal(inactive.status, 'INACTIVE');
    await expectHttpError(softwarePackageApi.deactivate(pkg.id), { status: 409 });
    const active = await softwarePackageApi.activate(pkg.id);
    assert.equal(active.status, 'ACTIVE');
    await expectHttpError(softwarePackageApi.activate(pkg.id), { status: 409 });
  });
});
