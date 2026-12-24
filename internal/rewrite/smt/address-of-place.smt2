; address-of-place: &*x
;   becomes x
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint64
(declare-const x (_ BitVec 64))
(assert (not (= x x)))
(check-sat)
(reset)
