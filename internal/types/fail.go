package types

import (
	"go/constant"

	"github.com/rm4n0s/varemara/internal/ast"
)

// fail (SPEC §9.2). "fail Tag("message", key: value, ...)" makes an error
// with one of the tags of the function it stands in and returns it. No
// function makes the error of another: the tag is one of its own.

// failStmt checks a fail statement.
func (check *Checker) failStmt(s *ast.FailStmt) {
	check.tagCall(s)
	if s.Call == nil {
		check.failError(s)
		return
	}
	call := s.Call
	sig := check.sig
	var tag *TagName
	switch {
	case sig == nil || !sig.cant:
		check.errorf(s.Pos(), "fail in a function without cant: the function cannot fail (SPEC §9.1)")
	default:
		tags := 0
		for _, t := range sig.own {
			if t.outcome {
				if t.name == call.Tag.Name {
					check.errorf(call.Tag.Pos(), "fail: %s is an outcome, in the grows list of %s: fail makes an error, with a tag of the cant list", call.Tag.Name, check.funcName())
					check.recordUse(call.Tag, t)
					tags = -1
					break
				}
				continue
			}
			tags++
			if t.name == call.Tag.Name {
				tag = t
			}
		}
		switch {
		case tag != nil || tags < 0:
		case tags == 0:
			check.errorf(call.Tag.Pos(), "fail: %s is not in the cant list of %s, which has no tags: a bare cant passes on what its calls can't do", call.Tag.Name, check.funcName())
		default:
			check.errorf(call.Tag.Pos(), "fail: %s is not in the cant list of %s", call.Tag.Name, check.funcName())
		}
	}
	if tag != nil {
		tag.failed = true
		check.recordUse(call.Tag, tag)
	}

	// The message is for people, and a constant (P2).
	if call.Message == nil {
		check.errorf(call.Lparen, "fail needs a message: %s(\"what could not be done\")", call.Tag.Name)
	} else {
		var msg operand
		check.expr(&msg, call.Message)
		switch {
		case msg.mode == invalid:
		case msg.mode != constant_ || msg.val == nil || msg.val.Kind() != constant.String:
			check.errorf(msg.Pos(), "the message of fail is a constant string: what changes goes into the metadata, as key: value (SPEC §9.2)")
		default:
			check.convertUntyped(&msg, Typ[String])
		}
	}

	check.metaPairs(call.Pairs)
}

// metaPairs checks the metadata of a fail or a grow statement: each key
// once, and each value of a kind that an error and a leaf can hold.
func (check *Checker) metaPairs(pairs []*ast.MetaPair) {
	seen := map[string]bool{}
	for _, pair := range pairs {
		if seen[pair.Key.Name] {
			check.errorf(pair.Key.Pos(), "the key %s is given twice", pair.Key.Name)
		}
		seen[pair.Key.Name] = true
		var v operand
		check.expr(&v, pair.Value)
		if v.mode == invalid {
			continue
		}
		if isUntyped(v.typ) {
			if v.isNil() {
				check.errorf(v.Pos(), "the value of %s is nil: a value of the metadata is a bool, an integer, a float, a string or a tag", pair.Key.Name)
				continue
			}
			check.convertUntyped(&v, Default(v.typ))
			if v.mode == invalid {
				continue
			}
		}
		if !isMetaType(v.typ) {
			check.errorf(v.Pos(), "the value of %s is a %s: a value of the metadata is a bool, an integer, a float, a string or a tag", pair.Key.Name, v.typ)
		}
	}
}

// tagCall looks at "fail X" where X is a call of a name with plain
// arguments, which the parser cannot tell from the call of a function
// ("fail wrap(e)"): when the name is a tag, the statement makes an error,
// "fail Tag(message)", and is made that form here, so that a message
// that is a named constant is as good as a literal, and one that is no
// constant is said to be the mistake it is.
func (check *Checker) tagCall(s *ast.FailStmt) {
	if s.Call != nil {
		return
	}
	call, _ := unparenExpr(s.X).(*ast.CallExpr)
	if call == nil {
		return
	}
	id, _ := unparenExpr(call.Fun).(*ast.Ident)
	if id == nil {
		return
	}
	if _, isTag := check.lookup(id).(*TagName); !isTag {
		return
	}
	made := &ast.TagCall{Tag: id, Lparen: call.Lparen, Rparen: call.Rparen}
	if len(call.Args) > 0 {
		made.Message = call.Args[0]
		for _, extra := range call.Args[1:] {
			check.errorf(extra.Pos(), "after the message of fail come pairs, key: value")
			check.use(extra)
		}
	}
	s.Call, s.X = made, nil
}

// isMetaType reports whether an error can hold a value of the type t in
// its metadata (SPEC §9.2).
func isMetaType(t Type) bool {
	b, ok := t.Underlying().(*Basic)
	if !ok {
		return false
	}
	return b.info&(IsBoolean|IsInteger|IsFloat|IsString) != 0 || b.kind == Tag
}

// funcName names the function whose body is being checked, for a
// message.
func (check *Checker) funcName() string {
	if sig := check.sig; sig != nil && len(sig.own) > 0 {
		if owner := sig.own[0].owner; owner != "" {
			return owner
		}
		return "this function literal"
	}
	if check.sig != nil && check.lits[check.sig.scope] != nil {
		return "this function literal"
	}
	if d := check.decl; d != nil && d.fdecl != nil {
		return stepName(d.fdecl)
	}
	return "this function"
}
