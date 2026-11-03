import { hardDeleteDrones, optionalDb } from './db.js';
import { uniqueToken } from './fixtures.js';
import { droneApi } from './drone-client.js';

export {
  missingId as missingDroneId,
  RFC3339_UTC_RE,
  uniqueToken,
  UUID_RE,
} from './fixtures.js';

async function removeDrones(ids) {
  if (ids.length === 0) return;
  const db = optionalDb();
  if (db) {
    await hardDeleteDrones(db, ids);
    return;
  }
  for (const id of ids) {
    try {
      await droneApi.deactivate(id);
    } catch {
      /* already inactive or missing */
    }
    try {
      await droneApi.delete(id);
    } catch {
      /* missing */
    }
  }
}

export function droneScope(t) {
  const token = uniqueToken();
  const ids = new Set();
  let seq = 0;
  t.after(() => removeDrones([...ids]));

  return {
    token,

    name(label = String(++seq)) {
      return `${token}-${label}`;
    },

    track(drone) {
      ids.add(drone.id);
      return drone;
    },

    tryCreate(request) {
      return droneApi.create(request).then((drone) => {
        ids.add(drone.id);
        return drone;
      });
    },

    async create(overrides = {}) {
      const label = String(++seq);
      const drone = await droneApi.create({
        display_name: `${token}-${label}`,
        type: 'VTOL',
        description: '',
        ...overrides,
      });
      ids.add(drone.id);
      return drone;
    },
  };
}
