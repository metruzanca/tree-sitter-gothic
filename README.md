# tree-sitter-gothic

A [tree-sitter](https://github.com/tree-sitter/tree-sitter) grammar for Gothic
`.gth` files.

A Gothic file is a Go file plus one or more `view` declarations. The grammar
inherits the Go grammar for the prelude and adds markup for views.

This grammar is derived from
[tree-sitter-templ](https://github.com/vrischmann/tree-sitter-templ) by Vincent
Rischmann. See [LICENSE](LICENSE).

## Development

```sh
npm install --ignore-scripts
node node_modules/tree-sitter-cli/install.js
npx tree-sitter generate
npx tree-sitter test
```

## Neovim

Install the parser with nvim-treesitter and enable it for `gothic` filetype.
The queries live in `queries/gothic/`.
