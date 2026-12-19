// coverage-html.mjs <page.html> [browser]
//
// Checks a page that "varemara coverage -html" wrote in a real browser, offline (SPEC §28.5, step
// 62.4): it starts the browser headless (google-chrome, or the one named), with the network off,
// opens the page from its file, and checks the search, the filters by kind and by evidence, the
// keys, the focus, a narrow and a wide layout, and the page with scripts off. It prints a line for
// each check, PASS or FAIL, and the requests that the page made (none but its file), and ends with
// the exit code 1 when a check failed, 2 when no browser could be started.
//
// It needs Node 22 or later (its WebSocket) and a Chromium browser. Run it from anywhere:
//
//	node scripts/coverage-html.mjs report.html
import { spawn } from "node:child_process";
import { mkdtempSync, rmSync, existsSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { pathToFileURL } from "node:url";

const [, , pageArg, browserArg] = process.argv;
if (!pageArg) {
  console.error("usage: node scripts/coverage-html.mjs <page.html> [browser]");
  process.exit(2);
}
const page = pathToFileURL(resolve(pageArg)).href;
const browser = browserArg || ["/usr/bin/google-chrome", "/usr/bin/chromium-browser", "/usr/bin/chromium"].find(existsSync);
if (!browser) {
  console.log("no browser: the checks in a browser were not run");
  process.exit(2);
}
const profile = mkdtempSync(join(tmpdir(), "coverage-html-"));
const port = 9300 + Math.floor(Math.random() * 500);
// The browser leads a process group of its own, which the end kills whole: its renderers too.
const proc = spawn(browser, ["--headless=new", `--remote-debugging-port=${port}`, `--user-data-dir=${profile}`, "--no-first-run", "--no-default-browser-check", "--disable-gpu", "about:blank"], { stdio: "ignore", detached: true });
let failed = 0;
const requests = [];

function done(code) {
  try {
    process.kill(-proc.pid, "SIGKILL");
  } catch {}
  rmSync(profile, { recursive: true, force: true });
  process.exit(code);
}

async function target() {
  for (let i = 0; i < 100; i++) {
    try {
      const list = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
      const t = list.find((x) => x.type === "page");
      if (t) return t;
    } catch {}
    await new Promise((r) => setTimeout(r, 100));
  }
  throw new Error("the browser did not start");
}

const t = await target().catch((e) => {
  console.log(`no browser: ${e.message}`);
  done(2);
});
const ws = new WebSocket(t.webSocketDebuggerUrl);
await new Promise((r) => ws.addEventListener("open", r, { once: true }));
let next = 0;
const waiting = new Map();
const events = [];
ws.addEventListener("message", (m) => {
  const msg = JSON.parse(m.data);
  if (msg.id && waiting.has(msg.id)) {
    waiting.get(msg.id)(msg);
    waiting.delete(msg.id);
  } else if (msg.method) {
    events.push(msg);
    if (msg.method === "Network.requestWillBeSent") requests.push(msg.params.request.url);
  }
});
function send(method, params = {}) {
  const id = ++next;
  ws.send(JSON.stringify({ id, method, params }));
  return new Promise((r) => waiting.set(id, r));
}
async function evaluate(expr) {
  const r = await send("Runtime.evaluate", { expression: expr, returnByValue: true });
  if (r.result.exceptionDetails) throw new Error(r.result.exceptionDetails.text + ": " + expr);
  return r.result.result.value;
}
async function load() {
  events.length = 0;
  await send("Page.navigate", { url: page });
  for (let i = 0; i < 100 && !events.some((e) => e.method === "Page.loadEventFired"); i++) {
    await new Promise((r) => setTimeout(r, 50));
  }
}
async function key(k, code, keyCode) {
  const text = k.length === 1 ? k : k === "Enter" ? "\r" : undefined;
  await send("Input.dispatchKeyEvent", { type: "keyDown", key: k, code, windowsVirtualKeyCode: keyCode, text });
  await send("Input.dispatchKeyEvent", { type: "keyUp", key: k, code, windowsVirtualKeyCode: keyCode });
}
function check(name, ok, detail = "") {
  console.log(`${ok ? "PASS" : "FAIL"} ${name}${detail ? ": " + detail : ""}`);
  if (!ok) failed++;
}

const version = await (await fetch(`http://127.0.0.1:${port}/json/version`)).json();
console.log(`browser: ${version.Browser}`);
console.log(`page: ${pageArg}`);
await send("Page.enable");
await send("Network.enable");
await send("Network.emulateNetworkConditions", { offline: true, latency: 0, downloadThroughput: -1, uploadThroughput: -1 });
await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 900, deviceScaleFactor: 1, mobile: false });
await load();

const total = await evaluate("document.querySelectorAll('li.item').length");
const visible = () => evaluate("document.querySelectorAll('li.item:not([hidden])').length");
check("the controls are shown with scripts on", await evaluate("!document.getElementById('controls').hidden"));
check("every item is shown at first", (await visible()) === total, `${total} items`);
const rows = await evaluate("Array.from(document.querySelectorAll('table.rows')[0].querySelectorAll('tbody tr')).map(r => Array.from(r.cells).map(c => c.textContent.trim()).filter(Boolean).join(' '))");
check("the summary has four rows", rows.length === 4, rows.join(" | "));

await evaluate("document.getElementById('search').value = 'updateuser'; document.getElementById('search').dispatchEvent(new Event('input', {bubbles: true}))");
const found = await evaluate("Array.from(document.querySelectorAll('li.item:not([hidden])')).map(li => li.dataset.search)");
check("the search keeps the routes that have its text", found.length > 0 && found.length < total && found.every((s) => s.includes("updateuser")), `${found.length} of ${total}`);
check("the status line says what is shown", (await evaluate("document.getElementById('shown').textContent")).startsWith(`${found.length} of ${total}`));

await evaluate("var s = document.getElementById('search'); s.value = ''; s.dispatchEvent(new Event('input', {bubbles: true}))");
await evaluate("var b = document.querySelector('input[name=status][value=asserted]'); b.click()");
const statuses = await evaluate("Array.from(document.querySelectorAll('li.item:not([hidden])')).map(li => li.dataset.status)");
check("the filter of evidence hides the asserted items", statuses.length > 0 && !statuses.includes("asserted"), `${statuses.length} shown`);
await evaluate("document.querySelector('input[name=status][value=asserted]').click()");
await evaluate("document.querySelector('input[name=kind][value=error-route]').click(); document.querySelector('input[name=kind][value=error-tag]').click()");
const kinds = await evaluate("Array.from(document.querySelectorAll('li.item:not([hidden])')).map(li => li.dataset.kind)");
check("the filter of kinds keeps the outcomes", kinds.length > 0 && kinds.every((k) => k.startsWith("outcome")), `${kinds.length} shown`);
const counts = await evaluate("Array.from(document.querySelectorAll('table.rows')[0].querySelectorAll('tbody tr')).map(r => Array.from(r.cells).map(c => c.textContent.trim()).filter(Boolean).join(' '))");
check("a filter does not change a count", JSON.stringify(counts) === JSON.stringify(rows));
await evaluate("document.querySelector('input[name=kind][value=error-route]').click(); document.querySelector('input[name=kind][value=error-tag]').click()");

await evaluate("document.body.focus()");
await key("/", "Slash", 191);
check("/ moves the focus to the search", await evaluate("document.activeElement === document.getElementById('search')"));
await evaluate("document.getElementById('search').value = 'audit'");
await key("Escape", "Escape", 27);
check("Escape clears the search", (await evaluate("document.getElementById('search').value")) === "" && (await visible()) === total);
// Chrome clears a field of type search on Escape by itself, and other browsers do not: an event
// that the page makes has no action of the browser, so only the script of the page can clear it.
await evaluate("(function(){ var s = document.getElementById('search'); s.focus(); s.value = 'audit'; s.dispatchEvent(new Event('input', {bubbles: true})); })()");
const narrowed = await visible();
await evaluate("document.getElementById('search').dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}))");
check("Escape clears the search by the script of the page", narrowed < total && (await evaluate("document.getElementById('search').value")) === "" && (await visible()) === total, `${narrowed} then ${await visible()} of ${total}`);

await evaluate("document.activeElement.blur()");
await key("Tab", "Tab", 9);
await key("Tab", "Tab", 9);
const focused = await evaluate("(function(){ var e = document.activeElement; var s = getComputedStyle(e); return [e.tagName, s.outlineStyle, s.outlineWidth].join(' '); })()");
check("the keyboard reaches the controls, with a visible focus", /^(INPUT|SUMMARY) solid 3px$/.test(focused), focused);
await evaluate("(function(){ var s = document.querySelector('li.item summary'); s.focus(); })()");
await key("Enter", "Enter", 13);
check("Enter opens an item from the keyboard", await evaluate("document.querySelector('li.item details').open"));

for (const [name, width] of [["narrow", 360], ["wide", 1600]]) {
  await send("Emulation.setDeviceMetricsOverride", { width, height: 800, deviceScaleFactor: 1, mobile: width < 500 });
  await load();
  const over = await evaluate("document.documentElement.scrollWidth - document.documentElement.clientWidth");
  check(`the ${name} layout (${width} px) has no sideways scrolling of the page`, over <= 0, `${over} px over`);
}

await send("Emulation.setScriptExecutionDisabled", { value: true });
await load();
check("with scripts off the controls stay hidden", await evaluate("document.getElementById('controls').hidden"));
check("with scripts off the summary and every item are there", (await evaluate("document.querySelectorAll('table.rows')[0].querySelectorAll('tbody tr').length")) === 4 && (await evaluate("document.querySelectorAll('li.item').length")) === total);
await send("Emulation.setScriptExecutionDisabled", { value: false });

const outside = requests.filter((u) => u !== page);
check("the page asks for nothing outside itself", outside.length === 0, outside.length ? outside.join(", ") : `${requests.length} request(s), all of the file`);
console.log(failed ? `${failed} check(s) failed` : "every check passed");
done(failed ? 1 : 0);
