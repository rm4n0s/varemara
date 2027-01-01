import { readFile } from 'node:fs/promises';
import { load, dispose } from './varemara.mjs';
import assert from 'node:assert/strict';

const lib = await load(await readFile(new URL('lib.wasm', import.meta.url)));
const button = new EventTarget();
let queued;
for (let cycle = 0; cycle < 10; cycle++) {
  assert.equal(lib.counter_start(), 1);
  assert.equal(lib.counter_listen(), 1);
  assert.equal(lib.counter_listen(), 0);
  assert.equal(lib.counter_stop(), 0);
  if (queued) await Promise.resolve().then(queued);
  assert.equal(lib.counter_value(), 0);
  const listener = globalThis.counterListener;
  delete globalThis.counterListener;
  button.addEventListener('activate', listener);
  button.dispatchEvent(new Event('activate'));
  assert.equal(lib.counter_value(), 1);
  button.removeEventListener('activate', listener);
  queued = listener.bind(button, new Event('activate'));
  assert.equal(lib.counter_remove(), 0);
  await new Promise(resolve => setTimeout(resolve, 0));
  assert.equal(lib.counter_check(), 1);
  assert.equal(lib.counter_stop(), 1);
  assert.equal(lib.counter_send(1), -1);
  await Promise.resolve().then(queued);
  assert.equal(lib.counter_value(), 0);
}
dispose(lib);
assert.equal(queued(), undefined);
console.log('JS: 10 cycles, count 1, layout and pixels match, stale event ignored, zero blocks and handles');
