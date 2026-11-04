import { hardDeleteGCSControllers, optionalDb } from './db.js';
import { uniqueToken } from './fixtures.js';
import { gcsControllerApi } from './gcs-controller-client.js';

export {
  FINGERPRINT_RE,
  missingId as missingGCSControllerId,
  RFC3339_UTC_RE,
  uniqueToken,
  UUID_RE,
} from './fixtures.js';

async function removeGCSControllers(ids) {
  if (ids.length === 0) return;
  const db = optionalDb();
  if (db) {
    await hardDeleteGCSControllers(db, ids);
    return;
  }
  for (const id of ids) {
    try {
      await gcsControllerApi.deactivate(id);
    } catch {
      /* ignore */
    }
    try {
      await gcsControllerApi.delete(id);
    } catch {
      /* ignore */
    }
  }
}

export function gcsControllerScope(t) {
  const token = uniqueToken();
  const ids = new Set();
  let seq = 0;
  t.after(() => removeGCSControllers([...ids]));

  return {
    token,

    name(label = String(++seq)) {
      return `${token}-${label}`;
    },

    track(ctrl) {
      ids.add(ctrl.id);
      return ctrl;
    },

    tryCreate(request) {
      return gcsControllerApi.create(request).then((ctrl) => {
        ids.add(ctrl.id);
        return ctrl;
      });
    },

    async create(overrides = {}) {
      const label = String(++seq);
      const ctrl = await gcsControllerApi.create({
        display_name: `${token}-${label}`,
        description: '',
        ip: '127.0.0.1',
        port: 14550,
        ...overrides,
      });
      ids.add(ctrl.id);
      return ctrl;
    },
  };
}
