; shift-right-plain: x >> c
;   becomes x plain>> c
;   when c < bits
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint8
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(assert (bvult c (_ bv8 64)))
(assert (or (not (= (ite (bvult c (_ bv8 64)) (bvlshr x ((_ extract 7 0) c)) (_ bv0 8)) (bvlshr x ((_ extract 7 0) c)))) (not (bvult c (_ bv8 64)))))
(check-sat)
(reset)

; T is int8
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(assert (bvult c (_ bv8 64)))
(assert (or (not (= (ite (bvult c (_ bv8 64)) (bvashr x ((_ extract 7 0) c)) (bvashr x (_ bv7 8))) (bvashr x ((_ extract 7 0) c)))) (not (bvult c (_ bv8 64)))))
(check-sat)
(reset)

; T is uint16
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(assert (bvult c (_ bv16 64)))
(assert (or (not (= (ite (bvult c (_ bv16 64)) (bvlshr x ((_ extract 15 0) c)) (_ bv0 16)) (bvlshr x ((_ extract 15 0) c)))) (not (bvult c (_ bv16 64)))))
(check-sat)
(reset)

; T is int16
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(assert (bvult c (_ bv16 64)))
(assert (or (not (= (ite (bvult c (_ bv16 64)) (bvashr x ((_ extract 15 0) c)) (bvashr x (_ bv15 16))) (bvashr x ((_ extract 15 0) c)))) (not (bvult c (_ bv16 64)))))
(check-sat)
(reset)

; T is uint32
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(assert (bvult c (_ bv32 64)))
(assert (or (not (= (ite (bvult c (_ bv32 64)) (bvlshr x ((_ extract 31 0) c)) (_ bv0 32)) (bvlshr x ((_ extract 31 0) c)))) (not (bvult c (_ bv32 64)))))
(check-sat)
(reset)

; T is int32
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(assert (bvult c (_ bv32 64)))
(assert (or (not (= (ite (bvult c (_ bv32 64)) (bvashr x ((_ extract 31 0) c)) (bvashr x (_ bv31 32))) (bvashr x ((_ extract 31 0) c)))) (not (bvult c (_ bv32 64)))))
(check-sat)
(reset)

; T is uint64
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (bvult c (_ bv64 64)))
(assert (or (not (= (ite (bvult c (_ bv64 64)) (bvlshr x c) (_ bv0 64)) (bvlshr x c))) (not (bvult c (_ bv64 64)))))
(check-sat)
(reset)

; T is int64
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (bvult c (_ bv64 64)))
(assert (or (not (= (ite (bvult c (_ bv64 64)) (bvashr x c) (bvashr x (_ bv63 64))) (bvashr x c))) (not (bvult c (_ bv64 64)))))
(check-sat)
(reset)
