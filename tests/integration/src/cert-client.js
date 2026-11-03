import { authed } from './auth.js';

export const certApi = Object.freeze({
  async issueCA() {
    const res = await authed({ method: 'POST', path: '/api/management/v1/certs/ca', json: {} });
    return res.json;
  },
  async issueClient(body) {
    const res = await authed({ method: 'POST', path: '/api/management/v1/certs/client', json: body });
    return res.json;
  },
  async issueServer(body) {
    const res = await authed({ method: 'POST', path: '/api/management/v1/certs/server', json: body });
    return res.json;
  },
});
