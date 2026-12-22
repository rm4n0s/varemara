; equal-too-exact: T(x) ~ c
;   becomes d
;   when (T(From(c)) != c) & (d == (0 ~ 1))
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is float64, From is float32, ~ is ==
(declare-const x (_ FloatingPoint 8 24))
(declare-const c (_ FloatingPoint 11 53))
(declare-const d Bool)
(assert (and (not (fp.eq ((_ to_fp 11 53) RNE ((_ to_fp 8 24) RNE c)) c)) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= (fp.eq ((_ to_fp 11 53) RNE x) c) d)))
(check-sat)
(reset)

; T is float64, From is float32, ~ is !=
(declare-const x (_ FloatingPoint 8 24))
(declare-const c (_ FloatingPoint 11 53))
(declare-const d Bool)
(assert (and (not (fp.eq ((_ to_fp 11 53) RNE ((_ to_fp 8 24) RNE c)) c)) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= (not (fp.eq ((_ to_fp 11 53) RNE x) c)) d)))
(check-sat)
(reset)
