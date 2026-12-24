; offset-zero: x + (c * s)
;   becomes x
;   when c == 0
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint64
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (bvadd x (bvmul c s)) x)))
(check-sat)
(reset)
