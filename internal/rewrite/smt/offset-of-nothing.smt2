; offset-of-nothing: x + (y * s)
;   becomes x
;   when s == 0
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint64
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const s (_ BitVec 64))
(assert (= s (_ bv0 64)))
(assert (not (= (bvadd x (bvmul y s)) x)))
(check-sat)
(reset)
