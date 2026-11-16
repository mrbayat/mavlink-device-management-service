import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { authApi } from '../src/auth-client.js';
import { fetchUserPresence, requireDb } from '../src/db.js';
import { RFC3339_UTC_RE, userScope } from '../src/user-fixtures.js';
import { userApi } from '../src/user-client.js';
import {
  closeSocket,
  connectSocket,
  emitHeartbeat,
} from '../src/socket-client.js';
import { waitFor } from '../src/wait.js';

async function findUser(username, userId) {
  const page = await userApi.list({ username, limit: 50, page: 1 });
  return page.items.find((u) => u.id === userId) || null;
}

async function waitListOnline(username, userId, wantOnline) {
  return waitFor(
    async () => {
      const page = await userApi.list({
        username,
        online: wantOnline ? 'true' : 'false',
        limit: 50,
      });
      const hit = page.items.find((u) => u.id === userId);
      if (!hit) return null;
      if (hit.online !== wantOnline) return null;
      return hit;
    },
    { timeoutMs: 8000, label: `list online=${wantOnline} for ${userId}` },
  );
}

describe('Socket/Presence', () => {
  test('connect marks online + last_activity; last disconnect marks offline', async (t) => {
    const s = userScope(t);
    const password = `Pw-${s.token}-Pres1`;
    const admin = await s.create({ password, role: 'ADMIN' });
    const jar = authApi.newJar();
    await authApi.login(jar, admin.username, password);

    const before = await findUser(admin.username, admin.id);
    assert.ok(before);
    assert.equal(before.online, false);
    assert.equal(before.last_activity_at, null);

    const { socket } = await connectSocket(jar);
    t.after(() => closeSocket(socket));

    const online = await waitListOnline(admin.username, admin.id, true);
    assert.equal(online.online, true);
    assert.match(online.last_activity_at, RFC3339_UTC_RE);

    const db = requireDb(t);
    if (db) {
      const row = await fetchUserPresence(db, admin.id);
      assert.equal(row.online, true);
      assert.ok(row.last_activity_at);
    }

    await closeSocket(socket);
    const offline = await waitListOnline(admin.username, admin.id, false);
    assert.equal(offline.online, false);
    assert.match(offline.last_activity_at, RFC3339_UTC_RE);

    if (db) {
      const row = await fetchUserPresence(db, admin.id);
      assert.equal(row.online, false);
      assert.ok(row.last_activity_at);
    }
  });

  test('multi-tab: one disconnect keeps online until last socket closes', async (t) => {
    const s = userScope(t);
    const password = `Pw-${s.token}-Pres2`;
    const admin = await s.create({ password, role: 'ADMIN' });
    const jar = authApi.newJar();
    await authApi.login(jar, admin.username, password);

    const { socket: a } = await connectSocket(jar);
    const { socket: b } = await connectSocket(jar);
    t.after(async () => {
      await closeSocket(a);
      await closeSocket(b);
    });

    await waitListOnline(admin.username, admin.id, true);

    await closeSocket(a);
    // Still online with second tab.
    const still = await waitFor(
      async () => {
        const u = await findUser(admin.username, admin.id);
        return u && u.online === true ? u : null;
      },
      { timeoutMs: 5000, label: 'still online after one tab close' },
    );
    assert.equal(still.online, true);

    await closeSocket(b);
    const offline = await waitListOnline(admin.username, admin.id, false);
    assert.equal(offline.online, false);
  });

  test('heartbeat refreshes presence without dropping online', async (t) => {
    const s = userScope(t);
    const password = `Pw-${s.token}-Pres3`;
    const admin = await s.create({ password, role: 'ADMIN' });
    const jar = authApi.newJar();
    await authApi.login(jar, admin.username, password);

    const { socket } = await connectSocket(jar);
    t.after(() => closeSocket(socket));
    await waitListOnline(admin.username, admin.id, true);

    const ack1 = await emitHeartbeat(socket);
    const ack2 = await emitHeartbeat(socket);
    assert.equal(ack1.ok, true);
    assert.equal(ack2.ok, true);
    assert.match(ack1.server_time, RFC3339_UTC_RE);
    assert.match(ack2.server_time, RFC3339_UTC_RE);

    const still = await findUser(admin.username, admin.id);
    assert.equal(still.online, true);
  });
});
