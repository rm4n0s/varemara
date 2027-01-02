// The same checks run in a browser and in Node's Web API implementation.
export async function check(load, dispose, bytes) {
  const app = await load(bytes);
  const pause = () => new Promise(resolve => setTimeout(resolve, 1));
  function assert(ok, message) {
    if (!ok) throw new Error(message);
  }
  function submit(kind, input) {
    globalThis.input = input;
    assert(app.submit(kind) === 1, 'submit ' + kind);
  }
  async function next(status = 1) {
    for (let i = 0; i < 100; i++) {
      const n = app.poll();
      if (n) {
        assert(n === status, 'completion status ' + n);
        return globalThis.result;
      }
      await pause();
    }
    throw new Error('completion timeout');
  }

  assert(app.boot() === 1, 'initialization');
  submit(1, Promise.resolve(17));
  assert(app.poll() === 0, 'returned to host');
  assert(await next() === 17, 'fulfilled value');
  submit(1, Promise.reject('refused'));
  assert(await next(2) === 'refused', 'rejected value');
  const target = new EventTarget();
  submit(3, target);
  submit(2);
  target.dispatchEvent(new Event('ping'));
  target.dispatchEvent(new Event('ping'));
  assert((await next()).type === 'ping', 'DOM delivery');
  assert(await next() === undefined, 'timer');
  assert(app.poll() === 0, 'one-shot listener');
  submit(4, 'data:text/plain,ready');
  assert(await (await next()).text() === 'ready', 'fetch');
  const reader = new ReadableStream({
    start(c) { c.enqueue(Uint8Array.of(42)); c.close(); },
  }).getReader();
  submit(5, reader);
  assert((await next()).value[0] === 42, 'stream chunk');
  submit(5, reader);
  assert((await next()).done, 'stream end');
  reader.releaseLock();
  let resolve;
  submit(1, new Promise(done => { resolve = done; }));
  assert(app.remove() === 1 && app.remove() === 0, 'removal');
  submit(1, Promise.resolve('replacement'));
  resolve(99);
  assert(await next() === 'replacement' && app.poll() === 0, 'stale result');
  submit(3, target);
  target.addEventListener('ping', () => app.remove(), {once: true});
  target.dispatchEvent(new Event('ping'));
  assert(app.poll() === 0, 'withdraw queued event during delivery');
  submit(1, new Promise(done => { resolve = done; }));
  submit(6);
  submit(3, target);
  for (let i=0; i<5; i++) submit(6);
  assert(app.submit(6) === -1, 'bounded queue');
  const count = app.notifications();
  assert(count === 9, 'notification count ' + count);
  assert(app.shutdown() === 1, 'retire handles');
  assert(app.boot() === 1, 'replacement loop');
  resolve(0);
  target.dispatchEvent(new Event('ping'));
  await pause();
  assert(app.notifications() === 0 && app.poll() === 0, 'disposed host');
  assert(app.shutdown() === 1, 'final retirement');
  dispose(app);
  delete globalThis.input;
  delete globalThis.result;
  return 'PASS promises, timer, DOM, fetch, stream, cancellation, disposal, zero handles and blocks';
}
