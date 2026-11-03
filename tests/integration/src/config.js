function requiredInt(name, fallback) {
  const raw = process.env[name];
  if (raw === undefined || raw === '') {
    return fallback;
  }
  const n = Number(raw);
  if (!Number.isInteger(n) || n <= 0) {
    throw new Error(`config: ${name} must be a positive integer, got ${JSON.stringify(raw)}`);
  }
  return n;
}

function loadConfig() {
  const password = (process.env.TEST_PASSWORD || '').trim();
  if (!password) {
    throw new Error('config: TEST_PASSWORD is required (same value as SUPERADMIN_PASSWORD used at migrate)');
  }
  return Object.freeze({
    baseURL: (process.env.BASE_URL || 'http://127.0.0.1:8080').replace(/\/$/, ''),
    httpTimeoutMs: requiredInt('HTTP_TIMEOUT_MS', 15000),
    testUsername: (process.env.TEST_USERNAME || 'superadmin').trim(),
    testPassword: password,
    databaseUrl: (process.env.TEST_DATABASE_URL || '').trim(),
    defaultLimit: requiredInt('EXPECTED_DEFAULT_LIMIT', 50),
    maxLimit: requiredInt('EXPECTED_MAX_LIMIT', 100),
    accessCookieName: (process.env.ACCESS_COOKIE_NAME || 'management_access').trim(),
    refreshCookieName: (process.env.REFRESH_COOKIE_NAME || 'management_refresh').trim(),
  });
}

/** @type {ReturnType<typeof loadConfig>} */
export const config = loadConfig();
