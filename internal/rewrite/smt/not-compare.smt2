; not-compare: !(x ~ y)
;   becomes x opposite~ y
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is bool, ~ is ==
(declare-const x Bool)
(declare-const y Bool)
(assert (not (= (not (= x y)) (not (= x y)))))
(check-sat)
(reset)

; T is bool, ~ is !=
(declare-const x Bool)
(declare-const y Bool)
(assert (not (= (not (not (= x y))) (= x y))))
(check-sat)
(reset)

; T is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (= x y)) (not (= x y)))))
(check-sat)
(reset)

; T is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (not (= x y))) (= x y))))
(check-sat)
(reset)

; T is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (bvult x y)) (bvuge x y))))
(check-sat)
(reset)

; T is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (bvule x y)) (bvugt x y))))
(check-sat)
(reset)

; T is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (bvugt x y)) (bvule x y))))
(check-sat)
(reset)

; T is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (bvuge x y)) (bvult x y))))
(check-sat)
(reset)

; T is int8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (= x y)) (not (= x y)))))
(check-sat)
(reset)

; T is int8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (not (= x y))) (= x y))))
(check-sat)
(reset)

; T is int8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (bvslt x y)) (bvsge x y))))
(check-sat)
(reset)

; T is int8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (bvsle x y)) (bvsgt x y))))
(check-sat)
(reset)

; T is int8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (bvsgt x y)) (bvsle x y))))
(check-sat)
(reset)

; T is int8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (bvsge x y)) (bvslt x y))))
(check-sat)
(reset)

; T is uint16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (= x y)) (not (= x y)))))
(check-sat)
(reset)

; T is uint16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (not (= x y))) (= x y))))
(check-sat)
(reset)

; T is uint16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (bvult x y)) (bvuge x y))))
(check-sat)
(reset)

; T is uint16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (bvule x y)) (bvugt x y))))
(check-sat)
(reset)

; T is uint16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (bvugt x y)) (bvule x y))))
(check-sat)
(reset)

; T is uint16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (bvuge x y)) (bvult x y))))
(check-sat)
(reset)

; T is int16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (= x y)) (not (= x y)))))
(check-sat)
(reset)

; T is int16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (not (= x y))) (= x y))))
(check-sat)
(reset)

; T is int16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (bvslt x y)) (bvsge x y))))
(check-sat)
(reset)

; T is int16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (bvsle x y)) (bvsgt x y))))
(check-sat)
(reset)

; T is int16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (bvsgt x y)) (bvsle x y))))
(check-sat)
(reset)

; T is int16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (bvsge x y)) (bvslt x y))))
(check-sat)
(reset)

; T is uint32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (= x y)) (not (= x y)))))
(check-sat)
(reset)

; T is uint32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (not (= x y))) (= x y))))
(check-sat)
(reset)

; T is uint32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (bvult x y)) (bvuge x y))))
(check-sat)
(reset)

; T is uint32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (bvule x y)) (bvugt x y))))
(check-sat)
(reset)

; T is uint32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (bvugt x y)) (bvule x y))))
(check-sat)
(reset)

; T is uint32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (bvuge x y)) (bvult x y))))
(check-sat)
(reset)

; T is int32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (= x y)) (not (= x y)))))
(check-sat)
(reset)

; T is int32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (not (= x y))) (= x y))))
(check-sat)
(reset)

; T is int32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (bvslt x y)) (bvsge x y))))
(check-sat)
(reset)

; T is int32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (bvsle x y)) (bvsgt x y))))
(check-sat)
(reset)

; T is int32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (bvsgt x y)) (bvsle x y))))
(check-sat)
(reset)

; T is int32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (bvsge x y)) (bvslt x y))))
(check-sat)
(reset)

; T is uint64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (= x y)) (not (= x y)))))
(check-sat)
(reset)

; T is uint64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (not (= x y))) (= x y))))
(check-sat)
(reset)

; T is uint64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (bvult x y)) (bvuge x y))))
(check-sat)
(reset)

; T is uint64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (bvule x y)) (bvugt x y))))
(check-sat)
(reset)

; T is uint64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (bvugt x y)) (bvule x y))))
(check-sat)
(reset)

; T is uint64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (bvuge x y)) (bvult x y))))
(check-sat)
(reset)

; T is int64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (= x y)) (not (= x y)))))
(check-sat)
(reset)

; T is int64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (not (= x y))) (= x y))))
(check-sat)
(reset)

; T is int64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (bvslt x y)) (bvsge x y))))
(check-sat)
(reset)

; T is int64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (bvsle x y)) (bvsgt x y))))
(check-sat)
(reset)

; T is int64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (bvsgt x y)) (bvsle x y))))
(check-sat)
(reset)

; T is int64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (bvsge x y)) (bvslt x y))))
(check-sat)
(reset)
