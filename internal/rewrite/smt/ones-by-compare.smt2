; ones-by-compare: c
;   becomes ^(x ^ x)
;   when c == ^0
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint64
(declare-const c (_ BitVec 64))
(declare-const x (_ BitVec 64))
(assert (= c (bvnot (_ bv0 64))))
(assert (not (= c (bvnot (bvxor x x)))))
(check-sat)
(reset)
