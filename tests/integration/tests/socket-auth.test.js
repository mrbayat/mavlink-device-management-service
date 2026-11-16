import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { authApi } from '../src/auth-client.js';
import { RFC3339_UTC_RE, userScope } from '../src/user-fixtures.js';
import {
  closeSocket,
  connectSocket,
  emitHeartbeat,
  expectConnectRejected,
} from '../src/socket-client.js';

describe('Socket/Auth', () => {
  test('rejects handshake without access cookie', async () => {
    const msg = await expectConnectRejected({ expect: /unauthorized/i });
    assert.match(msg, /unauthorized/i);
  });

  test('accepts ADMIN cookie, heartbeats with RFC3339 ack', async (t) => {
    const s = userScope(t);
    const password = `Pw-${s.token}-Sock1`;
    const admin = await s.create({ password, role: 'ADMIN' });
    const jar = authApi.newJar();
    await authApi.login(jar, admin.username, password);

    const { socket, config: cfg } = await connectSocket(jar);
    t.after(() => closeSocket(socket));

    assert.ok(socket.id, 'expected socket id');
    assert.equal(typeof cfg.heartbeat_interval_ms, 'number');
    assert.ok(cfg.heartbeat_interval_ms >= 1000, `interval=${cfg.heartbeat_interval_ms}`);

    const ack = await emitHeartbeat(socket);
    assert.equal(ack.ok, true);
    assert.match(ack.server_time, RFC3339_UTC_RE);
  });

  test('rejects garbage access cookie', async () => {
    const msg = await expectConnectRejected({
      cookieHeader: 'management_access=not-a-jwt',
      expect: /unauthorized/i,
    });
    assert.match(msg, /unauthorized/i);
  });
});
