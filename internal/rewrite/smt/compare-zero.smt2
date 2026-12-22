; compare-zero: x ~ c
;   becomes (x & x) ~ 0
;   when c == 0
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is bool, ~ is ==
(declare-const x Bool)
(declare-const c Bool)
(assert (= c false))
(assert (not (= (= x c) (= (and x x) false))))
(check-sat)
(reset)

; T is bool, ~ is !=
(declare-const x Bool)
(declare-const c Bool)
(assert (= c false))
(assert (not (= (not (= x c)) (not (= (and x x) false)))))
(check-sat)
(reset)

; T is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (= x c) (= (bvand x x) (_ bv0 8)))))
(check-sat)
(reset)

; T is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (not (= x c)) (not (= (bvand x x) (_ bv0 8))))))
(check-sat)
(reset)

; T is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (bvult x c) (bvult (bvand x x) (_ bv0 8)))))
(check-sat)
(reset)

; T is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (bvule x c) (bvule (bvand x x) (_ bv0 8)))))
(check-sat)
(reset)

; T is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (bvugt x c) (bvugt (bvand x x) (_ bv0 8)))))
(check-sat)
(reset)

; T is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (bvuge x c) (bvuge (bvand x x) (_ bv0 8)))))
(check-sat)
(reset)

; T is int8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (= x c) (= (bvand x x) (_ bv0 8)))))
(check-sat)
(reset)

; T is int8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (not (= x c)) (not (= (bvand x x) (_ bv0 8))))))
(check-sat)
(reset)

; T is int8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (bvslt x c) (bvslt (bvand x x) (_ bv0 8)))))
(check-sat)
(reset)

; T is int8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (bvsle x c) (bvsle (bvand x x) (_ bv0 8)))))
(check-sat)
(reset)

; T is int8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (bvsgt x c) (bvsgt (bvand x x) (_ bv0 8)))))
(check-sat)
(reset)

; T is int8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const c (_ BitVec 8))
(assert (= c (_ bv0 8)))
(assert (not (= (bvsge x c) (bvsge (bvand x x) (_ bv0 8)))))
(check-sat)
(reset)

; T is uint16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (= x c) (= (bvand x x) (_ bv0 16)))))
(check-sat)
(reset)

; T is uint16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (not (= x c)) (not (= (bvand x x) (_ bv0 16))))))
(check-sat)
(reset)

; T is uint16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (bvult x c) (bvult (bvand x x) (_ bv0 16)))))
(check-sat)
(reset)

; T is uint16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (bvule x c) (bvule (bvand x x) (_ bv0 16)))))
(check-sat)
(reset)

; T is uint16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (bvugt x c) (bvugt (bvand x x) (_ bv0 16)))))
(check-sat)
(reset)

; T is uint16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (bvuge x c) (bvuge (bvand x x) (_ bv0 16)))))
(check-sat)
(reset)

; T is int16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (= x c) (= (bvand x x) (_ bv0 16)))))
(check-sat)
(reset)

; T is int16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (not (= x c)) (not (= (bvand x x) (_ bv0 16))))))
(check-sat)
(reset)

; T is int16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (bvslt x c) (bvslt (bvand x x) (_ bv0 16)))))
(check-sat)
(reset)

; T is int16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (bvsle x c) (bvsle (bvand x x) (_ bv0 16)))))
(check-sat)
(reset)

; T is int16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (bvsgt x c) (bvsgt (bvand x x) (_ bv0 16)))))
(check-sat)
(reset)

; T is int16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const c (_ BitVec 16))
(assert (= c (_ bv0 16)))
(assert (not (= (bvsge x c) (bvsge (bvand x x) (_ bv0 16)))))
(check-sat)
(reset)

; T is uint32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (= x c) (= (bvand x x) (_ bv0 32)))))
(check-sat)
(reset)

; T is uint32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (not (= x c)) (not (= (bvand x x) (_ bv0 32))))))
(check-sat)
(reset)

; T is uint32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (bvult x c) (bvult (bvand x x) (_ bv0 32)))))
(check-sat)
(reset)

; T is uint32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (bvule x c) (bvule (bvand x x) (_ bv0 32)))))
(check-sat)
(reset)

; T is uint32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (bvugt x c) (bvugt (bvand x x) (_ bv0 32)))))
(check-sat)
(reset)

; T is uint32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (bvuge x c) (bvuge (bvand x x) (_ bv0 32)))))
(check-sat)
(reset)

; T is int32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (= x c) (= (bvand x x) (_ bv0 32)))))
(check-sat)
(reset)

; T is int32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (not (= x c)) (not (= (bvand x x) (_ bv0 32))))))
(check-sat)
(reset)

; T is int32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (bvslt x c) (bvslt (bvand x x) (_ bv0 32)))))
(check-sat)
(reset)

; T is int32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (bvsle x c) (bvsle (bvand x x) (_ bv0 32)))))
(check-sat)
(reset)

; T is int32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (bvsgt x c) (bvsgt (bvand x x) (_ bv0 32)))))
(check-sat)
(reset)

; T is int32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const c (_ BitVec 32))
(assert (= c (_ bv0 32)))
(assert (not (= (bvsge x c) (bvsge (bvand x x) (_ bv0 32)))))
(check-sat)
(reset)

; T is uint64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (= x c) (= (bvand x x) (_ bv0 64)))))
(check-sat)
(reset)

; T is uint64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (not (= x c)) (not (= (bvand x x) (_ bv0 64))))))
(check-sat)
(reset)

; T is uint64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (bvult x c) (bvult (bvand x x) (_ bv0 64)))))
(check-sat)
(reset)

; T is uint64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (bvule x c) (bvule (bvand x x) (_ bv0 64)))))
(check-sat)
(reset)

; T is uint64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (bvugt x c) (bvugt (bvand x x) (_ bv0 64)))))
(check-sat)
(reset)

; T is uint64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (bvuge x c) (bvuge (bvand x x) (_ bv0 64)))))
(check-sat)
(reset)

; T is int64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (= x c) (= (bvand x x) (_ bv0 64)))))
(check-sat)
(reset)

; T is int64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (not (= x c)) (not (= (bvand x x) (_ bv0 64))))))
(check-sat)
(reset)

; T is int64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (bvslt x c) (bvslt (bvand x x) (_ bv0 64)))))
(check-sat)
(reset)

; T is int64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (bvsle x c) (bvsle (bvand x x) (_ bv0 64)))))
(check-sat)
(reset)

; T is int64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (bvsgt x c) (bvsgt (bvand x x) (_ bv0 64)))))
(check-sat)
(reset)

; T is int64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const c (_ BitVec 64))
(assert (= c (_ bv0 64)))
(assert (not (= (bvsge x c) (bvsge (bvand x x) (_ bv0 64)))))
(check-sat)
(reset)
