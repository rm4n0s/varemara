# Editors

What an editor needs for Varemara (SPEC §25.8, step 45.5). The language server is the command
`varemara lsp`, which speaks the Language Server Protocol on its standard input and output: an
editor that knows the protocol starts it for the files that end in `.vare`, and gets the mistakes
and the findings of `vet` while a file is typed, formatting, hover, definitions, references, the
symbols, completion, the signature of a call and renaming. No extension for an editor is part of
this repository.

| File | What it is |
|---|---|
| `varemara.tmLanguage.json` | the grammar in the TextMate format, which GitHub, VS Code, Sublime Text and other editors read: comments and the directives `//vare:`, strings with their escapes, runes, numbers, the keywords, the predeclared names, and the names of declared functions and types. Its patterns are ones that Go's `regexp` runs too (no looking ahead or behind, no reference to a group) |
| `grammar_test.go`, `testdata/*.vare` | the test of the grammar: it applies the patterns line by line, and a comment below a line of a test file says what scope the columns of its carets have (`// ^^^^ keyword.control.varemara`; `// <- scope` for the column of its `//`; `-scope` for one that the columns do not have); every file of `testdata` is one that the parser takes, so a directive is never above a marker |
| `vim/syntax/varemara.vim`, `vim/ftdetect/varemara.vim` | the colours for Vim and Neovim, with the groups of the grammar, and the file type of `.vare` |

The command `varemara` must be on the path of the editor; `varemara lsp` finds the library itself.
The program of a file is the package of its directory, in the module of the nearest `vare.mod`
above it (SPEC §25.8).

## Vim

Copy the directory `vim` into `~/.vim` (`~/.config/nvim` for Neovim), or add it to the
`runtimepath`. Vim itself has no client of the protocol: a plugin that has one is started with
the command `varemara lsp` for the type `varemara`, as for Neovim below.

## Neovim

Neovim 0.11 and later have the client. In `init.lua`, with the directory `vim` of this one in the
`runtimepath` for the colours:

```lua
vim.filetype.add({ extension = { vare = "varemara" } })
vim.lsp.config("varemara", {
  cmd = { "varemara", "lsp" },
  filetypes = { "varemara" },
  root_markers = { "vare.mod", ".git" },
})
vim.lsp.enable("varemara")
```

The files that end in `.vare` are of the type `varemara`, and the server starts with the first
of them.

## Helix

In `~/.config/helix/languages.toml`; Helix finds the module by its `vare.mod`:

```toml
[language-server.varemara]
command = "varemara"
args = ["lsp"]

[[language]]
name = "varemara"
scope = "source.varemara"
file-types = ["vare"]
roots = ["vare.mod"]
comment-token = "//"
indent = { tab-width = 8, unit = "\t" }
language-servers = ["varemara"]
```

The language has no grammar of tree-sitter yet: Helix colours nothing, and the server gives the
rest.

## Emacs

Emacs 29 and later have the client `eglot`. In `init.el`, a mode for the files that end in `.vare`
and the server for it:

```elisp
(define-derived-mode varemara-mode prog-mode "Varemara"
  "A mode for the files of Varemara."
  (setq-local comment-start "// "))
(add-to-list 'auto-mode-alist '("\\.vare\\'" . varemara-mode))
(with-eval-after-load 'eglot
  (add-to-list 'eglot-server-programs '(varemara-mode "varemara" "lsp")))
(add-hook 'varemara-mode-hook #'eglot-ensure)
```
