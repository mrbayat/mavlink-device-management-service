import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { softwarePackageApi } from '../src/software-package-client.js';
import { softwarePackageScope } from '../src/software-package-fixtures.js';
import { expectHttpError } from '../src/http-errors.js';

describe('SoftwarePackages/Delete', () => {
  test('hard-deletes a package', async (t) => {
    const s = softwarePackageScope(t);
    const pkg = await s.create();
    const res = await softwarePackageApi.delete(pkg.id);
    assert.equal(res.status, 204);
    await expectHttpError(softwarePackageApi.get(pkg.id), { status: 404 });
  });
});
