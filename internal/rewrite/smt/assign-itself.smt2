; assign-itself: x = x
;   becomes x
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint8
(declare-const x (_ BitVec 8))
(assert (not (= x x)))
(check-sat)
(reset)

; T is int8
(declare-const x (_ BitVec 8))
(assert (not (= x x)))
(check-sat)
(reset)

; T is uint16
(declare-const x (_ BitVec 16))
(assert (not (= x x)))
(check-sat)
(reset)

; T is int16
(declare-const x (_ BitVec 16))
(assert (not (= x x)))
(check-sat)
(reset)

; T is uint32
(declare-const x (_ BitVec 32))
(assert (not (= x x)))
(check-sat)
(reset)

; T is int32
(declare-const x (_ BitVec 32))
(assert (not (= x x)))
(check-sat)
(reset)

; T is uint64
(declare-const x (_ BitVec 64))
(assert (not (= x x)))
(check-sat)
(reset)

; T is int64
(declare-const x (_ BitVec 64))
(assert (not (= x x)))
(check-sat)
(reset)
