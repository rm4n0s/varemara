// The host of a module that "varemara build -target js/wasm32" wrote (SPEC §23.1). The
// compiler puts this file beside the module.
//
//   import { run, load } from './varemara.js';
//   const code = await run(await (await fetch('hello.wasm')).arrayBuffer());
//   const lib = await load(await (await fetch('tally.wasm')).arrayBuffer());
//
// Both take the bytes of the module, or a WebAssembly.Module, and options:
//
//   write(fd, bytes)   gets what the module writes: fd is 1 for its standard output
//                      and 2 for its standard error output, bytes a Uint8Array that
//                      is only good during the call. Without it the lines go to
//                      console.log and console.error.

// An Exit is thrown through the module when it ends itself.
class Exit extends Error {
  constructor(code) {
    super('the module ended with the exit code ' + code);
    this.name = 'Exit';
    this.code = code;
  }
}

// lines returns a write that hands whole lines to the console, and a function that
// hands over the rest.
function lines() {
  const parts = [1, 2].map((fd) => ({ decoder: new TextDecoder(), text: '', log: fd === 1 ? 'log' : 'error' }));
  return {
    write(fd, bytes) {
      const part = parts[fd - 1];
      const whole = (part.text + part.decoder.decode(bytes, { stream: true })).split('\n');
      part.text = whole.pop();
      for (const line of whole) console[part.log](line);
    },
    flush() {
      for (const part of parts) {
        const text = part.text + part.decoder.decode();
        part.text = '';
        if (text) console[part.log](text);
      }
    },
  };
}

// Allocate module identifiers across copies of this host in the same realm.
// The issuer retains no modules or page values. Identifiers never wrap.
function moduleID() {
  const key = Symbol.for('varemara.moduleID');
  if (!Object.hasOwn(globalThis, key)) {
    let next = 0n;
    Object.defineProperty(globalThis, key, { value() {
      if (next === 0x1fffffn) throw new RangeError('too many Varemara instances');
      return ++next;
    } });
  }
  return globalThis[key]();
}

// Only this cell is retained if an event stays queued after removal.
function wrapper(cell) {
  return function (...args) { return cell.invoke?.(this, args); };
}

// A positive i64 identifies the owner, generation and slot (21 bits each).
// Slots that reach their last generation are retired. Only undefined and
// null, 0 and 1, are shared. Negative results are the tags of syscall/js.
function values(at, exports, flush) {
  let owner, live = 0;
  const mask = 0x1fffffn;
  const slots = [], free = [];
  const invalid = {}, mismatch = {}, full = {};
  const decoder = new TextDecoder('utf-8', { ignoreBOM: true });
  const encoder = new TextEncoder();
  function keep(value, borrowed = false) {
    if (value === undefined) return 0n;
    if (value === null) return 1n;
    owner ??= moduleID() << 42n;
    const i = free.length ? free.pop() : slots.length;
    if (i > Number(mask)) throw full;
    const generation = (slots[i]?.generation ?? 0n) + 1n;
    const ref = owner | generation << 21n | BigInt(i);
    slots[i] = { ref, generation, value, borrowed };
    live++;
    return ref;
  }
  function get(ref) {
    if (ref === 0n) return undefined;
    if (ref === 1n) return null;
    const slot = slots[Number(ref & mask)];
    if (slot?.ref !== ref) throw invalid;
    return slot.value;
  }
  function release(ref) {
    if (ref === 0n || ref === 1n) return;
    get(ref);
    const i = Number(ref & mask);
    const slot = slots[i];
    const retire = slot.retire;
    slot.retire = null;
    live--;
    slot.ref = null;
    slot.value = undefined;
    if (slot.generation < mask) free.push(i);
    retire?.();
  }
  function type(x) {
    if (x === null) return 1;
    const t = ['undefined', '', 'boolean', 'number', 'string', 'symbol', 'object', 'function'].indexOf(typeof x);
    if (t < 0) throw mismatch;
    return t;
  }
  function text(x) {
    const t = typeof x;
    if (t === 'string') return x;
    if (t === 'number' || t === 'boolean') return '<' + t + ': ' + x + '>';
    return x === null ? '<null>' : '<' + t + '>';
  }
  function object(x) {
    if (x === null || (typeof x !== 'object' && typeof x !== 'function')) throw mismatch;
    return x;
  }
  function view(p, n) {
    const bytes = at(p, n);
    return new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  }
  // Snapshot arguments before invoking a getter or function. Either may
  // re-enter the module, release a handle or grow its linear memory.
  function args(p, n) {
    const data = view(p, 8 * n);
    return Array.from({ length: n }, (_, i) => get(data.getBigInt64(8 * i, true)));
  }
  // Each nested call has its own temporary handles. A queued function
  // holds only its cell. Retiring it disconnects the module permanently.
  let frame, closed = false;
  function register(pointer) {
    const cell = { invoke: null, active: 0 };
    const ref = keep(wrapper(cell));
    function retire() {
      cell.invoke = null;
      if (!cell.active) exports().vr_js_retire(pointer);
    }
    slots[Number(ref & mask)].retire = retire;
    cell.invoke = (receiver, args) => {
      if (closed) return;
      const previous = frame;
      frame = { borrowed: [], tag: '' };
      cell.active++;
      try {
        frame.borrowed.push(keep(receiver, true));
        for (const arg of args) frame.borrowed.push(keep(arg, true));
        const status = exports().vr_js_event(pointer, args.length);
        if (status !== 0) {
          const tag = frame.tag || 'NoMemory';
          throw Object.assign(new Error('Varemara callback: ' + tag), { tag });
        }
      } finally {
        for (const h of frame.borrowed) release(h);
        frame = previous;
        cell.active--;
        if (!cell.active && !cell.invoke) exports().vr_js_retire(pointer);
        if (closed && !frame) clear();
        flush();
      }
    };
    return ref;
  }
  function clear() {
    for (const slot of slots) if (slot.ref !== null) release(slot.ref);
  }
  function dispose() {
    if (closed) return;
    closed = true;
    if (!frame) clear();
  }
  function value(op, ref, other, p, n, data, count) {
    try {
      const x = get(ref);
      const key = () => decoder.decode(at(p, n));
      switch (op) {
        case 0: return keep(globalThis);
        case 1:
          if (ref > 1n && slots[Number(ref & mask)].borrowed) throw invalid;
          release(ref);
          return 0n;
        case 2: return BigInt(type(x));
        case 3: return keep(Reflect.get(object(x), key()));
        case 4: Reflect.set(object(x), key(), get(other)); return 0n;
        case 5: Reflect.deleteProperty(object(x), key()); return 0n;
        case 6: {
          const a = args(data, count);
          const f = Reflect.get(object(x), key());
          if (typeof f !== 'function') throw mismatch;
          return keep(Reflect.apply(f, x, a));
        }
        case 7:
        case 8: {
          if (typeof x !== 'function') throw mismatch;
          const a = args(data, count);
          return keep(op === 7 ? Reflect.apply(x, undefined, a) : Reflect.construct(x, a));
        }
        case 9: return keep(view(data, 8).getFloat64(0, true));
        case 10: return keep(other !== 0n);
        case 11: return keep(key());
        case 12: return BigInt(x === get(other));
        case 13:
          if (typeof x !== 'number') throw mismatch;
          view(data, 8).setFloat64(0, x, true);
          return 0n;
        case 14:
          if (typeof x !== 'boolean') throw mismatch;
          return BigInt(x);
        case 15: return BigInt(encoder.encode(text(x)).length);
        case 16: return BigInt(encoder.encodeInto(text(x), at(data, count)).written);
        case 17:
        case 18: {
          if (!(x instanceof Uint8Array || x instanceof Uint8ClampedArray)) throw mismatch;
          const size = Math.min(count, x.length);
          const part = x.subarray(0, size);
          if (op === 17) at(data, size).set(part);
          else part.set(at(data, size));
          return BigInt(size);
        }
        case 19: {
          const n = object(x).length;
          if (!Number.isInteger(n) || n < 0 || n > 0x7fffffff) throw mismatch;
          return BigInt(n);
        }
        case 20: return keep(Reflect.get(object(x), count));
        case 21: Reflect.set(object(x), count, get(other)); return 0n;
        case 22: return BigInt(!!x);
        case 23: return BigInt(x instanceof get(other));
        case 24: return keep(x);
        case 25: return BigInt(Number.isNaN(x));
        case 26: return BigInt(live);
        case 27: return register(data);
        case 28: return frame.borrowed[count + 1];
        case 29: frame.tag = key(); return 0n;
        default: return -4n;
      }
    } catch (e) {
      if (e instanceof Exit) throw e;
      if (e === invalid) return -1n;
      if (e === mismatch) return -2n;
      if (e === full) return -5n;
      return -3n;
    }
  }
  return { value, dispose, closed: () => closed };
}

// start binds the host imports to one module and its memory.
async function start(source, options) {
  const console = options.write ? { write: options.write, flush() {} } : lines();
  const module = source instanceof WebAssembly.Module ? source : await WebAssembly.compile(source);
  let shown;
  const at = (p, n) => new Uint8Array(shown.memory.buffer, p >>> 0, n);
  const host = values(at, () => shown, console.flush);
  const instance = await WebAssembly.instantiate(module, {
    varemara: {
      value: host.value,
      write: (fd, p, n) => console.write(fd, at(p, n)),
      now: () => performance.timeOrigin + performance.now(),
      random(p, n) {
        // The browser gives at most 65536 bytes at once.
        for (let i = 0; i < n; i += 65536) crypto.getRandomValues(at(p + i, Math.min(n - i, 65536)));
      },
      exit(code) { throw new Exit(code); },
    },
  });
  shown = instance.exports;
  return { shown, flush: console.flush, host };
}

// run runs a program: it calls its function main, and returns its exit code when it
// has ended. A fault of the module, such as a stack that overflows, is thrown.
export async function run(source, options = {}) {
  const { shown, flush, host } = await start(source, options);
  try {
    shown._start();
    return 0;
  } catch (e) {
    if (e instanceof Exit) return e.code;
    throw e;
  } finally {
    host.dispose();
    flush();
  }
}

const cleanup = Symbol('varemara.dispose');

// dispose prevents further calls to a library and retires its callbacks.
// An invocation in progress keeps its captures until it returns.
export function dispose(lib) { lib[cleanup](); }

// load starts a library, which "varemara build -lib shared" wrote, and returns an
// object with its functions and with
//
//   text(p, n)     the string of the n bytes at p in the memory of the module, which
//                  are UTF-8;
//   bytes(string)  puts the string into the memory of the module, as UTF-8, and
//                  returns { p, n }: its address and its length. vr_free(p) gives the
//                  memory back;
//   memory         the memory of the module, a WebAssembly.Memory.
//
// A function that ends the module, with a panic for example, throws an error whose
// code is the exit code. The module cannot be used after it.
export async function load(source, options = {}) {
  const { shown, flush, host } = await start(source, options);
  const lib = {
    [cleanup]: host.dispose,
    text(p, n) {
      if (host.closed()) throw new Error('module disposed');
      return new TextDecoder().decode(new Uint8Array(shown.memory.buffer, p >>> 0, n));
    },
    bytes(string) {
      if (host.closed()) throw new Error('module disposed');
      const data = new TextEncoder().encode(string);
      const p = shown.vr_alloc(data.length) >>> 0;
      if (p === 0 && data.length > 0) throw new Error('the module has no memory left');
      new Uint8Array(shown.memory.buffer, p, data.length).set(data);
      return { p, n: data.length };
    },
  };
  for (const [name, value] of Object.entries(shown)) {
    if (typeof value !== 'function') {
      lib[name] = value;
    } else if (!['_initialize', 'vr_js_retire', 'vr_js_event'].includes(name)) {
      lib[name] = (...args) => {
        if (host.closed()) throw new Error('module disposed');
        try {
          return value(...args);
        } finally {
          flush();
        }
      };
    }
  }
  try {
    shown._initialize();
  } catch (e) {
    host.dispose();
    throw e;
  } finally {
    flush();
  }
  return lib;
}
