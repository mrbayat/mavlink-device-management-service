import { config } from './config.js';

/**
 * Minimal cookie jar keyed by cookie name. Path matching is substring-based
 * enough for this service's access (/) and refresh (/api/management/v1/auth/refresh) cookies.
 */
export class CookieJar {
  constructor() {
    /** @type {Map<string, { value: string, path: string, maxAge: number }>} */
    this.cookies = new Map();
  }

  /** @param {Headers} headers */
  storeFromResponse(headers) {
    const raw = typeof headers.getSetCookie === 'function' ? headers.getSetCookie() : [];
    const list = raw.length > 0 ? raw : splitSetCookie(headers.get('set-cookie'));
    for (const line of list) {
      if (!line) continue;
      const parts = line.split(';').map((p) => p.trim());
      const [nv, ...attrs] = parts;
      const eq = nv.indexOf('=');
      if (eq <= 0) continue;
      const name = nv.slice(0, eq);
      const value = nv.slice(eq + 1);
      let path = '/';
      let maxAge = Number.POSITIVE_INFINITY;
      for (const attr of attrs) {
        const lower = attr.toLowerCase();
        if (lower.startsWith('path=')) path = attr.slice(5);
        if (lower.startsWith('max-age=')) maxAge = Number(attr.slice(8));
      }
      if (maxAge < 0 || value === '') {
        this.cookies.delete(name);
        continue;
      }
      this.cookies.set(name, { value, path, maxAge });
    }
  }

  /** @param {string} pathname */
  headerFor(pathname) {
    const pairs = [];
    for (const [name, c] of this.cookies) {
      if (pathname === c.path || pathname.startsWith(c.path.endsWith('/') ? c.path : `${c.path}/`) || c.path === '/') {
        pairs.push(`${name}=${c.value}`);
      }
    }
    return pairs.length ? pairs.join('; ') : '';
  }

  clear() {
    this.cookies.clear();
  }

  has(name) {
    return this.cookies.has(name);
  }

  /** @param {string} name */
  get(name) {
    return this.cookies.get(name)?.value || '';
  }
}

function splitSetCookie(header) {
  if (!header) return [];
  if (Array.isArray(header)) return header;
  // Node fetch may join multiple Set-Cookie with ", " — fragile for Expires, but
  // our cookies do not use Expires with commas in a way that breaks this for Max-Age cookies.
  return String(header).split(/,(?=\s*[^;=]+=[^;]*)/);
}

export class HttpError extends Error {
  /**
   * @param {number} status
   * @param {string} body
   * @param {Headers} headers
   */
  constructor(status, body, headers) {
    super(`HTTP ${status}`);
    this.name = 'HttpError';
    this.status = status;
    this.body = body;
    this.headers = headers;
  }
}

/**
 * @param {CookieJar} jar
 * @param {{
 *   method?: string,
 *   path: string,
 *   json?: unknown,
 *   formData?: FormData,
 *   body?: BodyInit | null,
 *   headers?: Record<string, string>,
 *   auth?: boolean,
 *   expectJSON?: boolean,
 * }} opts
 */
export async function request(jar, opts) {
  const method = (opts.method || 'GET').toUpperCase();
  const url = `${config.baseURL}${opts.path}`;
  const pathname = new URL(url).pathname;
  /** @type {Record<string, string>} */
  const headers = { ...(opts.headers || {}) };
  const cookie = jar.headerFor(pathname);
  if (cookie) headers.Cookie = cookie;

  let body = opts.body ?? null;
  if (opts.json !== undefined) {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(opts.json);
  }
  if (opts.formData) {
    body = opts.formData;
  }

  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), config.httpTimeoutMs);
  let res;
  try {
    res = await fetch(url, { method, headers, body, signal: controller.signal, redirect: 'manual' });
  } finally {
    clearTimeout(timer);
  }

  jar.storeFromResponse(res.headers);
  const text = await res.text();
  if (!res.ok) {
    throw new HttpError(res.status, text, res.headers);
  }

  if (opts.expectJSON === false || res.status === 204 || text.length === 0) {
    return { status: res.status, body: text, headers: res.headers, json: null };
  }
  let json = null;
  try {
    json = JSON.parse(text);
  } catch {
    throw new Error(`expected JSON from ${method} ${opts.path}, got: ${text.slice(0, 200)}`);
  }
  return { status: res.status, body: text, headers: res.headers, json };
}

/** Shared authenticated jar used by resource clients. */
export const sessionJar = new CookieJar();

/** Fresh jar for negative / isolated auth flows. */
export function newJar() {
  return new CookieJar();
}
