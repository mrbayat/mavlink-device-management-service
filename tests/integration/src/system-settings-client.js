import { authed } from './auth.js';

export const systemSettingsApi = Object.freeze({
  async get() {
    const res = await authed({ method: 'GET', path: '/api/management/v1/system-settings' });
    return res.json;
  },
  async getMaterial() {
    const res = await authed({ method: 'GET', path: '/api/management/v1/system-settings/material' });
    return res.json;
  },
});
