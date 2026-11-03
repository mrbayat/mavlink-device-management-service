import { newJar, request } from './http-client.js';

export const healthApi = Object.freeze({
  async get() {
    return request(newJar(), { method: 'GET', path: '/health', expectJSON: false });
  },
});
