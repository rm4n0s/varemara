package asm

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/rm4n0s/varemara/internal/source"
)

var (
	asmName     = regexp.MustCompile("[a-zA-Z_.][a-zA-Z_.0-9]*")
	asmSize     = regexp.MustCompile(`\b(byte|word|dword|qword|xmmword|ymmword)\s*\[`)
	asmRelative = regexp.MustCompile(`\[\s*rel\s+`)
	riscAddress = regexp.MustCompile(`\[\s*(\w+)\s*([+-]?\s*[\w+-]*)\s*\]`)
)

// ToolSource renders a previously assembled file in the target assembler's
// dialect. Use the parser's symbol operands for label scope and relocation
// spelling. In particular no executable bytes are copied from the object.
func (o *Object) ToolSource(apple bool, diags *source.Diagnostics) string {
	file := o.Source
	var out strings.Builder
	if o.Processor == AMD64 {
		out.WriteString(".intel_syntax noprefix\n")
	}
	if o.Processor == RISCV64 {
		out.WriteString(".option norvc\n.option norelax\n")
	}
	out.WriteString(".text\n")
	symbol := func(name string) string {
		if apple {
			return "_" + name
		}
		return name
	}
	src := string(file.Content)
	for _, s := range parse(file, diags, o.Processor) {
		name := s.name
		if s.kind == stmtLabel || s.kind == stmtLocalLabel {
			out.WriteString(symbol(name) + ":\n")
			continue
		}
		line, _, _ := strings.Cut(src[s.off:], "\n")
		line, _, _ = strings.Cut(line, "//")
		args := strings.TrimSpace(line[len(name):])
		refs := map[string]string{}
		for _, a := range s.args {
			if a.kind == opName || a.kind == opRel {
				refs[a.text] = symbol(a.name)
			}
		}
		if len(refs) > 0 {
			args = asmName.ReplaceAllStringFunc(args, func(s string) string {
				if n, ok := refs[s]; ok {
					return n
				}
				return s
			})
		}
		switch name {
		case ".global":
			name = ".globl"
			args = symbol(s.args[0].text)
		case ".align":
			name = ".balign"
		case ".word":
			name = ".short"
		case ".rodata":
			name = ".section"
			args = ".rodata"
			if apple {
				args = "__TEXT,__const"
			}
		case ".section":
			if apple {
				diags.Add(file.Pos(s.off), "cannot export a custom assembly section for Mach-O")
				return ""
			}
		case ".ascii", ".asciz":
			for _, a := range s.args {
				out.WriteString(".ascii \"")
				for _, b := range []byte(a.text) {
					fmt.Fprintf(&out, "\\%03o", b)
				}
				if name == ".asciz" {
					out.WriteString("\\000")
				}
				out.WriteString("\"\n")
			}
			continue
		}
		if s.kind == stmtInstruction {
			switch o.Processor {
			case AMD64:
				args = asmSize.ReplaceAllString(args, "$1 ptr [")
				args = asmRelative.ReplaceAllString(args, "[rip + ")
				if (name == "movabs" || name == "mov") && len(s.args) == 2 && s.args[1].kind == opName {
					a, b, _ := strings.Cut(args, ",")
					args = a + ", offset " + strings.TrimSpace(b)
				}
			case ARM64:
				if apple {
					if name == "adrp" {
						args += "@PAGE"
					}
					for _, a := range s.args {
						if a.kind == opRel {
							n := symbol(a.name)
							args = strings.ReplaceAll(args, ":lo12:"+n, n+"@PAGEOFF")
						}
					}
				}
			case RISCV64:
				if asmRelative.MatchString(args) {
					args = strings.ReplaceAll(asmRelative.ReplaceAllString(args, ""), "]", "")
				} else {
					args = riscAddress.ReplaceAllStringFunc(args, func(s string) string {
						m := riscAddress.FindStringSubmatch(s)
						offset := strings.TrimPrefix(strings.ReplaceAll(m[2], " ", ""), "+")
						if offset == "" {
							offset = "0"
						}
						return offset + "(" + m[1] + ")"
					})
				}
			}
		}
		out.WriteByte('\t')
		out.WriteString(name)
		if args != "" {
			out.WriteByte(' ')
			out.WriteString(args)
		}
		out.WriteByte('\n')
	}
	return out.String()
}
