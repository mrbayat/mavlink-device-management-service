import assert from 'node:assert/strict';
import { HttpError } from './http-client.js';

/**
 * Awaits a promise that must reject with HttpError.
 * @param {Promise<unknown>} promise
 * @param {{ status: number, emptyBody?: boolean }} want
 */
export async function expectHttpError(promise, want) {
  let err;
  try {
    await promise;
  } catch (e) {
    err = e;
  }
  assert.ok(err, `expected HTTP ${want.status}, but call succeeded`);
  assert.ok(err instanceof HttpError, `expected HttpError, got ${err?.name || typeof err}: ${err?.message}`);
  assert.equal(err.status, want.status);
  if (want.emptyBody !== false) {
    assert.equal(err.body, '', `expected empty error body, got ${JSON.stringify(err.body)}`);
  }
  return err;
}
