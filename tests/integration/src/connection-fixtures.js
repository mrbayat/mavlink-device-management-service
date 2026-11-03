import { hardDeleteConnections, optionalDb } from './db.js';
import { uniqueToken } from './fixtures.js';
import { connectionApi } from './connection-client.js';
import { dmLinkScope } from './dm-link-fixtures.js';
import { droneScope } from './drone-fixtures.js';
import { gcsControllerScope } from './gcs-controller-fixtures.js';

export {
  missingId as missingConnectionId,
  RFC3339_UTC_RE,
  uniqueToken,
  UUID_RE,
} from './fixtures.js';

async function removeConnections(ids) {
  if (ids.length === 0) return;
  const db = optionalDb();
  if (db) {
    await hardDeleteConnections(db, ids);
    return;
  }
  for (const id of ids) {
    try {
      await connectionApi.deactivate(id);
    } catch {
      /* ignore */
    }
  }
}

/**
 * Parent scopes (drone / dm-link / gcs) register their own t.after cleanup.
 * Each connection needs a unique dm_link_id (DB unique constraint).
 * Connection ids are cleaned first via this scope's after hook.
 */
export function connectionScope(t) {
  const token = uniqueToken();
  const ids = new Set();
  const drones = droneScope(t);
  const links = dmLinkScope(t);
  const controllers = gcsControllerScope(t);
  let seq = 0;
  t.after(() => removeConnections([...ids]));

  return {
    token,
    drones,
    links,
    controllers,

    track(conn) {
      ids.add(conn.id);
      return conn;
    },

    /** Fresh ACTIVE parents suitable for one connection (unique dm_link). */
    async freshParents() {
      const drone = await drones.create();
      const link = await links.create();
      const gcs = await controllers.create();
      return { drone, link, gcs };
    },

    tryCreate(request) {
      return connectionApi.create(request).then((conn) => {
        ids.add(conn.id);
        return conn;
      });
    },

    async create(overrides = {}) {
      const p = await this.freshParents();
      const label = String(++seq);
      const conn = await connectionApi.create({
        description: `${token}-${label}`,
        drone_id: p.drone.id,
        dm_link_id: p.link.id,
        gcs_controller_id: p.gcs.id,
        ...overrides,
        drone_id: overrides.drone_id || p.drone.id,
        dm_link_id: overrides.dm_link_id || p.link.id,
        gcs_controller_id: overrides.gcs_controller_id || p.gcs.id,
      });
      ids.add(conn.id);
      return conn;
    },
  };
}
