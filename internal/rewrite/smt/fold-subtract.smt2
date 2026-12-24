; fold-subtract: c - s
;   becomes d
;   when d == (c - s)
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint8
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d (_ BitVec 8))
(assert (= d (bvsub c s)))
(assert (not (= (bvsub c s) d)))
(check-sat)
(reset)

; T is int8
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d (_ BitVec 8))
(assert (= d (bvsub c s)))
(assert (not (= (bvsub c s) d)))
(check-sat)
(reset)

; T is uint16
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d (_ BitVec 16))
(assert (= d (bvsub c s)))
(assert (not (= (bvsub c s) d)))
(check-sat)
(reset)

; T is int16
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d (_ BitVec 16))
(assert (= d (bvsub c s)))
(assert (not (= (bvsub c s) d)))
(check-sat)
(reset)

; T is uint32
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d (_ BitVec 32))
(assert (= d (bvsub c s)))
(assert (not (= (bvsub c s) d)))
(check-sat)
(reset)

; T is int32
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d (_ BitVec 32))
(assert (= d (bvsub c s)))
(assert (not (= (bvsub c s) d)))
(check-sat)
(reset)

; T is uint64
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (= d (bvsub c s)))
(assert (not (= (bvsub c s) d)))
(check-sat)
(reset)

; T is int64
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (= d (bvsub c s)))
(assert (not (= (bvsub c s) d)))
(check-sat)
(reset)
