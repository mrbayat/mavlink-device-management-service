import { config } from './config.js';
import { request, sessionJar } from './http-client.js';

let sessionReady = null;

/**
 * Ensures the shared session jar is logged in as TEST_USERNAME.
 * Concurrent callers share one in-flight login.
 */
export function ensureSession() {
  if (!sessionReady) {
    sessionReady = login(sessionJar, config.testUsername, config.testPassword).catch((err) => {
      sessionReady = null;
      throw err;
    });
  }
  return sessionReady;
}

/**
 * @param {import('./http-client.js').CookieJar} jar
 * @param {string} username
 * @param {string} password
 */
export async function login(jar, username, password) {
  const res = await request(jar, {
    method: 'POST',
    path: '/api/management/v1/auth/login',
    json: { username, password },
  });
  if (!jar.has(config.accessCookieName)) {
    throw new Error('login succeeded but access cookie was not set');
  }
  if (!jar.has(config.refreshCookieName)) {
    throw new Error('login succeeded but refresh cookie was not set');
  }
  return res.json;
}

/**
 * @param {import('./http-client.js').CookieJar} jar
 */
export async function refresh(jar) {
  return request(jar, {
    method: 'POST',
    path: '/api/management/v1/auth/refresh',
    json: {},
  });
}

/**
 * @param {import('./http-client.js').CookieJar} jar
 */
export async function logout(jar) {
  return request(jar, {
    method: 'POST',
    path: '/api/management/v1/auth/logout',
    expectJSON: false,
  });
}

/**
 * @param {import('./http-client.js').CookieJar} jar
 * @param {string} oldPassword
 * @param {string} newPassword
 */
export async function changePassword(jar, oldPassword, newPassword) {
  return request(jar, {
    method: 'POST',
    path: '/api/management/v1/auth/change-password',
    json: { old_password: oldPassword, new_password: newPassword },
    expectJSON: false,
  });
}

/** Authenticated JSON helper using the shared session jar. */
export async function authed(opts) {
  await ensureSession();
  return request(sessionJar, opts);
}
