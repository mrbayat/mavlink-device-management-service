import { io } from 'socket.io-client';
import { config } from './config.js';

/**
 * @param {import('./http-client.js').CookieJar} jar
 * @param {string} cookieName
 */
export function accessCookieHeader(jar, cookieName = config.accessCookieName) {
  const value = jar.get(cookieName);
  if (!value) {
    throw new Error(`socket: cookie ${cookieName} missing from jar`);
  }
  return `${cookieName}=${value}`;
}

/**
 * Connect an authenticated Socket.IO client.
 * Node must pass Cookie via extraHeaders (not withCredentials).
 *
 * @param {import('./http-client.js').CookieJar} jar
 * @param {{ timeoutMs?: number }} [opts]
 * @returns {Promise<import('socket.io-client').Socket>}
 */
export function connectSocket(jar, opts = {}) {
  const timeoutMs = opts.timeoutMs ?? 10000;
  const cookie = accessCookieHeader(jar);
  const socket = io(config.baseURL, {
    path: '/socket.io',
    transports: ['polling', 'websocket'],
    extraHeaders: { Cookie: cookie },
    reconnection: false,
    timeout: timeoutMs,
    forceNew: true,
  });

  return new Promise((resolve, reject) => {
    let settled = false;
    const timer = setTimeout(() => {
      if (settled) return;
      settled = true;
      socket.close();
      reject(new Error('socket connect timeout'));
    }, timeoutMs);

    socket.once('connect', () => {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      resolve(socket);
    });

    socket.once('connect_error', (err) => {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      socket.close();
      reject(err instanceof Error ? err : new Error(String(err?.message || err)));
    });
  });
}

/**
 * Expect handshake rejection (unauthorized / forbidden).
 * @param {{ cookieHeader?: string, timeoutMs?: number, expect?: RegExp }} [opts]
 */
export function expectConnectRejected(opts = {}) {
  const timeoutMs = opts.timeoutMs ?? 10000;
  const expect = opts.expect || /unauthorized|forbidden/i;
  const headers = {};
  if (opts.cookieHeader) {
    headers.Cookie = opts.cookieHeader;
  }
  const socket = io(config.baseURL, {
    path: '/socket.io',
    transports: ['polling', 'websocket'],
    extraHeaders: headers,
    reconnection: false,
    timeout: timeoutMs,
    forceNew: true,
  });

  return new Promise((resolve, reject) => {
    let settled = false;
    const timer = setTimeout(() => {
      if (settled) return;
      settled = true;
      socket.close();
      reject(new Error('expected connect_error, timed out'));
    }, timeoutMs);

    socket.once('connect', () => {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      socket.close();
      reject(new Error('socket connected but rejection was expected'));
    });

    socket.once('connect_error', (err) => {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      const msg = err?.message || String(err);
      socket.close();
      if (!expect.test(msg)) {
        reject(new Error(`unexpected connect_error: ${msg}`));
        return;
      }
      resolve(msg);
    });
  });
}

/**
 * Emit heartbeat and wait for ack payload.
 * @param {import('socket.io-client').Socket} socket
 * @param {number} [timeoutMs]
 */
export function emitHeartbeat(socket, timeoutMs = 5000) {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('heartbeat ack timeout')), timeoutMs);
    socket.timeout(timeoutMs).emit('heartbeat', (err, res) => {
      clearTimeout(timer);
      if (err) {
        reject(err instanceof Error ? err : new Error(String(err)));
        return;
      }
      resolve(res);
    });
  });
}

/** @param {import('socket.io-client').Socket} socket */
export function closeSocket(socket) {
  return new Promise((resolve) => {
    if (!socket || socket.disconnected) {
      resolve();
      return;
    }
    socket.once('disconnect', () => resolve());
    socket.close();
    setTimeout(resolve, 2000);
  });
}
