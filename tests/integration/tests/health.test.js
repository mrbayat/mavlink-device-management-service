import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { healthApi } from '../src/health-client.js';

describe('GET /health', () => {
  test('returns 200 when dependencies are up', async () => {
    const res = await healthApi.get();
    assert.equal(res.status, 200);
  });
});
