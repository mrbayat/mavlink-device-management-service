import { authed } from './auth.js';
import { newJar, request } from './http-client.js';

function q(params) {
  const usp = new URLSearchParams();
  for (const [k, v] of Object.entries(params || {})) {
    if (v === undefined || v === null || v === '') continue;
    usp.set(k, String(v));
  }
  const s = usp.toString();
  return s ? `?${s}` : '';
}

export const connectionApi = Object.freeze({
  async create(body) {
    const res = await authed({ method: 'POST', path: '/api/management/v1/connections', json: body });
    return res.json;
  },
  async get(id) {
    const res = await authed({ method: 'GET', path: `/api/management/v1/connections/${id}` });
    return res.json;
  },
  async list(params) {
    const res = await authed({ method: 'GET', path: `/api/management/v1/connections${q(params)}` });
    return res.json;
  },
  async deactivate(id) {
    const res = await authed({ method: 'POST', path: `/api/management/v1/connections/${id}/deactivate` });
    return res.json;
  },
  async activate(id) {
    const res = await authed({ method: 'POST', path: `/api/management/v1/connections/${id}/activate` });
    return res.json;
  },
  async createPackage(id) {
    const res = await authed({ method: 'POST', path: `/api/management/v1/connections/${id}/packages` });
    return res.json;
  },
  /** Public one-time download — no auth cookies. */
  async downloadPackage(urlOrPath) {
    const path = urlOrPath.startsWith('http')
      ? new URL(urlOrPath).pathname + new URL(urlOrPath).search
      : urlOrPath;
    return request(newJar(), { method: 'GET', path, expectJSON: false });
  },
});
