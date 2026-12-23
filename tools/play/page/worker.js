// Runs a module that the server built, on a thread of its own: the page goes on while a program
// works, and can stop one that does not end.
import { run } from "/varemara.js";

onmessage = async function (e) {
  var decoder = new TextDecoder();
  function write(fd, bytes) {
    postMessage({ output: decoder.decode(bytes, { stream: true }) });
  }
  try {
    postMessage({ exit: await run(e.data, { write: write }) });
  } catch (err) {
    postMessage({ output: String(err) + "\n", exit: 2 });
  }
};
