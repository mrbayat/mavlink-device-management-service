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

export const dmLinkApi = Object.freeze({
  async create(body) {
    const res = await authed({ method: 'POST', path: '/api/management/v1/dm-links', json: body });
    return res.json;
  },
  async get(id) {
    const res = await authed({ method: 'GET', path: `/api/management/v1/dm-links/${id}` });
    return res.json;
  },
  async getMaterial(id) {
    const res = await authed({ method: 'GET', path: `/api/management/v1/dm-links/${id}/material` });
    return res.json;
  },
  async list(params) {
    const res = await authed({ method: 'GET', path: `/api/management/v1/dm-links${q(params)}` });
    return res.json;
  },
  async update(id, body) {
    const res = await authed({ method: 'PUT', path: `/api/management/v1/dm-links/${id}`, json: body });
    return res.json;
  },
  async deactivate(id) {
    const res = await authed({ method: 'POST', path: `/api/management/v1/dm-links/${id}/deactivate` });
    return res.json;
  },
  async activate(id) {
    const res = await authed({ method: 'POST', path: `/api/management/v1/dm-links/${id}/activate` });
    return res.json;
  },
  async delete(id) {
    return authed({ method: 'DELETE', path: `/api/management/v1/dm-links/${id}`, expectJSON: false });
  },
});
