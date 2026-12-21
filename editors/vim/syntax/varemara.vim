" Vim syntax file for Varemara (SPEC §25.8, step 45.5). It has the groups of the grammar
" editors/varemara.tmLanguage.json: comments and the directives //vare:, strings with their
" escapes, numbers, the keywords (SPEC §4.3), the predeclared names (§4.4), and the names of
" declared functions and types.

if exists("b:current_syntax")
  finish
endif

syn case match

" The keywords (SPEC §4.3): those of the flow of a program, and the others.
syn keyword varemaraControl break case continue default defer else fallthrough for if range return switch fail try grow resume
syn keyword varemaraKeyword const func import interface map package struct type var cant grows context

" The predeclared names (SPEC §4.4).
syn keyword varemaraType bool byte rune int int8 int16 int32 int64 uint uint8 uint16 uint32 uint64 uintptr float32 float64 complex64 complex128 string any comparable error tag route place
syn keyword varemaraConstant true false nil iota
syn match varemaraBuiltin "\<\(new\|make\|free\|freeAll\|clone\|append\|len\|cap\|copy\|delete\|min\|max\|clear\|complex\|real\|imag\|panic\|print\|println\|here\|branch\)\ze\s*("
" The words for the test of the grammar, which checks that each is here:
" new make free freeAll clone append len cap copy delete min max clear complex real imag panic print println here branch

" The names that a declaration gives. A keyword wins over a match that starts where it does, so
" the name is matched behind its keyword.
syn match varemaraFunction "\(\<func\s\+\(([^()]*)\s*\)\=\)\@<=\h\w*"
syn match varemaraTypeName "\(\<type\s\+\)\@<=\h\w*"

" Comments, and the directives.
syn keyword varemaraTodo contained TODO FIXME XXX
syn match varemaraComment "//.*$" contains=varemaraTodo,@Spell
syn region varemaraComment start="/\*" end="\*/" contains=varemaraTodo,@Spell
syn match varemaraDirective "//vare:[A-Za-z_-]\+.*$"

" Strings, runes, and their escapes.
syn match varemaraEscape contained "\\\([abfnrtv\\'\"]\|\o\{3}\|x\x\{2}\|u\x\{4}\|U\x\{8}\)"
syn region varemaraString start=+"+ skip=+\\\\\|\\"+ end=+"+ end=+$+ contains=varemaraEscape
syn region varemaraRawString start=+`+ end=+`+
syn match varemaraRune "'\(\\\([abfnrtv\\'\"]\|\o\{3}\|x\x\{2}\|u\x\{4}\|U\x\{8}\)\|[^\\']\)'"

" Numbers: decimal, hexadecimal, binary, octal, floats, with "_" and the "i" of imaginary ones.
syn match varemaraNumber "\<\(0[xX][0-9A-Fa-f_]*\(\.[0-9A-Fa-f_]*\)\=\([pP][+-]\=[0-9_]\+\)\=\|0[bB][01_]\+\|0[oO][0-7_]\+\|\d[0-9_]*\(\.[0-9_]*\)\=\([eE][+-]\=[0-9_]\+\)\=\)i\=\>"
syn match varemaraNumber "\.\d[0-9_]*\([eE][+-]\=[0-9_]\+\)\=i\=\>"

" The arrow between the steps of a route.
syn match varemaraRouteArrow "->"

hi def link varemaraControl    Conditional
hi def link varemaraKeyword    Keyword
hi def link varemaraType       Type
hi def link varemaraConstant   Constant
hi def link varemaraBuiltin    Function
hi def link varemaraFunction   Function
hi def link varemaraTypeName   Type
hi def link varemaraComment    Comment
hi def link varemaraTodo       Todo
hi def link varemaraDirective  PreProc
hi def link varemaraEscape     SpecialChar
hi def link varemaraString     String
hi def link varemaraRawString  String
hi def link varemaraRune       Character
hi def link varemaraNumber     Number
hi def link varemaraRouteArrow Operator

let b:current_syntax = "varemara"
