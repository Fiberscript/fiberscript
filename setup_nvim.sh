#!/usr/bin/env bash
set -e

REPO_DIR="$(pwd)"
SRC="$REPO_DIR/extras/nvim"
NVIM="$HOME/.config/nvim"

mkdir -p "$SRC/ftdetect" "$SRC/syntax" "$NVIM/ftdetect" "$NVIM/syntax"

cat > "$SRC/ftdetect/fiberscript.lua" <<'EOF'
vim.filetype.add({ extension = { fbs = "fiberscript" } })
EOF

cat > "$SRC/syntax/fiberscript.vim" <<'EOF'
if exists("b:current_syntax")
  finish
endif

syntax keyword fsKeyword let fn if else while for break continue return
syntax keyword fsImport import
syntax keyword fsType int string bool byte
syntax keyword fsBool true false
syntax keyword fsBuiltin println

syntax match fsFunction "\<\h\w*\ze\s*("
syntax match fsNumber "\<\d\+\>"
syntax match fsOperator "[=+\-*/<>!&|%]"
syntax match fsDelimiter "[(){}\[\],.;]"

syntax match fsEscape "\\[nt0\"\\]" contained
syntax region fsString start=+"+ skip=+\\.+ end=+"+ contains=fsEscape

" keep after fsOperator so // wins over /
syntax match fsComment "//.*$"

highlight default link fsKeyword Statement
highlight default link fsImport PreProc
highlight default link fsType Type
highlight default link fsBool Boolean
highlight default link fsBuiltin Function
highlight default link fsFunction Function
highlight default link fsNumber Number
highlight default link fsOperator Operator
highlight default link fsDelimiter Delimiter
highlight default link fsEscape SpecialChar
highlight default link fsString String
highlight default link fsComment Comment

let b:current_syntax = "fiberscript"
EOF

ln -sf "$SRC/ftdetect/fiberscript.lua" "$NVIM/ftdetect/fiberscript.lua"
ln -sf "$SRC/syntax/fiberscript.vim" "$NVIM/syntax/fiberscript.vim"

echo "Done. Open a .fbs file in nvim."
