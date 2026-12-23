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

// start makes an instance of the module and gives it the four functions that it
// needs. It returns what the module shows, and a function that hands the rest of a
// line to the console.
async function start(source, options) {
  const console = options.write ? { write: options.write, flush() {} } : lines();
  const module = source instanceof WebAssembly.Module ? source : await WebAssembly.compile(source);
  let shown;
  const at = (p, n) => new Uint8Array(shown.memory.buffer, p >>> 0, n);
  const instance = await WebAssembly.instantiate(module, {
    varemara: {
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
  return { shown, flush: console.flush };
}

// run runs a program: it calls its function main, and returns its exit code when it
// has ended. A fault of the module, such as a stack that overflows, is thrown.
export async function run(source, options = {}) {
  const { shown, flush } = await start(source, options);
  try {
    shown._start();
    return 0;
  } catch (e) {
    if (e instanceof Exit) return e.code;
    throw e;
  } finally {
    flush();
  }
}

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
  const { shown, flush } = await start(source, options);
  const lib = {
    text: (p, n) => new TextDecoder().decode(new Uint8Array(shown.memory.buffer, p >>> 0, n)),
    bytes(string) {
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
    } else if (name !== '_initialize') {
      lib[name] = (...args) => {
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
  } finally {
    flush();
  }
  return lib;
}
