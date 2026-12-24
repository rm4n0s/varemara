; shift-left-all: x << c
;   becomes 0
;   when c >= bits
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint8
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(assert (bvuge c (_ bv8 64)))
(assert (not (= (ite (bvult c (_ bv8 64)) (bvshl x ((_ extract 7 0) c)) (_ bv0 8)) (_ bv0 8))))
(check-sat)
(reset)

; T is int8
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(assert (bvuge c (_ bv8 64)))
(assert (not (= (ite (bvult c (_ bv8 64)) (bvshl x ((_ extract 7 0) c)) (_ bv0 8)) (_ bv0 8))))
(check-sat)
(reset)

; T is uint16
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(assert (bvuge c (_ bv16 64)))
(assert (not (= (ite (bvult c (_ bv16 64)) (bvshl x ((_ extract 15 0) c)) (_ bv0 16)) (_ bv0 16))))
(check-sat)
(reset)

; T is int16
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(assert (bvuge c (_ bv16 64)))
(assert (not (= (ite (bvult c (_ bv16 64)) (bvshl x ((_ extract 15 0) c)) (_ bv0 16)) (_ bv0 16))))
(check-sat)
(reset)

; T is uint32
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(assert (bvuge c (_ bv32 64)))
(assert (not (= (ite (bvult c (_ bv32 64)) (bvshl x ((_ extract 31 0) c)) (_ bv0 32)) (_ bv0 32))))
(check-sat)
(reset)

; T is int32
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(assert (bvuge c (_ bv32 64)))
(assert (not (= (ite (bvult c (_ bv32 64)) (bvshl x ((_ extract 31 0) c)) (_ bv0 32)) (_ bv0 32))))
(check-sat)
(reset)

; T is uint64
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (bvuge c (_ bv64 64)))
(assert (not (= (ite (bvult c (_ bv64 64)) (bvshl x c) (_ bv0 64)) (_ bv0 64))))
(check-sat)
(reset)

; T is int64
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (bvuge c (_ bv64 64)))
(assert (not (= (ite (bvult c (_ bv64 64)) (bvshl x c) (_ bv0 64)) (_ bv0 64))))
(check-sat)
(reset)
