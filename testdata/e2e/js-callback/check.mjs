import { readFile } from 'node:fs/promises';
import assert from 'node:assert/strict';
import { load, dispose } from './varemara.mjs';

const bytes = await readFile(new URL('lib.wasm', import.meta.url));
const lib = await load(bytes);
assert.equal(lib.register_event(2), 1);
assert.equal(lib.blocks(), 2);
assert.throws(() => globalThis.pending(-1), { tag: 'BadEvent' });
assert.equal(lib.handles(), 1);
assert.equal(lib.blocks(), 2);
const queued = globalThis.pending.bind(globalThis, 0);
globalThis.pending(2);
assert.equal(lib.calls(), 6);
assert.equal(lib.blocks(), 0);
assert.equal(lib.handles(), 0);
for (let i = 0; i < 100; i++) {
  assert.equal(lib.register_event(1), 1);
  await Promise.resolve().then(queued);
  assert.equal(lib.calls(), 6 + i);
  globalThis.pending(0);
  assert.equal(lib.handles(), 0);
  assert.equal(lib.blocks(), 0);
}
assert.equal(lib.calls(), 106);
assert.equal(lib.done(), 0);
dispose(lib);
dispose(lib);
assert.throws(() => lib.calls(), /disposed/);
const other = await load(bytes);
assert.equal(other.register_event(5), 1);
const old = globalThis.pending;
dispose(other);
assert.equal(old(-1), undefined);
console.log('nested calls, failure, stale event, 100 cycles, no live blocks or references, disposal');
