import { Blob } from 'node:buffer';
import { authed } from './auth.js';

/** Minimal ZIP local-file magic + payload for create uploads. */
function zipBytes(extra = '') {
  const prefix = Uint8Array.of(0x50, 0x4b, 0x03, 0x04);
  const rest = typeof extra === 'string' ? new TextEncoder().encode(extra) : extra;
  const out = new Uint8Array(prefix.length + rest.length);
  out.set(prefix, 0);
  out.set(rest, prefix.length);
  return out;
}

function q(params) {
  const usp = new URLSearchParams();
  for (const [k, v] of Object.entries(params || {})) {
    if (v === undefined || v === null || v === '') continue;
    usp.set(k, String(v));
  }
  const s = usp.toString();
  return s ? `?${s}` : '';
}

export const softwarePackageApi = Object.freeze({
  /**
   * @param {{
   *   name: string,
   *   description?: string,
   *   software_type: string,
   *   os_type: string,
   *   version: string,
   *   is_latest: boolean,
   *   filename?: string,
   *   content?: Uint8Array | string,
   * }} fields
   */
  async create(fields) {
    const form = new FormData();
    form.set('name', fields.name);
    form.set('description', fields.description || '');
    form.set('software_type', fields.software_type);
    form.set('os_type', fields.os_type);
    form.set('version', fields.version);
    form.set('is_latest', fields.is_latest ? 'true' : 'false');
    const bytes = fields.content ?? zipBytes('integration-package-bytes');
    const blob = new Blob([bytes], { type: 'application/zip' });
    form.set('file', blob, fields.filename || `${fields.name}.zip`);
    const res = await authed({ method: 'POST', path: '/api/management/v1/software-packages', formData: form });
    return res.json;
  },
  async get(id) {
    const res = await authed({ method: 'GET', path: `/api/management/v1/software-packages/${id}` });
    return res.json;
  },
  async list(params) {
    const res = await authed({ method: 'GET', path: `/api/management/v1/software-packages${q(params)}` });
    return res.json;
  },
  async download(id) {
    return authed({ method: 'GET', path: `/api/management/v1/software-packages/${id}/download`, expectJSON: false });
  },
  async deactivate(id) {
    const res = await authed({ method: 'POST', path: `/api/management/v1/software-packages/${id}/deactivate` });
    return res.json;
  },
  async activate(id) {
    const res = await authed({ method: 'POST', path: `/api/management/v1/software-packages/${id}/activate` });
    return res.json;
  },
  async delete(id) {
    return authed({ method: 'DELETE', path: `/api/management/v1/software-packages/${id}`, expectJSON: false });
  },
});
