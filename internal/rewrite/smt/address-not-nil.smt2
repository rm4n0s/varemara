; address-not-nil: x ~ c
;   becomes d
;   when (c == 0) & (d == (0 ~ 1))
;   given x != 0
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= c (_ bv0 64)) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= x (_ bv0 64))))
(assert (not (= (= x c) d)))
(check-sat)
(reset)

; T is uint64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= c (_ bv0 64)) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= x (_ bv0 64))))
(assert (not (= (not (= x c)) d)))
(check-sat)
(reset)
