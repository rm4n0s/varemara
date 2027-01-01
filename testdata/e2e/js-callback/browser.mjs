// Exercise a real HTMLButtonElement offline. Inline the two local resources
// so the test needs neither a server nor file access from browser scripts.
import { readFile, writeFile } from 'node:fs/promises';
import { pathToFileURL } from 'node:url';
import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import assert from 'node:assert/strict';

const page = await readFile('index.html', 'utf8');
const test = `
const button = document.querySelector('button');
button.click();
const first = button.textContent;
button.textContent = 'removed';
button.click();
if (first === 'Clicked' && button.textContent === 'removed') {
  document.body.dataset.result = 'passed';
}
dispose(lib);
`;
const host = (await readFile('varemara.js')).toString('base64');
const wasm = (await readFile('event.wasm')).toString('base64');
await writeFile('test.html', page.replace('./varemara.js', 'data:text/javascript;base64,' + host)
  .replace('event.wasm', 'data:application/wasm;base64,' + wasm)
  .replace('</script>', test + '</script>'));
const { stdout } = await promisify(execFile)('timeout', [
  '-k', '3', '45', process.argv[2], '--headless', '--disable-gpu', '--no-first-run',
  '--disable-background-networking', '--user-data-dir=' + process.cwd() + '/profile',
  '--virtual-time-budget=3000', '--dump-dom', pathToFileURL('test.html').href,
], { maxBuffer: 8 << 20 });
assert.ok(stdout.includes('<body data-result="passed">'), 'button test did not complete');
console.log('DOM click delivered once, second click ignored after removal');
