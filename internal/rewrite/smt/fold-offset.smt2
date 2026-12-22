; fold-offset: x + (c * s)
;   becomes x + d
;   when d == (c * s)
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint64
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (= d (bvmul c s)))
(assert (not (= (bvadd x (bvmul c s)) (bvadd x d))))
(check-sat)
(reset)
