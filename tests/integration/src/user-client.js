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

export const userApi = Object.freeze({
  async create(body) {
    const res = await authed({ method: 'POST', path: '/api/management/v1/users', json: body });
    return res.json;
  },
  async list(params) {
    const res = await authed({ method: 'GET', path: `/api/management/v1/users${q(params)}` });
    return res.json;
  },
  async setPassword(userId, newPassword) {
    return authed({
      method: 'POST',
      path: `/api/management/v1/users/${userId}/password`,
      json: { new_password: newPassword },
      expectJSON: false,
    });
  },
  async deactivate(userId) {
    return authed({
      method: 'POST',
      path: `/api/management/v1/users/${userId}/deactivate`,
      json: {},
      expectJSON: false,
    });
  },
  async activate(userId) {
    return authed({
      method: 'POST',
      path: `/api/management/v1/users/${userId}/activate`,
      json: {},
      expectJSON: false,
    });
  },
});

