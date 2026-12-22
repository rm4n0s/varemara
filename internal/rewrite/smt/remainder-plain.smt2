; remainder-plain: x % c
;   becomes x plain% c
;   when (c != 0) & (c != ^0)
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is int8
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (and (not (= c (_ bv0 8))) (not (= c (bvnot (_ bv0 8))))))
(assert (or (not (= (bvsrem x c) (bvsrem x c))) (= c (_ bv0 8)) (and (= x (_ bv128 8)) (= c (_ bv255 8)))))
(check-sat)
(reset)

; T is int16
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (and (not (= c (_ bv0 16))) (not (= c (bvnot (_ bv0 16))))))
(assert (or (not (= (bvsrem x c) (bvsrem x c))) (= c (_ bv0 16)) (and (= x (_ bv32768 16)) (= c (_ bv65535 16)))))
(check-sat)
(reset)

; T is int32
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (and (not (= c (_ bv0 32))) (not (= c (bvnot (_ bv0 32))))))
(assert (or (not (= (bvsrem x c) (bvsrem x c))) (= c (_ bv0 32)) (and (= x (_ bv2147483648 32)) (= c (_ bv4294967295 32)))))
(check-sat)
(reset)

; T is int64
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (and (not (= c (_ bv0 64))) (not (= c (bvnot (_ bv0 64))))))
(assert (or (not (= (bvsrem x c) (bvsrem x c))) (= c (_ bv0 64)) (and (= x (_ bv9223372036854775808 64)) (= c (_ bv18446744073709551615 64)))))
(check-sat)
(reset)
