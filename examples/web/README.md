# web

A page that counts the words of a text while it is written. The counting is a library in Varemara, built for WebAssembly (SPEC §23.1 and §23.3); it uses `strings`, `unicode`, `slices` and a map, as a program does.

```
examples/web/run.sh
```

It builds the library, puts `index.html` beside it and serves the two on this machine: open <http://localhost:8000>. A page takes a module only from a server; any server of files will do. By hand it is

```
varemara build -lib shared -target js/wasm32 -o words.wasm .
python3 -m http.server
```

The build writes `words.wasm` and, beside it, `varemara.js`, which has the functions that the page and the module need for each other. It needs `clang` and `wasm-ld`.

`index.html` shows the whole of what a page does:

- `load` starts the module and returns an object with its exported functions;
- `bytes` puts a string into the memory of the module and returns its address and its length;
- `text` makes a string of the bytes at an address;
- `vr_free` gives back the memory that `bytes` took.
