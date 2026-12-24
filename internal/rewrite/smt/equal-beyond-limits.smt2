; equal-beyond-limits: T(x) ~ c
;   becomes d
;   when ((c < T(least)) | (c > T(greatest))) & (d == (0 ~ 1))
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint16, From is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 8) (_ bv0 8))) (bvugt c ((_ zero_extend 8) (_ bv255 8)))) (= d (= (_ bv0 16) (_ bv1 16)))))
(assert (not (= (= ((_ zero_extend 8) x) c) d)))
(check-sat)
(reset)

; T is uint16, From is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 8) (_ bv0 8))) (bvugt c ((_ zero_extend 8) (_ bv255 8)))) (= d (not (= (_ bv0 16) (_ bv1 16))))))
(assert (not (= (not (= ((_ zero_extend 8) x) c)) d)))
(check-sat)
(reset)

; T is int16, From is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 8) (_ bv0 8))) (bvsgt c ((_ zero_extend 8) (_ bv255 8)))) (= d (= (_ bv0 16) (_ bv1 16)))))
(assert (not (= (= ((_ zero_extend 8) x) c) d)))
(check-sat)
(reset)

; T is int16, From is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 8) (_ bv0 8))) (bvsgt c ((_ zero_extend 8) (_ bv255 8)))) (= d (not (= (_ bv0 16) (_ bv1 16))))))
(assert (not (= (not (= ((_ zero_extend 8) x) c)) d)))
(check-sat)
(reset)

; T is int16, From is int8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 8) (_ bv128 8))) (bvsgt c ((_ sign_extend 8) (_ bv127 8)))) (= d (= (_ bv0 16) (_ bv1 16)))))
(assert (not (= (= ((_ sign_extend 8) x) c) d)))
(check-sat)
(reset)

; T is int16, From is int8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 8) (_ bv128 8))) (bvsgt c ((_ sign_extend 8) (_ bv127 8)))) (= d (not (= (_ bv0 16) (_ bv1 16))))))
(assert (not (= (not (= ((_ sign_extend 8) x) c)) d)))
(check-sat)
(reset)

; T is uint32, From is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 24) (_ bv0 8))) (bvugt c ((_ zero_extend 24) (_ bv255 8)))) (= d (= (_ bv0 32) (_ bv1 32)))))
(assert (not (= (= ((_ zero_extend 24) x) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 24) (_ bv0 8))) (bvugt c ((_ zero_extend 24) (_ bv255 8)))) (= d (not (= (_ bv0 32) (_ bv1 32))))))
(assert (not (= (not (= ((_ zero_extend 24) x) c)) d)))
(check-sat)
(reset)

; T is uint32, From is uint16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 16) (_ bv0 16))) (bvugt c ((_ zero_extend 16) (_ bv65535 16)))) (= d (= (_ bv0 32) (_ bv1 32)))))
(assert (not (= (= ((_ zero_extend 16) x) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 16) (_ bv0 16))) (bvugt c ((_ zero_extend 16) (_ bv65535 16)))) (= d (not (= (_ bv0 32) (_ bv1 32))))))
(assert (not (= (not (= ((_ zero_extend 16) x) c)) d)))
(check-sat)
(reset)

; T is int32, From is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 24) (_ bv0 8))) (bvsgt c ((_ zero_extend 24) (_ bv255 8)))) (= d (= (_ bv0 32) (_ bv1 32)))))
(assert (not (= (= ((_ zero_extend 24) x) c) d)))
(check-sat)
(reset)

; T is int32, From is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 24) (_ bv0 8))) (bvsgt c ((_ zero_extend 24) (_ bv255 8)))) (= d (not (= (_ bv0 32) (_ bv1 32))))))
(assert (not (= (not (= ((_ zero_extend 24) x) c)) d)))
(check-sat)
(reset)

; T is int32, From is int8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 24) (_ bv128 8))) (bvsgt c ((_ sign_extend 24) (_ bv127 8)))) (= d (= (_ bv0 32) (_ bv1 32)))))
(assert (not (= (= ((_ sign_extend 24) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 24) (_ bv128 8))) (bvsgt c ((_ sign_extend 24) (_ bv127 8)))) (= d (not (= (_ bv0 32) (_ bv1 32))))))
(assert (not (= (not (= ((_ sign_extend 24) x) c)) d)))
(check-sat)
(reset)

; T is int32, From is uint16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 16) (_ bv0 16))) (bvsgt c ((_ zero_extend 16) (_ bv65535 16)))) (= d (= (_ bv0 32) (_ bv1 32)))))
(assert (not (= (= ((_ zero_extend 16) x) c) d)))
(check-sat)
(reset)

; T is int32, From is uint16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 16) (_ bv0 16))) (bvsgt c ((_ zero_extend 16) (_ bv65535 16)))) (= d (not (= (_ bv0 32) (_ bv1 32))))))
(assert (not (= (not (= ((_ zero_extend 16) x) c)) d)))
(check-sat)
(reset)

; T is int32, From is int16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 16) (_ bv32768 16))) (bvsgt c ((_ sign_extend 16) (_ bv32767 16)))) (= d (= (_ bv0 32) (_ bv1 32)))))
(assert (not (= (= ((_ sign_extend 16) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 16) (_ bv32768 16))) (bvsgt c ((_ sign_extend 16) (_ bv32767 16)))) (= d (not (= (_ bv0 32) (_ bv1 32))))))
(assert (not (= (not (= ((_ sign_extend 16) x) c)) d)))
(check-sat)
(reset)

; T is uint64, From is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 56) (_ bv0 8))) (bvugt c ((_ zero_extend 56) (_ bv255 8)))) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= (= ((_ zero_extend 56) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 56) (_ bv0 8))) (bvugt c ((_ zero_extend 56) (_ bv255 8)))) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= (not (= ((_ zero_extend 56) x) c)) d)))
(check-sat)
(reset)

; T is uint64, From is uint16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 48) (_ bv0 16))) (bvugt c ((_ zero_extend 48) (_ bv65535 16)))) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= (= ((_ zero_extend 48) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 48) (_ bv0 16))) (bvugt c ((_ zero_extend 48) (_ bv65535 16)))) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= (not (= ((_ zero_extend 48) x) c)) d)))
(check-sat)
(reset)

; T is uint64, From is uint32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 32) (_ bv0 32))) (bvugt c ((_ zero_extend 32) (_ bv4294967295 32)))) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= (= ((_ zero_extend 32) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvult c ((_ zero_extend 32) (_ bv0 32))) (bvugt c ((_ zero_extend 32) (_ bv4294967295 32)))) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= (not (= ((_ zero_extend 32) x) c)) d)))
(check-sat)
(reset)

; T is int64, From is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 56) (_ bv0 8))) (bvsgt c ((_ zero_extend 56) (_ bv255 8)))) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= (= ((_ zero_extend 56) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 56) (_ bv0 8))) (bvsgt c ((_ zero_extend 56) (_ bv255 8)))) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= (not (= ((_ zero_extend 56) x) c)) d)))
(check-sat)
(reset)

; T is int64, From is int8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 56) (_ bv128 8))) (bvsgt c ((_ sign_extend 56) (_ bv127 8)))) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= (= ((_ sign_extend 56) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 56) (_ bv128 8))) (bvsgt c ((_ sign_extend 56) (_ bv127 8)))) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= (not (= ((_ sign_extend 56) x) c)) d)))
(check-sat)
(reset)

; T is int64, From is uint16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 48) (_ bv0 16))) (bvsgt c ((_ zero_extend 48) (_ bv65535 16)))) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= (= ((_ zero_extend 48) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 48) (_ bv0 16))) (bvsgt c ((_ zero_extend 48) (_ bv65535 16)))) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= (not (= ((_ zero_extend 48) x) c)) d)))
(check-sat)
(reset)

; T is int64, From is int16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 48) (_ bv32768 16))) (bvsgt c ((_ sign_extend 48) (_ bv32767 16)))) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= (= ((_ sign_extend 48) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 48) (_ bv32768 16))) (bvsgt c ((_ sign_extend 48) (_ bv32767 16)))) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= (not (= ((_ sign_extend 48) x) c)) d)))
(check-sat)
(reset)

; T is int64, From is uint32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 32) (_ bv0 32))) (bvsgt c ((_ zero_extend 32) (_ bv4294967295 32)))) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= (= ((_ zero_extend 32) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ zero_extend 32) (_ bv0 32))) (bvsgt c ((_ zero_extend 32) (_ bv4294967295 32)))) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= (not (= ((_ zero_extend 32) x) c)) d)))
(check-sat)
(reset)

; T is int64, From is int32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 32) (_ bv2147483648 32))) (bvsgt c ((_ sign_extend 32) (_ bv2147483647 32)))) (= d (= (_ bv0 64) (_ bv1 64)))))
(assert (not (= (= ((_ sign_extend 32) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (or (bvslt c ((_ sign_extend 32) (_ bv2147483648 32))) (bvsgt c ((_ sign_extend 32) (_ bv2147483647 32)))) (= d (not (= (_ bv0 64) (_ bv1 64))))))
(assert (not (= (not (= ((_ sign_extend 32) x) c)) d)))
(check-sat)
(reset)
