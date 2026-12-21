package testutil

import (
	"fmt"
	"strings"
)

// The checks of strict C that read the control flow (SPEC §22.11, SC-3 to
// SC-5). Each takes the tokens of one file of C and returns the places that
// break its rule.

// A Finding is a place of a C file that breaks a rule of strict C.
type Finding struct {
	Line int    // the line of the C file
	Text string // what is wrong there
}

// CheckReturns is SC-3: a function with a result has one return, its last
// statement, and one without a result has none.
func CheckReturns(tokens []CToken) []Finding {
	return onCode(tokens, func(code []CToken) []Finding {
		var found []Finding
		for _, f := range cFuncs(code) {
			returns := 0
			for i := f.open; i < f.end; i++ {
				if code[i].Kind != CIdent || code[i].Text != "return" {
					continue
				}
				returns++
				semi := i
				for semi < f.end && code[semi].Text != ";" {
					semi++
				}
				switch {
				case !f.result:
					found = append(found, Finding{code[i].Line, f.name + " has no result, and a return"})
				case returns > 1:
					found = append(found, Finding{code[i].Line, f.name + " has another return"})
				case semi+1 != f.end:
					found = append(found, Finding{code[i].Line, "the return of " + f.name + " is not its last statement"})
				}
			}
			if f.result && returns == 0 {
				found = append(found, Finding{code[f.open].Line, f.name + " has a result, and no return"})
			}
		}
		return found
	})
}

// CheckJumps is SC-4: no goto and no label, no continue, and no break but the
// one of a switch, so that a loop is left through its condition; and no for
// without one.
func CheckJumps(tokens []CToken) []Finding {
	return onCode(tokens, func(code []CToken) []Finding {
		var found []Finding
		var braces []string // for each open brace, "switch", "while" or ""
		for i, t := range code {
			switch {
			case t.Text == "{":
				braces = append(braces, headOf(code, i))
			case t.Text == "}" && len(braces) > 0:
				braces = braces[:len(braces)-1]
			case t.Kind != CIdent:
			case t.Text == "goto" || t.Text == "continue":
				found = append(found, Finding{t.Line, "a " + t.Text})
			case t.Text == "for":
				if noCondition(code, i+1) {
					found = append(found, Finding{t.Line, "a for without a condition"})
				}
			case t.Text == "break":
				in := ""
				for _, b := range braces {
					if b != "" {
						in = b
					}
				}
				if in != "switch" {
					found = append(found, Finding{t.Line, "a break that leaves no switch"})
				}
			case t.Text != "default" && i > 0 && i+1 < len(code) && code[i+1].Text == ":" && len(braces) > 0 &&
				strings.Contains("; { }", code[i-1].Text):
				found = append(found, Finding{t.Line, "the label " + t.Text})
			}
		}
		return found
	})
}

// CheckBraces is SC-5: every if, else and while has braces; every switch has
// a default, and every case of it ends with break.
func CheckBraces(tokens []CToken) []Finding {
	return onCode(tokens, func(code []CToken) []Finding {
		var found []Finding
		for i, t := range code {
			if t.Kind != CIdent || i+1 >= len(code) {
				continue
			}
			switch t.Text {
			case "do":
				if code[i+1].Text != "{" {
					found = append(found, Finding{t.Line, "do without braces"})
				}
			case "else":
				if next := code[i+1].Text; next != "{" && next != "if" {
					found = append(found, Finding{t.Line, "else without braces"})
				}
			case "if", "while", "for", "switch":
				body := matching(code, i+1) + 1
				if t.Text == "while" && i > 0 && code[i-1].Text == "}" && doOf(code, i-1) {
					continue // the end of a do
				}
				if body >= len(code) || code[body].Text != "{" {
					found = append(found, Finding{t.Line, t.Text + " without braces"})
				} else if t.Text == "switch" {
					found = append(found, checkSwitch(code, body)...)
				}
			}
		}
		return found
	})
}

// checkSwitch checks the body of a switch that starts with the brace at open.
func checkSwitch(code []CToken, open int) []Finding {
	var found []Finding
	end := matching(code, open)
	hasDefault := false
	depth := 0
	first := true
	for i := open + 1; i < end; i++ {
		switch text := code[i].Text; {
		case text == "{":
			depth++
		case text == "}":
			depth--
		case depth == 0 && code[i].Kind == CIdent && (text == "case" || text == "default"):
			hasDefault = hasDefault || text == "default"
			// The statement before a case is a break, or another case.
			if !first && code[i-1].Text != ":" && (code[i-1].Text != ";" || code[i-2].Text != "break") {
				found = append(found, Finding{code[i].Line, "the case before this one does not end with break"})
			}
			first = false
		}
	}
	if !hasDefault {
		found = append(found, Finding{code[open].Line, "a switch without default"})
	}
	if end >= 2 && (code[end-1].Text != ";" || code[end-2].Text != "break") {
		found = append(found, Finding{code[end].Line, "the last case does not end with break"})
	}
	return found
}

// A cFunc is the definition of a function in a file of C.
type cFunc struct {
	name      string
	result    bool // it has one: it is not void
	open, end int  // the tokens of its braces
}

// cFuncs returns the functions that code defines: a name with parentheses
// and then a brace, outside every other brace.
func cFuncs(code []CToken) []cFunc {
	var list []cFunc
	start := 0 // of the declaration
	for i := 0; i < len(code); i++ {
		switch code[i].Text {
		case ";":
			start = i + 1
		case "{":
			end := matching(code, i)
			if name := i - 1; i > start && code[i-1].Text == ")" {
				for depth := 0; name > start; name-- {
					if code[name].Text == ")" {
						depth++
					} else if code[name].Text == "(" {
						if depth--; depth == 0 {
							break
						}
					}
				}
				name--
				if name > start && code[name].Kind == CIdent {
					list = append(list, cFunc{name: code[name].Text, result: code[name-1].Text != "void", open: i, end: end})
				}
			}
			i = end
			if i+1 < len(code) && code[i+1].Text != ";" {
				start = i + 1
			}
		}
	}
	return list
}

// matching returns the index of the bracket that closes the one at open, or
// the end of code.
func matching(code []CToken, open int) int {
	depth := 0
	for i := open; i < len(code); i++ {
		switch code[i].Text {
		case "(", "{", "[":
			depth++
		case ")", "}", "]":
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return len(code) - 1
}

// noCondition reports whether the for with the parenthesis at open has nothing
// between its two semicolons.
func noCondition(code []CToken, open int) bool {
	for i := open; i+1 < len(code); i++ {
		if code[i].Text == ";" {
			return code[i+1].Text == ";"
		}
	}
	return false
}

// doOf reports whether the brace that closes at end is the body of a do.
func doOf(code []CToken, end int) bool {
	depth := 0
	for i := end; i > 0; i-- {
		switch code[i].Text {
		case "}":
			depth++
		case "{":
			if depth--; depth == 0 {
				return code[i-1].Text == "do"
			}
		}
	}
	return false
}

// headOf returns what the brace at i belongs to: "switch", "while", "for",
// "do", or "" for anything else.
func headOf(code []CToken, i int) string {
	if i > 0 && code[i-1].Text == "do" {
		return "do"
	}
	if i == 0 || code[i-1].Text != ")" {
		return ""
	}
	depth := 0
	for j := i - 1; j > 0; j-- {
		switch code[j].Text {
		case ")":
			depth++
		case "(":
			if depth--; depth == 0 {
				if head := code[j-1].Text; head == "switch" || head == "while" || head == "for" {
					return head
				}
				return ""
			}
		}
	}
	return ""
}

// onCode runs check on the code of a file, without its comments and the lines
// of the preprocessor: once with the first branch of every #if, once with the
// last one, and once on the text of each macro. A place that is found more
// than once is reported once.
func onCode(tokens []CToken, check func(code []CToken) []Finding) []Finding {
	var found []Finding
	seen := map[Finding]bool{}
	add := func(list []Finding) {
		for _, f := range list {
			if !seen[f] {
				seen[f] = true
				found = append(found, f)
			}
		}
	}
	add(check(branch(tokens, false)))
	add(check(branch(tokens, true)))
	for _, t := range tokens {
		if t.Kind != CDirective || !strings.HasPrefix(t.Text, "#define") {
			continue
		}
		text := strings.ReplaceAll(strings.TrimPrefix(t.Text, "#define"), "\\\n", " ")
		body, err := TokenizeC("macro", []byte(text))
		if err != nil {
			found = append(found, Finding{t.Line, fmt.Sprintf("a macro that is not C: %v", err)})
			continue
		}
		// The name of the macro and its parameters are no code.
		if len(body) > 1 && body[1].Text == "(" && body[1].Col == body[0].Col+len(body[0].Text) {
			body = body[matching(body, 1)+1:]
		} else if len(body) > 0 {
			body = body[1:]
		}
		for i := range body {
			body[i].Line = t.Line
		}
		add(check(body))
	}
	return found
}

// branch returns the code of a file with one branch of every #if: the first,
// or the last.
func branch(tokens []CToken, last bool) []CToken {
	type group struct {
		start int // the length of the code before the #if
		first bool
	}
	var code []CToken
	var open []group
	hidden := 0 // how many of the open groups are in a branch that is left out
	for _, t := range tokens {
		switch t.Kind {
		case CComment:
		case CDirective:
			word := strings.TrimLeft(strings.TrimPrefix(t.Text, "#"), " \t")
			switch {
			case strings.HasPrefix(word, "if"):
				open = append(open, group{start: len(code), first: true})
			case (strings.HasPrefix(word, "el")) && len(open) > 0:
				g := &open[len(open)-1]
				if last {
					code = code[:g.start]
				} else if g.first {
					hidden++
				}
				g.first = false
			case strings.HasPrefix(word, "endif") && len(open) > 0:
				if !last && !open[len(open)-1].first {
					hidden--
				}
				open = open[:len(open)-1]
			}
		default:
			if hidden == 0 {
				code = append(code, t)
			}
		}
	}
	return code
}
