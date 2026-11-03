import { authed } from './auth.js';

export const droneTypeApi = Object.freeze({
  async list() {
    const res = await authed({ method: 'GET', path: '/api/management/v1/drone-types' });
    return res.json;
  },
});
