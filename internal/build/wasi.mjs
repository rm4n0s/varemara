import { WASI } from 'node:wasi';
import { setFlagsFromString } from 'node:v8';
import { readFile } from 'node:fs/promises';
import { delimiter } from 'node:path';
// V8 calls the functions of WASI by a short way, in which a collection of garbage, which
// they may start, ends node 22 with a fault.
setFlagsFromString('--no-turbo-fast-api-calls');
const args = process.argv.slice(1);
const { VAREMARA_WASI_DIRS: dirs = '', ...env } = process.env;
const preopens = { '.': '.' };
for (const dir of dirs.split(delimiter)) if (dir) preopens[dir] = dir;
const wasi = new WASI({ version: 'preview1', args, env: { ...env, PWD: process.cwd() }, preopens, returnOnExit: true });
const module = await WebAssembly.compile(await readFile(args[0]));
const instance = await WebAssembly.instantiate(module, wasi.getImportObject());
process.exitCode = wasi.start(instance);
