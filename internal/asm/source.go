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

// SourceDialect selects the object format of the external assembler.
type SourceDialect uint8

const (
	// SourceELF is GNU assembler syntax for ELF.
	SourceELF SourceDialect = iota
	// SourceMachO is Apple assembler syntax for Mach-O.
	SourceMachO
	// SourceCOFF is GNU and LLVM assembler syntax for Windows.
	SourceCOFF
)

// ToolSource renders a previously assembled file in the target assembler's
// dialect. Use the parser's symbol operands for label scope and relocation
// spelling. In particular no executable bytes are copied from the object.
func (o *Object) ToolSource(dialect SourceDialect, diags *source.Diagnostics) string {
	file := o.Source
	apple := dialect == SourceMachO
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
			names := make([]string, len(s.args))
			for i, a := range s.args {
				names[i] = symbol(a.text)
			}
			args = strings.Join(names, ", ")
		case ".align":
			name = ".balign"
		case ".word":
			name = ".short"
		case ".rodata", ".section":
			name = ".section"
			args = sectionOf(s)
			if apple {
				if len("__"+strings.TrimPrefix(args, ".")) > 16 {
					diags.Add(file.Pos(s.off), "Mach-O section name for %s exceeds 16 bytes", args)
					return ""
				}
				args = o.machSection(args)
				break
			}
			if s.name == ".rodata" {
				if dialect == SourceCOFF {
					args = `.rdata,"dr"`
				}
				break
			}
			for _, section := range o.Sections {
				if section.Name != args {
					continue
				}
				switch {
				case dialect == SourceCOFF:
					switch {
					case section.Code:
						args += `,"xr"`
					case strings.HasPrefix(args, ".bss."):
						args += `,"bw"`
					case strings.HasPrefix(args, ".rodata."), strings.HasPrefix(args, ".note."):
						args += `,"dr"`
					default:
						args += `,"dw"`
					}
				case section.Code:
					args += `,"ax",@progbits`
				case strings.HasPrefix(args, ".note."):
					args += `,"a",@note`
				case strings.HasPrefix(args, ".bss."):
					args += `,"aw",@nobits`
				case strings.HasPrefix(args, ".rodata."):
					args += `,"a",@progbits`
				default:
					args += `,"aw",@progbits`
				}
				break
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
				if name == "jmp" && len(s.args) == 1 && s.args[0].kind == opFar {
					// LLVM and GNU as agree on the AT&T form of a far jump.
					a := s.args[0]
					fmt.Fprintf(&out, ".att_syntax\n\tljmpl $%d, $%s\n.intel_syntax noprefix\n", a.num, symbol(a.name))
					continue
				}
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

// machSection follows the native writer's machPlace. A data section that
// needs an address from the linker must be writable during relocation.
func (o *Object) machSection(name string) string {
	field := "__" + strings.TrimPrefix(name, ".")
	relocated := false
	for i, section := range o.Sections {
		if section.Name != name {
			continue
		}
		if section.Code {
			return "__TEXT," + field + ",regular,pure_instructions"
		}
		for _, r := range o.Relocs {
			if r.Section == i {
				relocated = true
				break
			}
		}
		break
	}
	switch {
	case name == ".bss" || strings.HasPrefix(name, ".bss."):
		return "__DATA," + field + ",zerofill"
	case name == ".init_array":
		return "__DATA,__mod_init_func,mod_init_funcs"
	case name == ".data.rel.ro" || name == ".rodata" && relocated:
		return "__DATA,__const"
	case name == ".rodata":
		return "__TEXT,__const"
	case strings.HasPrefix(name, ".note.") && !relocated:
		return "__TEXT," + field
	}
	return "__DATA," + field
}
