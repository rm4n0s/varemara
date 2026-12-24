; compare-mirrored: x ~ y
;   becomes y mirrored~ x
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is bool, ~ is ==
(declare-const x Bool)
(declare-const y Bool)
(assert (not (= (= x y) (= y x))))
(check-sat)
(reset)

; T is bool, ~ is !=
(declare-const x Bool)
(declare-const y Bool)
(assert (not (= (not (= x y)) (not (= y x)))))
(check-sat)
(reset)

; T is float32, ~ is ==
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(assert (not (= (fp.eq x y) (fp.eq y x))))
(check-sat)
(reset)

; T is float32, ~ is !=
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(assert (not (= (not (fp.eq x y)) (not (fp.eq y x)))))
(check-sat)
(reset)

; T is float32, ~ is <
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(assert (not (= (fp.lt x y) (fp.gt y x))))
(check-sat)
(reset)

; T is float32, ~ is <=
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(assert (not (= (fp.leq x y) (fp.geq y x))))
(check-sat)
(reset)

; T is float32, ~ is >
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(assert (not (= (fp.gt x y) (fp.lt y x))))
(check-sat)
(reset)

; T is float32, ~ is >=
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(assert (not (= (fp.geq x y) (fp.leq y x))))
(check-sat)
(reset)

; T is float64, ~ is ==
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(assert (not (= (fp.eq x y) (fp.eq y x))))
(check-sat)
(reset)

; T is float64, ~ is !=
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(assert (not (= (not (fp.eq x y)) (not (fp.eq y x)))))
(check-sat)
(reset)

; T is float64, ~ is <
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(assert (not (= (fp.lt x y) (fp.gt y x))))
(check-sat)
(reset)

; T is float64, ~ is <=
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(assert (not (= (fp.leq x y) (fp.geq y x))))
(check-sat)
(reset)

; T is float64, ~ is >
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(assert (not (= (fp.gt x y) (fp.lt y x))))
(check-sat)
(reset)

; T is float64, ~ is >=
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(assert (not (= (fp.geq x y) (fp.leq y x))))
(check-sat)
(reset)

; T is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (= x y) (= y x))))
(check-sat)
(reset)

; T is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (= x y)) (not (= y x)))))
(check-sat)
(reset)

; T is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (bvult x y) (bvugt y x))))
(check-sat)
(reset)

; T is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (bvule x y) (bvuge y x))))
(check-sat)
(reset)

; T is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (bvugt x y) (bvult y x))))
(check-sat)
(reset)

; T is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (bvuge x y) (bvule y x))))
(check-sat)
(reset)

; T is int8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (= x y) (= y x))))
(check-sat)
(reset)

; T is int8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (not (= x y)) (not (= y x)))))
(check-sat)
(reset)

; T is int8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (bvslt x y) (bvsgt y x))))
(check-sat)
(reset)

; T is int8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (bvsle x y) (bvsge y x))))
(check-sat)
(reset)

; T is int8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (bvsgt x y) (bvslt y x))))
(check-sat)
(reset)

; T is int8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(assert (not (= (bvsge x y) (bvsle y x))))
(check-sat)
(reset)

; T is uint16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (= x y) (= y x))))
(check-sat)
(reset)

; T is uint16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (= x y)) (not (= y x)))))
(check-sat)
(reset)

; T is uint16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (bvult x y) (bvugt y x))))
(check-sat)
(reset)

; T is uint16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (bvule x y) (bvuge y x))))
(check-sat)
(reset)

; T is uint16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (bvugt x y) (bvult y x))))
(check-sat)
(reset)

; T is uint16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (bvuge x y) (bvule y x))))
(check-sat)
(reset)

; T is int16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (= x y) (= y x))))
(check-sat)
(reset)

; T is int16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (not (= x y)) (not (= y x)))))
(check-sat)
(reset)

; T is int16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (bvslt x y) (bvsgt y x))))
(check-sat)
(reset)

; T is int16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (bvsle x y) (bvsge y x))))
(check-sat)
(reset)

; T is int16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (bvsgt x y) (bvslt y x))))
(check-sat)
(reset)

; T is int16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(assert (not (= (bvsge x y) (bvsle y x))))
(check-sat)
(reset)

; T is uint32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (= x y) (= y x))))
(check-sat)
(reset)

; T is uint32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (= x y)) (not (= y x)))))
(check-sat)
(reset)

; T is uint32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (bvult x y) (bvugt y x))))
(check-sat)
(reset)

; T is uint32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (bvule x y) (bvuge y x))))
(check-sat)
(reset)

; T is uint32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (bvugt x y) (bvult y x))))
(check-sat)
(reset)

; T is uint32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (bvuge x y) (bvule y x))))
(check-sat)
(reset)

; T is int32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (= x y) (= y x))))
(check-sat)
(reset)

; T is int32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (not (= x y)) (not (= y x)))))
(check-sat)
(reset)

; T is int32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (bvslt x y) (bvsgt y x))))
(check-sat)
(reset)

; T is int32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (bvsle x y) (bvsge y x))))
(check-sat)
(reset)

; T is int32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (bvsgt x y) (bvslt y x))))
(check-sat)
(reset)

; T is int32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(assert (not (= (bvsge x y) (bvsle y x))))
(check-sat)
(reset)

; T is uint64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (= x y) (= y x))))
(check-sat)
(reset)

; T is uint64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (= x y)) (not (= y x)))))
(check-sat)
(reset)

; T is uint64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (bvult x y) (bvugt y x))))
(check-sat)
(reset)

; T is uint64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (bvule x y) (bvuge y x))))
(check-sat)
(reset)

; T is uint64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (bvugt x y) (bvult y x))))
(check-sat)
(reset)

; T is uint64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (bvuge x y) (bvule y x))))
(check-sat)
(reset)

; T is int64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (= x y) (= y x))))
(check-sat)
(reset)

; T is int64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (not (= x y)) (not (= y x)))))
(check-sat)
(reset)

; T is int64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (bvslt x y) (bvsgt y x))))
(check-sat)
(reset)

; T is int64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (bvsle x y) (bvsge y x))))
(check-sat)
(reset)

; T is int64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (bvsgt x y) (bvslt y x))))
(check-sat)
(reset)

; T is int64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(assert (not (= (bvsge x y) (bvsle y x))))
(check-sat)
(reset)
