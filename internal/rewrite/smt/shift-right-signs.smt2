; shift-right-signs: x >> c
;   becomes x plain>> d
;   when (c >= bits) & (d == (bits - 1))
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is int8
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (and (bvuge c (_ bv8 64)) (= d (bvsub (_ bv8 64) (_ bv1 64)))))
(assert (or (not (= (ite (bvult c (_ bv8 64)) (bvashr x ((_ extract 7 0) c)) (bvashr x (_ bv7 8))) (bvashr x ((_ extract 7 0) d)))) (not (bvult d (_ bv8 64)))))
(check-sat)
(reset)

; T is int16
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (and (bvuge c (_ bv16 64)) (= d (bvsub (_ bv16 64) (_ bv1 64)))))
(assert (or (not (= (ite (bvult c (_ bv16 64)) (bvashr x ((_ extract 15 0) c)) (bvashr x (_ bv15 16))) (bvashr x ((_ extract 15 0) d)))) (not (bvult d (_ bv16 64)))))
(check-sat)
(reset)

; T is int32
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (and (bvuge c (_ bv32 64)) (= d (bvsub (_ bv32 64) (_ bv1 64)))))
(assert (or (not (= (ite (bvult c (_ bv32 64)) (bvashr x ((_ extract 31 0) c)) (bvashr x (_ bv31 32))) (bvashr x ((_ extract 31 0) d)))) (not (bvult d (_ bv32 64)))))
(check-sat)
(reset)

; T is int64
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (and (bvuge c (_ bv64 64)) (= d (bvsub (_ bv64 64) (_ bv1 64)))))
(assert (or (not (= (ite (bvult c (_ bv64 64)) (bvashr x c) (bvashr x (_ bv63 64))) (bvashr x d))) (not (bvult d (_ bv64 64)))))
(check-sat)
(reset)
