; order-beyond-limits: T(x) ~ c
;   becomes d
;   when (d == (T(least) ~ c)) & (d == (T(greatest) ~ c))
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint8, From is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(declare-const d Bool)
(assert (and (= d (bvult (_ bv0 8) c)) (= d (bvult (_ bv255 8) c))))
(assert (not (= (bvult x c) d)))
(check-sat)
(reset)

; T is uint8, From is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(declare-const d Bool)
(assert (and (= d (bvule (_ bv0 8) c)) (= d (bvule (_ bv255 8) c))))
(assert (not (= (bvule x c) d)))
(check-sat)
(reset)

; T is uint8, From is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(declare-const d Bool)
(assert (and (= d (bvugt (_ bv0 8) c)) (= d (bvugt (_ bv255 8) c))))
(assert (not (= (bvugt x c) d)))
(check-sat)
(reset)

; T is uint8, From is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(declare-const d Bool)
(assert (and (= d (bvuge (_ bv0 8) c)) (= d (bvuge (_ bv255 8) c))))
(assert (not (= (bvuge x c) d)))
(check-sat)
(reset)

; T is int8, From is int8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(declare-const d Bool)
(assert (and (= d (bvslt (_ bv128 8) c)) (= d (bvslt (_ bv127 8) c))))
(assert (not (= (bvslt x c) d)))
(check-sat)
(reset)

; T is int8, From is int8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(declare-const d Bool)
(assert (and (= d (bvsle (_ bv128 8) c)) (= d (bvsle (_ bv127 8) c))))
(assert (not (= (bvsle x c) d)))
(check-sat)
(reset)

; T is int8, From is int8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(declare-const d Bool)
(assert (and (= d (bvsgt (_ bv128 8) c)) (= d (bvsgt (_ bv127 8) c))))
(assert (not (= (bvsgt x c) d)))
(check-sat)
(reset)

; T is int8, From is int8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(declare-const d Bool)
(assert (and (= d (bvsge (_ bv128 8) c)) (= d (bvsge (_ bv127 8) c))))
(assert (not (= (bvsge x c) d)))
(check-sat)
(reset)

; T is uint16, From is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvult ((_ zero_extend 8) (_ bv0 8)) c)) (= d (bvult ((_ zero_extend 8) (_ bv255 8)) c))))
(assert (not (= (bvult ((_ zero_extend 8) x) c) d)))
(check-sat)
(reset)

; T is uint16, From is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvule ((_ zero_extend 8) (_ bv0 8)) c)) (= d (bvule ((_ zero_extend 8) (_ bv255 8)) c))))
(assert (not (= (bvule ((_ zero_extend 8) x) c) d)))
(check-sat)
(reset)

; T is uint16, From is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvugt ((_ zero_extend 8) (_ bv0 8)) c)) (= d (bvugt ((_ zero_extend 8) (_ bv255 8)) c))))
(assert (not (= (bvugt ((_ zero_extend 8) x) c) d)))
(check-sat)
(reset)

; T is uint16, From is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvuge ((_ zero_extend 8) (_ bv0 8)) c)) (= d (bvuge ((_ zero_extend 8) (_ bv255 8)) c))))
(assert (not (= (bvuge ((_ zero_extend 8) x) c) d)))
(check-sat)
(reset)

; T is uint16, From is uint16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvult (_ bv0 16) c)) (= d (bvult (_ bv65535 16) c))))
(assert (not (= (bvult x c) d)))
(check-sat)
(reset)

; T is uint16, From is uint16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvule (_ bv0 16) c)) (= d (bvule (_ bv65535 16) c))))
(assert (not (= (bvule x c) d)))
(check-sat)
(reset)

; T is uint16, From is uint16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvugt (_ bv0 16) c)) (= d (bvugt (_ bv65535 16) c))))
(assert (not (= (bvugt x c) d)))
(check-sat)
(reset)

; T is uint16, From is uint16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvuge (_ bv0 16) c)) (= d (bvuge (_ bv65535 16) c))))
(assert (not (= (bvuge x c) d)))
(check-sat)
(reset)

; T is int16, From is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ zero_extend 8) (_ bv0 8)) c)) (= d (bvslt ((_ zero_extend 8) (_ bv255 8)) c))))
(assert (not (= (bvslt ((_ zero_extend 8) x) c) d)))
(check-sat)
(reset)

; T is int16, From is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ zero_extend 8) (_ bv0 8)) c)) (= d (bvsle ((_ zero_extend 8) (_ bv255 8)) c))))
(assert (not (= (bvsle ((_ zero_extend 8) x) c) d)))
(check-sat)
(reset)

; T is int16, From is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ zero_extend 8) (_ bv0 8)) c)) (= d (bvsgt ((_ zero_extend 8) (_ bv255 8)) c))))
(assert (not (= (bvsgt ((_ zero_extend 8) x) c) d)))
(check-sat)
(reset)

; T is int16, From is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ zero_extend 8) (_ bv0 8)) c)) (= d (bvsge ((_ zero_extend 8) (_ bv255 8)) c))))
(assert (not (= (bvsge ((_ zero_extend 8) x) c) d)))
(check-sat)
(reset)

; T is int16, From is int8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ sign_extend 8) (_ bv128 8)) c)) (= d (bvslt ((_ sign_extend 8) (_ bv127 8)) c))))
(assert (not (= (bvslt ((_ sign_extend 8) x) c) d)))
(check-sat)
(reset)

; T is int16, From is int8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ sign_extend 8) (_ bv128 8)) c)) (= d (bvsle ((_ sign_extend 8) (_ bv127 8)) c))))
(assert (not (= (bvsle ((_ sign_extend 8) x) c) d)))
(check-sat)
(reset)

; T is int16, From is int8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ sign_extend 8) (_ bv128 8)) c)) (= d (bvsgt ((_ sign_extend 8) (_ bv127 8)) c))))
(assert (not (= (bvsgt ((_ sign_extend 8) x) c) d)))
(check-sat)
(reset)

; T is int16, From is int8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ sign_extend 8) (_ bv128 8)) c)) (= d (bvsge ((_ sign_extend 8) (_ bv127 8)) c))))
(assert (not (= (bvsge ((_ sign_extend 8) x) c) d)))
(check-sat)
(reset)

; T is int16, From is int16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvslt (_ bv32768 16) c)) (= d (bvslt (_ bv32767 16) c))))
(assert (not (= (bvslt x c) d)))
(check-sat)
(reset)

; T is int16, From is int16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvsle (_ bv32768 16) c)) (= d (bvsle (_ bv32767 16) c))))
(assert (not (= (bvsle x c) d)))
(check-sat)
(reset)

; T is int16, From is int16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvsgt (_ bv32768 16) c)) (= d (bvsgt (_ bv32767 16) c))))
(assert (not (= (bvsgt x c) d)))
(check-sat)
(reset)

; T is int16, From is int16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(declare-const d Bool)
(assert (and (= d (bvsge (_ bv32768 16) c)) (= d (bvsge (_ bv32767 16) c))))
(assert (not (= (bvsge x c) d)))
(check-sat)
(reset)

; T is uint32, From is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvult ((_ zero_extend 24) (_ bv0 8)) c)) (= d (bvult ((_ zero_extend 24) (_ bv255 8)) c))))
(assert (not (= (bvult ((_ zero_extend 24) x) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvule ((_ zero_extend 24) (_ bv0 8)) c)) (= d (bvule ((_ zero_extend 24) (_ bv255 8)) c))))
(assert (not (= (bvule ((_ zero_extend 24) x) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvugt ((_ zero_extend 24) (_ bv0 8)) c)) (= d (bvugt ((_ zero_extend 24) (_ bv255 8)) c))))
(assert (not (= (bvugt ((_ zero_extend 24) x) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvuge ((_ zero_extend 24) (_ bv0 8)) c)) (= d (bvuge ((_ zero_extend 24) (_ bv255 8)) c))))
(assert (not (= (bvuge ((_ zero_extend 24) x) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvult ((_ zero_extend 16) (_ bv0 16)) c)) (= d (bvult ((_ zero_extend 16) (_ bv65535 16)) c))))
(assert (not (= (bvult ((_ zero_extend 16) x) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvule ((_ zero_extend 16) (_ bv0 16)) c)) (= d (bvule ((_ zero_extend 16) (_ bv65535 16)) c))))
(assert (not (= (bvule ((_ zero_extend 16) x) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvugt ((_ zero_extend 16) (_ bv0 16)) c)) (= d (bvugt ((_ zero_extend 16) (_ bv65535 16)) c))))
(assert (not (= (bvugt ((_ zero_extend 16) x) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvuge ((_ zero_extend 16) (_ bv0 16)) c)) (= d (bvuge ((_ zero_extend 16) (_ bv65535 16)) c))))
(assert (not (= (bvuge ((_ zero_extend 16) x) c) d)))
(check-sat)
(reset)

; T is uint32, From is uint32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvult (_ bv0 32) c)) (= d (bvult (_ bv4294967295 32) c))))
(assert (not (= (bvult x c) d)))
(check-sat)
(reset)

; T is uint32, From is uint32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvule (_ bv0 32) c)) (= d (bvule (_ bv4294967295 32) c))))
(assert (not (= (bvule x c) d)))
(check-sat)
(reset)

; T is uint32, From is uint32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvugt (_ bv0 32) c)) (= d (bvugt (_ bv4294967295 32) c))))
(assert (not (= (bvugt x c) d)))
(check-sat)
(reset)

; T is uint32, From is uint32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvuge (_ bv0 32) c)) (= d (bvuge (_ bv4294967295 32) c))))
(assert (not (= (bvuge x c) d)))
(check-sat)
(reset)

; T is int32, From is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ zero_extend 24) (_ bv0 8)) c)) (= d (bvslt ((_ zero_extend 24) (_ bv255 8)) c))))
(assert (not (= (bvslt ((_ zero_extend 24) x) c) d)))
(check-sat)
(reset)

; T is int32, From is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ zero_extend 24) (_ bv0 8)) c)) (= d (bvsle ((_ zero_extend 24) (_ bv255 8)) c))))
(assert (not (= (bvsle ((_ zero_extend 24) x) c) d)))
(check-sat)
(reset)

; T is int32, From is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ zero_extend 24) (_ bv0 8)) c)) (= d (bvsgt ((_ zero_extend 24) (_ bv255 8)) c))))
(assert (not (= (bvsgt ((_ zero_extend 24) x) c) d)))
(check-sat)
(reset)

; T is int32, From is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ zero_extend 24) (_ bv0 8)) c)) (= d (bvsge ((_ zero_extend 24) (_ bv255 8)) c))))
(assert (not (= (bvsge ((_ zero_extend 24) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ sign_extend 24) (_ bv128 8)) c)) (= d (bvslt ((_ sign_extend 24) (_ bv127 8)) c))))
(assert (not (= (bvslt ((_ sign_extend 24) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ sign_extend 24) (_ bv128 8)) c)) (= d (bvsle ((_ sign_extend 24) (_ bv127 8)) c))))
(assert (not (= (bvsle ((_ sign_extend 24) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ sign_extend 24) (_ bv128 8)) c)) (= d (bvsgt ((_ sign_extend 24) (_ bv127 8)) c))))
(assert (not (= (bvsgt ((_ sign_extend 24) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ sign_extend 24) (_ bv128 8)) c)) (= d (bvsge ((_ sign_extend 24) (_ bv127 8)) c))))
(assert (not (= (bvsge ((_ sign_extend 24) x) c) d)))
(check-sat)
(reset)

; T is int32, From is uint16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ zero_extend 16) (_ bv0 16)) c)) (= d (bvslt ((_ zero_extend 16) (_ bv65535 16)) c))))
(assert (not (= (bvslt ((_ zero_extend 16) x) c) d)))
(check-sat)
(reset)

; T is int32, From is uint16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ zero_extend 16) (_ bv0 16)) c)) (= d (bvsle ((_ zero_extend 16) (_ bv65535 16)) c))))
(assert (not (= (bvsle ((_ zero_extend 16) x) c) d)))
(check-sat)
(reset)

; T is int32, From is uint16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ zero_extend 16) (_ bv0 16)) c)) (= d (bvsgt ((_ zero_extend 16) (_ bv65535 16)) c))))
(assert (not (= (bvsgt ((_ zero_extend 16) x) c) d)))
(check-sat)
(reset)

; T is int32, From is uint16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ zero_extend 16) (_ bv0 16)) c)) (= d (bvsge ((_ zero_extend 16) (_ bv65535 16)) c))))
(assert (not (= (bvsge ((_ zero_extend 16) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ sign_extend 16) (_ bv32768 16)) c)) (= d (bvslt ((_ sign_extend 16) (_ bv32767 16)) c))))
(assert (not (= (bvslt ((_ sign_extend 16) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ sign_extend 16) (_ bv32768 16)) c)) (= d (bvsle ((_ sign_extend 16) (_ bv32767 16)) c))))
(assert (not (= (bvsle ((_ sign_extend 16) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ sign_extend 16) (_ bv32768 16)) c)) (= d (bvsgt ((_ sign_extend 16) (_ bv32767 16)) c))))
(assert (not (= (bvsgt ((_ sign_extend 16) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ sign_extend 16) (_ bv32768 16)) c)) (= d (bvsge ((_ sign_extend 16) (_ bv32767 16)) c))))
(assert (not (= (bvsge ((_ sign_extend 16) x) c) d)))
(check-sat)
(reset)

; T is int32, From is int32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvslt (_ bv2147483648 32) c)) (= d (bvslt (_ bv2147483647 32) c))))
(assert (not (= (bvslt x c) d)))
(check-sat)
(reset)

; T is int32, From is int32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsle (_ bv2147483648 32) c)) (= d (bvsle (_ bv2147483647 32) c))))
(assert (not (= (bvsle x c) d)))
(check-sat)
(reset)

; T is int32, From is int32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsgt (_ bv2147483648 32) c)) (= d (bvsgt (_ bv2147483647 32) c))))
(assert (not (= (bvsgt x c) d)))
(check-sat)
(reset)

; T is int32, From is int32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(declare-const d Bool)
(assert (and (= d (bvsge (_ bv2147483648 32) c)) (= d (bvsge (_ bv2147483647 32) c))))
(assert (not (= (bvsge x c) d)))
(check-sat)
(reset)

; T is uint64, From is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvult ((_ zero_extend 56) (_ bv0 8)) c)) (= d (bvult ((_ zero_extend 56) (_ bv255 8)) c))))
(assert (not (= (bvult ((_ zero_extend 56) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvule ((_ zero_extend 56) (_ bv0 8)) c)) (= d (bvule ((_ zero_extend 56) (_ bv255 8)) c))))
(assert (not (= (bvule ((_ zero_extend 56) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvugt ((_ zero_extend 56) (_ bv0 8)) c)) (= d (bvugt ((_ zero_extend 56) (_ bv255 8)) c))))
(assert (not (= (bvugt ((_ zero_extend 56) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvuge ((_ zero_extend 56) (_ bv0 8)) c)) (= d (bvuge ((_ zero_extend 56) (_ bv255 8)) c))))
(assert (not (= (bvuge ((_ zero_extend 56) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvult ((_ zero_extend 48) (_ bv0 16)) c)) (= d (bvult ((_ zero_extend 48) (_ bv65535 16)) c))))
(assert (not (= (bvult ((_ zero_extend 48) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvule ((_ zero_extend 48) (_ bv0 16)) c)) (= d (bvule ((_ zero_extend 48) (_ bv65535 16)) c))))
(assert (not (= (bvule ((_ zero_extend 48) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvugt ((_ zero_extend 48) (_ bv0 16)) c)) (= d (bvugt ((_ zero_extend 48) (_ bv65535 16)) c))))
(assert (not (= (bvugt ((_ zero_extend 48) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvuge ((_ zero_extend 48) (_ bv0 16)) c)) (= d (bvuge ((_ zero_extend 48) (_ bv65535 16)) c))))
(assert (not (= (bvuge ((_ zero_extend 48) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvult ((_ zero_extend 32) (_ bv0 32)) c)) (= d (bvult ((_ zero_extend 32) (_ bv4294967295 32)) c))))
(assert (not (= (bvult ((_ zero_extend 32) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvule ((_ zero_extend 32) (_ bv0 32)) c)) (= d (bvule ((_ zero_extend 32) (_ bv4294967295 32)) c))))
(assert (not (= (bvule ((_ zero_extend 32) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvugt ((_ zero_extend 32) (_ bv0 32)) c)) (= d (bvugt ((_ zero_extend 32) (_ bv4294967295 32)) c))))
(assert (not (= (bvugt ((_ zero_extend 32) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvuge ((_ zero_extend 32) (_ bv0 32)) c)) (= d (bvuge ((_ zero_extend 32) (_ bv4294967295 32)) c))))
(assert (not (= (bvuge ((_ zero_extend 32) x) c) d)))
(check-sat)
(reset)

; T is uint64, From is uint64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvult (_ bv0 64) c)) (= d (bvult (_ bv18446744073709551615 64) c))))
(assert (not (= (bvult x c) d)))
(check-sat)
(reset)

; T is uint64, From is uint64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvule (_ bv0 64) c)) (= d (bvule (_ bv18446744073709551615 64) c))))
(assert (not (= (bvule x c) d)))
(check-sat)
(reset)

; T is uint64, From is uint64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvugt (_ bv0 64) c)) (= d (bvugt (_ bv18446744073709551615 64) c))))
(assert (not (= (bvugt x c) d)))
(check-sat)
(reset)

; T is uint64, From is uint64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvuge (_ bv0 64) c)) (= d (bvuge (_ bv18446744073709551615 64) c))))
(assert (not (= (bvuge x c) d)))
(check-sat)
(reset)

; T is int64, From is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ zero_extend 56) (_ bv0 8)) c)) (= d (bvslt ((_ zero_extend 56) (_ bv255 8)) c))))
(assert (not (= (bvslt ((_ zero_extend 56) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ zero_extend 56) (_ bv0 8)) c)) (= d (bvsle ((_ zero_extend 56) (_ bv255 8)) c))))
(assert (not (= (bvsle ((_ zero_extend 56) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ zero_extend 56) (_ bv0 8)) c)) (= d (bvsgt ((_ zero_extend 56) (_ bv255 8)) c))))
(assert (not (= (bvsgt ((_ zero_extend 56) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ zero_extend 56) (_ bv0 8)) c)) (= d (bvsge ((_ zero_extend 56) (_ bv255 8)) c))))
(assert (not (= (bvsge ((_ zero_extend 56) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ sign_extend 56) (_ bv128 8)) c)) (= d (bvslt ((_ sign_extend 56) (_ bv127 8)) c))))
(assert (not (= (bvslt ((_ sign_extend 56) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ sign_extend 56) (_ bv128 8)) c)) (= d (bvsle ((_ sign_extend 56) (_ bv127 8)) c))))
(assert (not (= (bvsle ((_ sign_extend 56) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ sign_extend 56) (_ bv128 8)) c)) (= d (bvsgt ((_ sign_extend 56) (_ bv127 8)) c))))
(assert (not (= (bvsgt ((_ sign_extend 56) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ sign_extend 56) (_ bv128 8)) c)) (= d (bvsge ((_ sign_extend 56) (_ bv127 8)) c))))
(assert (not (= (bvsge ((_ sign_extend 56) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ zero_extend 48) (_ bv0 16)) c)) (= d (bvslt ((_ zero_extend 48) (_ bv65535 16)) c))))
(assert (not (= (bvslt ((_ zero_extend 48) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ zero_extend 48) (_ bv0 16)) c)) (= d (bvsle ((_ zero_extend 48) (_ bv65535 16)) c))))
(assert (not (= (bvsle ((_ zero_extend 48) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ zero_extend 48) (_ bv0 16)) c)) (= d (bvsgt ((_ zero_extend 48) (_ bv65535 16)) c))))
(assert (not (= (bvsgt ((_ zero_extend 48) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ zero_extend 48) (_ bv0 16)) c)) (= d (bvsge ((_ zero_extend 48) (_ bv65535 16)) c))))
(assert (not (= (bvsge ((_ zero_extend 48) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ sign_extend 48) (_ bv32768 16)) c)) (= d (bvslt ((_ sign_extend 48) (_ bv32767 16)) c))))
(assert (not (= (bvslt ((_ sign_extend 48) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ sign_extend 48) (_ bv32768 16)) c)) (= d (bvsle ((_ sign_extend 48) (_ bv32767 16)) c))))
(assert (not (= (bvsle ((_ sign_extend 48) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ sign_extend 48) (_ bv32768 16)) c)) (= d (bvsgt ((_ sign_extend 48) (_ bv32767 16)) c))))
(assert (not (= (bvsgt ((_ sign_extend 48) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ sign_extend 48) (_ bv32768 16)) c)) (= d (bvsge ((_ sign_extend 48) (_ bv32767 16)) c))))
(assert (not (= (bvsge ((_ sign_extend 48) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ zero_extend 32) (_ bv0 32)) c)) (= d (bvslt ((_ zero_extend 32) (_ bv4294967295 32)) c))))
(assert (not (= (bvslt ((_ zero_extend 32) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ zero_extend 32) (_ bv0 32)) c)) (= d (bvsle ((_ zero_extend 32) (_ bv4294967295 32)) c))))
(assert (not (= (bvsle ((_ zero_extend 32) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ zero_extend 32) (_ bv0 32)) c)) (= d (bvsgt ((_ zero_extend 32) (_ bv4294967295 32)) c))))
(assert (not (= (bvsgt ((_ zero_extend 32) x) c) d)))
(check-sat)
(reset)

; T is int64, From is uint32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ zero_extend 32) (_ bv0 32)) c)) (= d (bvsge ((_ zero_extend 32) (_ bv4294967295 32)) c))))
(assert (not (= (bvsge ((_ zero_extend 32) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvslt ((_ sign_extend 32) (_ bv2147483648 32)) c)) (= d (bvslt ((_ sign_extend 32) (_ bv2147483647 32)) c))))
(assert (not (= (bvslt ((_ sign_extend 32) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsle ((_ sign_extend 32) (_ bv2147483648 32)) c)) (= d (bvsle ((_ sign_extend 32) (_ bv2147483647 32)) c))))
(assert (not (= (bvsle ((_ sign_extend 32) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsgt ((_ sign_extend 32) (_ bv2147483648 32)) c)) (= d (bvsgt ((_ sign_extend 32) (_ bv2147483647 32)) c))))
(assert (not (= (bvsgt ((_ sign_extend 32) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsge ((_ sign_extend 32) (_ bv2147483648 32)) c)) (= d (bvsge ((_ sign_extend 32) (_ bv2147483647 32)) c))))
(assert (not (= (bvsge ((_ sign_extend 32) x) c) d)))
(check-sat)
(reset)

; T is int64, From is int64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvslt (_ bv9223372036854775808 64) c)) (= d (bvslt (_ bv9223372036854775807 64) c))))
(assert (not (= (bvslt x c) d)))
(check-sat)
(reset)

; T is int64, From is int64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsle (_ bv9223372036854775808 64) c)) (= d (bvsle (_ bv9223372036854775807 64) c))))
(assert (not (= (bvsle x c) d)))
(check-sat)
(reset)

; T is int64, From is int64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsgt (_ bv9223372036854775808 64) c)) (= d (bvsgt (_ bv9223372036854775807 64) c))))
(assert (not (= (bvsgt x c) d)))
(check-sat)
(reset)

; T is int64, From is int64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(declare-const d Bool)
(assert (and (= d (bvsge (_ bv9223372036854775808 64) c)) (= d (bvsge (_ bv9223372036854775807 64) c))))
(assert (not (= (bvsge x c) d)))
(check-sat)
(reset)
