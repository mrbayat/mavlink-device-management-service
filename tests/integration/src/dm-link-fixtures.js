import { hardDeleteDMLinks, optionalDb } from './db.js';
import { uniqueToken } from './fixtures.js';
import { dmLinkApi } from './dm-link-client.js';

export {
  FINGERPRINT_RE,
  missingId as missingDMLinkId,
  RFC3339_UTC_RE,
  uniqueToken,
  UUID_RE,
} from './fixtures.js';

async function removeDMLinks(ids) {
  if (ids.length === 0) return;
  const db = optionalDb();
  if (db) {
    await hardDeleteDMLinks(db, ids);
    return;
  }
  for (const id of ids) {
    try {
      await dmLinkApi.deactivate(id);
    } catch {
      /* ignore */
    }
    try {
      await dmLinkApi.delete(id);
    } catch {
      /* ignore */
    }
  }
}

export function dmLinkScope(t) {
  const token = uniqueToken();
  const ids = new Set();
  let seq = 0;
  t.after(() => removeDMLinks([...ids]));

  return {
    token,

    name(label = String(++seq)) {
      return `${token}-${label}`;
    },

    track(link) {
      ids.add(link.id);
      return link;
    },

    tryCreate(request) {
      return dmLinkApi.create(request).then((link) => {
        ids.add(link.id);
        return link;
      });
    },

    async create(overrides = {}) {
      const label = String(++seq);
      const link = await dmLinkApi.create({
        display_name: `${token}-${label}`,
        description: '',
        ...overrides,
      });
      ids.add(link.id);
      return link;
    },
  };
}
