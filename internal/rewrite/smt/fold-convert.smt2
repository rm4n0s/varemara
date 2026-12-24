; fold-convert: T(c)
;   becomes d
;   when d == T(c)
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint8, From is uint8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 8))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is uint8, From is int8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 8))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is uint8, From is uint16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is uint8, From is int16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is uint8, From is uint32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is uint8, From is int32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is uint8, From is uint64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is uint8, From is int64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is int8, From is uint8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 8))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is int8, From is int8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 8))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is int8, From is uint16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is int8, From is int16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is int8, From is uint32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is int8, From is int32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is int8, From is uint64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is int8, From is int64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 8))
(assert (= d ((_ extract 7 0) c)))
(assert (not (= ((_ extract 7 0) c) d)))
(check-sat)
(reset)

; T is uint16, From is uint8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 16))
(assert (= d ((_ zero_extend 8) c)))
(assert (not (= ((_ zero_extend 8) c) d)))
(check-sat)
(reset)

; T is uint16, From is int8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 16))
(assert (= d ((_ sign_extend 8) c)))
(assert (not (= ((_ sign_extend 8) c) d)))
(check-sat)
(reset)

; T is uint16, From is uint16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 16))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is uint16, From is int16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 16))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is uint16, From is uint32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 16))
(assert (= d ((_ extract 15 0) c)))
(assert (not (= ((_ extract 15 0) c) d)))
(check-sat)
(reset)

; T is uint16, From is int32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 16))
(assert (= d ((_ extract 15 0) c)))
(assert (not (= ((_ extract 15 0) c) d)))
(check-sat)
(reset)

; T is uint16, From is uint64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 16))
(assert (= d ((_ extract 15 0) c)))
(assert (not (= ((_ extract 15 0) c) d)))
(check-sat)
(reset)

; T is uint16, From is int64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 16))
(assert (= d ((_ extract 15 0) c)))
(assert (not (= ((_ extract 15 0) c) d)))
(check-sat)
(reset)

; T is int16, From is uint8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 16))
(assert (= d ((_ zero_extend 8) c)))
(assert (not (= ((_ zero_extend 8) c) d)))
(check-sat)
(reset)

; T is int16, From is int8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 16))
(assert (= d ((_ sign_extend 8) c)))
(assert (not (= ((_ sign_extend 8) c) d)))
(check-sat)
(reset)

; T is int16, From is uint16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 16))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is int16, From is int16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 16))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is int16, From is uint32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 16))
(assert (= d ((_ extract 15 0) c)))
(assert (not (= ((_ extract 15 0) c) d)))
(check-sat)
(reset)

; T is int16, From is int32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 16))
(assert (= d ((_ extract 15 0) c)))
(assert (not (= ((_ extract 15 0) c) d)))
(check-sat)
(reset)

; T is int16, From is uint64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 16))
(assert (= d ((_ extract 15 0) c)))
(assert (not (= ((_ extract 15 0) c) d)))
(check-sat)
(reset)

; T is int16, From is int64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 16))
(assert (= d ((_ extract 15 0) c)))
(assert (not (= ((_ extract 15 0) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 32))
(assert (= d ((_ zero_extend 24) c)))
(assert (not (= ((_ zero_extend 24) c) d)))
(check-sat)
(reset)

; T is uint32, From is int8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 32))
(assert (= d ((_ sign_extend 24) c)))
(assert (not (= ((_ sign_extend 24) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 32))
(assert (= d ((_ zero_extend 16) c)))
(assert (not (= ((_ zero_extend 16) c) d)))
(check-sat)
(reset)

; T is uint32, From is int16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 32))
(assert (= d ((_ sign_extend 16) c)))
(assert (not (= ((_ sign_extend 16) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 32))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is uint32, From is int32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 32))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is uint32, From is uint64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 32))
(assert (= d ((_ extract 31 0) c)))
(assert (not (= ((_ extract 31 0) c) d)))
(check-sat)
(reset)

; T is uint32, From is int64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 32))
(assert (= d ((_ extract 31 0) c)))
(assert (not (= ((_ extract 31 0) c) d)))
(check-sat)
(reset)

; T is int32, From is uint8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 32))
(assert (= d ((_ zero_extend 24) c)))
(assert (not (= ((_ zero_extend 24) c) d)))
(check-sat)
(reset)

; T is int32, From is int8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 32))
(assert (= d ((_ sign_extend 24) c)))
(assert (not (= ((_ sign_extend 24) c) d)))
(check-sat)
(reset)

; T is int32, From is uint16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 32))
(assert (= d ((_ zero_extend 16) c)))
(assert (not (= ((_ zero_extend 16) c) d)))
(check-sat)
(reset)

; T is int32, From is int16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 32))
(assert (= d ((_ sign_extend 16) c)))
(assert (not (= ((_ sign_extend 16) c) d)))
(check-sat)
(reset)

; T is int32, From is uint32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 32))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is int32, From is int32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 32))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is int32, From is uint64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 32))
(assert (= d ((_ extract 31 0) c)))
(assert (not (= ((_ extract 31 0) c) d)))
(check-sat)
(reset)

; T is int32, From is int64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 32))
(assert (= d ((_ extract 31 0) c)))
(assert (not (= ((_ extract 31 0) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 64))
(assert (= d ((_ zero_extend 56) c)))
(assert (not (= ((_ zero_extend 56) c) d)))
(check-sat)
(reset)

; T is uint64, From is int8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 64))
(assert (= d ((_ sign_extend 56) c)))
(assert (not (= ((_ sign_extend 56) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 64))
(assert (= d ((_ zero_extend 48) c)))
(assert (not (= ((_ zero_extend 48) c) d)))
(check-sat)
(reset)

; T is uint64, From is int16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 64))
(assert (= d ((_ sign_extend 48) c)))
(assert (not (= ((_ sign_extend 48) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 64))
(assert (= d ((_ zero_extend 32) c)))
(assert (not (= ((_ zero_extend 32) c) d)))
(check-sat)
(reset)

; T is uint64, From is int32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 64))
(assert (= d ((_ sign_extend 32) c)))
(assert (not (= ((_ sign_extend 32) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is uint64, From is int64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is int64, From is uint8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 64))
(assert (= d ((_ zero_extend 56) c)))
(assert (not (= ((_ zero_extend 56) c) d)))
(check-sat)
(reset)

; T is int64, From is int8
(declare-const c (_ BitVec 8))
(declare-const d (_ BitVec 64))
(assert (= d ((_ sign_extend 56) c)))
(assert (not (= ((_ sign_extend 56) c) d)))
(check-sat)
(reset)

; T is int64, From is uint16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 64))
(assert (= d ((_ zero_extend 48) c)))
(assert (not (= ((_ zero_extend 48) c) d)))
(check-sat)
(reset)

; T is int64, From is int16
(declare-const c (_ BitVec 16))
(declare-const d (_ BitVec 64))
(assert (= d ((_ sign_extend 48) c)))
(assert (not (= ((_ sign_extend 48) c) d)))
(check-sat)
(reset)

; T is int64, From is uint32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 64))
(assert (= d ((_ zero_extend 32) c)))
(assert (not (= ((_ zero_extend 32) c) d)))
(check-sat)
(reset)

; T is int64, From is int32
(declare-const c (_ BitVec 32))
(declare-const d (_ BitVec 64))
(assert (= d ((_ sign_extend 32) c)))
(assert (not (= ((_ sign_extend 32) c) d)))
(check-sat)
(reset)

; T is int64, From is uint64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)

; T is int64, From is int64
(declare-const c (_ BitVec 64))
(declare-const d (_ BitVec 64))
(assert (= d c))
(assert (not (= c d)))
(check-sat)
(reset)
