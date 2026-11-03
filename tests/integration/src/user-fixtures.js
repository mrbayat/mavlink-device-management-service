import { hardDeleteUsers, optionalDb } from './db.js';
import { uniqueToken } from './fixtures.js';
import { userApi } from './user-client.js';

export {
  missingId as missingUserId,
  RFC3339_UTC_RE,
  uniqueToken,
  UUID_RE,
} from './fixtures.js';

async function removeUsers(ids) {
  if (ids.length === 0) return;
  const db = optionalDb();
  if (db) {
    await hardDeleteUsers(db, ids);
    return;
  }
  for (const id of ids) {
    try {
      await userApi.deactivate(id);
    } catch {
      /* ignore */
    }
  }
}

export function userScope(t) {
  const token = uniqueToken();
  const ids = new Set();
  let seq = 0;
  t.after(() => removeUsers([...ids]));

  return {
    token,

    username(label = String(++seq)) {
      // usernames are constrained; keep short alphanumeric
      return `u${token.slice(2, 14)}${label}`.slice(0, 64);
    },

    track(user) {
      ids.add(user.id);
      return user;
    },

    tryCreate(request) {
      return userApi.create(request).then((user) => {
        ids.add(user.id);
        return user;
      });
    },

    async create(overrides = {}) {
      const label = String(++seq);
      const username = overrides.username || `u${token.slice(2, 14)}${label}`.slice(0, 64);
      const user = await userApi.create({
        username,
        password: overrides.password || `Pw-${token}-A1`,
        fullname: overrides.fullname || `User ${token} ${label}`,
        role: overrides.role || 'ADMIN',
        ...overrides,
        username,
      });
      ids.add(user.id);
      return user;
    },
  };
}
