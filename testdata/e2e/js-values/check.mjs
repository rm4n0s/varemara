// Adapted from Go 1.27.3 src/syscall/js/js_test.go, Copyright 2018 The
// Go Authors. BSD 3-Clause, see third_party/go/LICENSE.
import { readFile } from 'node:fs/promises';
import assert from 'node:assert/strict';
import { load } from './varemara.mjs';

globalThis.fixture = {
  empty: null, base: 5,
  add(x) { return this.base + x; },
  twice: (x) => x * 2,
  throws() { throw new Error('test'); },
  get broken() { throw new Error('getter'); },
};
const source = await readFile(new URL('lib.wasm', import.meta.url));
const a = await load(source);
const b = await load(await WebAssembly.compile(source));
for (const lib of [a, b]) {
  assert.equal(lib.verify(), 0);
  assert.equal('text' in fixture, false);
  for (const T of [Uint8Array, Uint8ClampedArray]) {
    const bytes = new T(5);
    globalThis.hostBytes = bytes.subarray(1, 4);
    const before = lib.memory.buffer;
    globalThis.growMemory = () => { lib.memory.grow(1); };
    assert.equal(lib.copy_bytes(), 0);
    assert.notEqual(before, lib.memory.buffer);
    assert.deepEqual([...bytes], [0, 1, 2, 3, 0]);
  }
}
const first = a.hold();
const second = b.hold();
assert.equal(a.valid(first), 1);
assert.equal(b.valid(first), 0);
assert.equal(a.valid(second), 0);
assert.equal(b.valid(second), 1);
assert.equal(a.drop(), 0);
const third = a.hold();
assert.equal(a.valid(first), 0);
assert.equal(a.valid(third), 1);
assert.equal(b.valid(second), 1);
assert.equal(a.drop(), 0);
assert.equal(b.drop(), 0);
console.log('two modules, receiver binding, exceptions, byte views, memory growth, no live values');
