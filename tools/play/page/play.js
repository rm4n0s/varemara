// The playground's page: the numbers of the lines beside the editor, and the buttons, which send
// the source to the server of this machine and show its answer. "Run in the page" gets a module of
// WebAssembly and runs it here (worker.js).
(function () {
  "use strict";
  var source = document.getElementById("source");
  var lines = document.getElementById("lines");
  var output = document.getElementById("output");
  var status = document.getElementById("status");
  var buttons = document.querySelectorAll("header button");

  function number() {
    var n = source.value.split("\n").length;
    var text = "";
    for (var i = 1; i <= n; i++) {
      text += i + "\n";
    }
    lines.textContent = text;
    lines.scrollTop = source.scrollTop;
  }

  // A tab writes a tab, as the format of the language has it.
  source.addEventListener("keydown", function (e) {
    if (e.key === "Tab" && !e.shiftKey) {
      e.preventDefault();
      var start = source.selectionStart;
      source.setRangeText("\t", start, source.selectionEnd, "end");
      number();
    } else if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) {
      e.preventDefault();
      ask("run");
    }
  });
  source.addEventListener("input", number);
  source.addEventListener("scroll", function () { lines.scrollTop = source.scrollTop; });

  function show(text, failed) {
    output.textContent = text;
    output.className = failed ? "failed" : "";
  }

  function ask(work) {
    buttons.forEach(function (b) { b.disabled = true; });
    status.textContent = work === "run" || work === "wasm" ? "Building and running..." : "Waiting...";
    fetch("/" + work, { method: "POST", headers: { "Content-Type": "text/plain; charset=utf-8" }, body: source.value })
      .then(function (r) {
        if (!r.ok) {
          return r.text().then(function (t) { throw new Error(t); });
        }
        if (r.headers.get("Content-Type") === "application/wasm") {
          return r.arrayBuffer().then(runHere);
        }
        return r.json();
      })
      .then(function (a) { answer(work, a); })
      .catch(function (e) { show("The server did not answer: " + e.message, true); })
      .then(function () {
        buttons.forEach(function (b) { b.disabled = false; });
        status.textContent = "";
      });
  }

  function answer(work, a) {
    if (a.diagnostics && a.diagnostics.length > 0) {
      show(a.diagnostics.join("\n"), true);
      return;
    }
    if (work === "run" || work === "wasm") {
      show(a.output + (a.exit === 0 ? "" : "\nexit code " + a.exit), a.exit !== 0);
    } else if (work === "fmt") {
      source.value = a.source;
      number();
      show("Formatted.", false);
    } else {
      show(a.findings.length > 0 ? a.findings.join("\n") : "vet found nothing.", a.findings.length > 0);
    }
  }

  // The limits of a program that runs in the page, which are those of one that the server runs.
  var maxTime = 10000;
  var maxOutput = 1 << 20;

  // runHere runs the module and answers as /run does.
  function runHere(module) {
    return new Promise(function (resolve) {
      var output = "";
      var worker = new Worker("/worker.js", { type: "module" });
      function end(code, why) {
        clearTimeout(timer);
        worker.terminate();
        resolve({ output: output + (why ? "\nThe program was stopped: " + why + ".\n" : ""), exit: code });
      }
      var timer = setTimeout(function () { end(-1, "it ran for longer than the limit of time"); }, maxTime);
      worker.onmessage = function (e) {
        output += e.data.output || "";
        if (output.length > maxOutput) {
          output = output.slice(0, maxOutput);
          end(-1, "it wrote more than the limit of output");
        } else if (e.data.exit !== undefined) {
          end(e.data.exit);
        }
      };
      worker.onerror = function (e) { end(-1, e.message || "the page cannot run it"); };
      worker.postMessage(module, [module]);
    });
  }

  document.getElementById("wasm").addEventListener("click", function () { ask("wasm"); });
  document.getElementById("run").addEventListener("click", function () { ask("run"); });
  document.getElementById("fmt").addEventListener("click", function () { ask("fmt"); });
  document.getElementById("vet").addEventListener("click", function () { ask("vet"); });
  number();
})();
