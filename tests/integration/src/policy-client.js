import { authed } from './auth.js';

function q(params) {
  const usp = new URLSearchParams();
  for (const [k, v] of Object.entries(params || {})) {
    if (v === undefined || v === null || v === '') continue;
    usp.set(k, String(v));
  }
  const s = usp.toString();
  return s ? `?${s}` : '';
}

export const policyApi = Object.freeze({
  async publish() {
    const res = await authed({ method: 'POST', path: '/api/management/v1/router/publish', json: {} });
    return res.json;
  },
  async list(params) {
    const res = await authed({ method: 'GET', path: `/api/management/v1/router/publications${q(params)}` });
    return res.json;
  },
  async get(id) {
    const res = await authed({ method: 'GET', path: `/api/management/v1/router/publications/${id}` });
    return res.json;
  },
});
