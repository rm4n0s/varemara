// The playground's page: the numbers of the lines beside the editor, and the three buttons, which
// send the source to the server of this machine and show its answer.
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
    status.textContent = work === "run" ? "Building and running..." : "Waiting...";
    fetch("/" + work, { method: "POST", headers: { "Content-Type": "text/plain; charset=utf-8" }, body: source.value })
      .then(function (r) {
        if (!r.ok) {
          return r.text().then(function (t) { throw new Error(t); });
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
    if (work === "run") {
      show(a.output + (a.exit === 0 ? "" : "\nexit code " + a.exit), a.exit !== 0);
    } else if (work === "fmt") {
      source.value = a.source;
      number();
      show("Formatted.", false);
    } else {
      show(a.findings.length > 0 ? a.findings.join("\n") : "vet found nothing.", a.findings.length > 0);
    }
  }

  document.getElementById("run").addEventListener("click", function () { ask("run"); });
  document.getElementById("fmt").addEventListener("click", function () { ask("fmt"); });
  document.getElementById("vet").addEventListener("click", function () { ask("vet"); });
  number();
})();
