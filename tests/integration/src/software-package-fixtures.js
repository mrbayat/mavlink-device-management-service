import { hardDeleteSoftwarePackages, optionalDb } from './db.js';
import { uniqueToken } from './fixtures.js';
import { softwarePackageApi } from './software-package-client.js';

export {
  missingId as missingSoftwarePackageId,
  RFC3339_UTC_RE,
  uniqueToken,
  UUID_RE,
} from './fixtures.js';

async function removePackages(ids) {
  if (ids.length === 0) return;
  const db = optionalDb();
  if (db) {
    await hardDeleteSoftwarePackages(db, ids);
    return;
  }
  for (const id of ids) {
    try {
      await softwarePackageApi.deactivate(id);
    } catch {
      /* ignore */
    }
    try {
      await softwarePackageApi.delete(id);
    } catch {
      /* ignore */
    }
  }
}

export function softwarePackageScope(t) {
  const token = uniqueToken();
  const ids = new Set();
  let seq = 0;
  t.after(() => removePackages([...ids]));

  return {
    token,

    track(pkg) {
      ids.add(pkg.id);
      return pkg;
    },

    tryCreate(fields) {
      return softwarePackageApi.create(fields).then((pkg) => {
        ids.add(pkg.id);
        return pkg;
      });
    },

    async create(overrides = {}) {
      const label = String(++seq);
      // version unique per (software_type, os_type)
      const version = overrides.version || `1.0.${Date.now() % 100000}-${label}`;
      const pkg = await softwarePackageApi.create({
        name: `${token}-${label}`,
        description: '',
        software_type: 'DMLINK',
        os_type: 'LINUX',
        version,
        is_latest: false,
        ...overrides,
        version: overrides.version || version,
        name: overrides.name || `${token}-${label}`,
      });
      ids.add(pkg.id);
      return pkg;
    },
  };
}
