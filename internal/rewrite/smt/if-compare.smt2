; if-compare: if (x ~ y) != false { p } else { q }
;   becomes if x ~ y { p } else { q }
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is bool, ~ is ==
(declare-const x Bool)
(declare-const y Bool)
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (= x y) false)) p q) (ite (= x y) p q))))
(check-sat)
(reset)

; T is bool, ~ is !=
(declare-const x Bool)
(declare-const y Bool)
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (= x y)) false)) p q) (ite (not (= x y)) p q))))
(check-sat)
(reset)

; T is float32, ~ is ==
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (fp.eq x y) false)) p q) (ite (fp.eq x y) p q))))
(check-sat)
(reset)

; T is float32, ~ is !=
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (fp.eq x y)) false)) p q) (ite (not (fp.eq x y)) p q))))
(check-sat)
(reset)

; T is float32, ~ is <
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (fp.lt x y) false)) p q) (ite (fp.lt x y) p q))))
(check-sat)
(reset)

; T is float32, ~ is <=
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (fp.leq x y) false)) p q) (ite (fp.leq x y) p q))))
(check-sat)
(reset)

; T is float32, ~ is >
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (fp.gt x y) false)) p q) (ite (fp.gt x y) p q))))
(check-sat)
(reset)

; T is float32, ~ is >=
(declare-const x (_ FloatingPoint 8 24))
(declare-const y (_ FloatingPoint 8 24))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (fp.geq x y) false)) p q) (ite (fp.geq x y) p q))))
(check-sat)
(reset)

; T is float64, ~ is ==
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (fp.eq x y) false)) p q) (ite (fp.eq x y) p q))))
(check-sat)
(reset)

; T is float64, ~ is !=
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (fp.eq x y)) false)) p q) (ite (not (fp.eq x y)) p q))))
(check-sat)
(reset)

; T is float64, ~ is <
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (fp.lt x y) false)) p q) (ite (fp.lt x y) p q))))
(check-sat)
(reset)

; T is float64, ~ is <=
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (fp.leq x y) false)) p q) (ite (fp.leq x y) p q))))
(check-sat)
(reset)

; T is float64, ~ is >
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (fp.gt x y) false)) p q) (ite (fp.gt x y) p q))))
(check-sat)
(reset)

; T is float64, ~ is >=
(declare-const x (_ FloatingPoint 11 53))
(declare-const y (_ FloatingPoint 11 53))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (fp.geq x y) false)) p q) (ite (fp.geq x y) p q))))
(check-sat)
(reset)

; T is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (= x y) false)) p q) (ite (= x y) p q))))
(check-sat)
(reset)

; T is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (= x y)) false)) p q) (ite (not (= x y)) p q))))
(check-sat)
(reset)

; T is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvult x y) false)) p q) (ite (bvult x y) p q))))
(check-sat)
(reset)

; T is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvule x y) false)) p q) (ite (bvule x y) p q))))
(check-sat)
(reset)

; T is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvugt x y) false)) p q) (ite (bvugt x y) p q))))
(check-sat)
(reset)

; T is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvuge x y) false)) p q) (ite (bvuge x y) p q))))
(check-sat)
(reset)

; T is int8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (= x y) false)) p q) (ite (= x y) p q))))
(check-sat)
(reset)

; T is int8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (= x y)) false)) p q) (ite (not (= x y)) p q))))
(check-sat)
(reset)

; T is int8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvslt x y) false)) p q) (ite (bvslt x y) p q))))
(check-sat)
(reset)

; T is int8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsle x y) false)) p q) (ite (bvsle x y) p q))))
(check-sat)
(reset)

; T is int8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsgt x y) false)) p q) (ite (bvsgt x y) p q))))
(check-sat)
(reset)

; T is int8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const y (_ BitVec 8))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsge x y) false)) p q) (ite (bvsge x y) p q))))
(check-sat)
(reset)

; T is uint16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (= x y) false)) p q) (ite (= x y) p q))))
(check-sat)
(reset)

; T is uint16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (= x y)) false)) p q) (ite (not (= x y)) p q))))
(check-sat)
(reset)

; T is uint16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvult x y) false)) p q) (ite (bvult x y) p q))))
(check-sat)
(reset)

; T is uint16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvule x y) false)) p q) (ite (bvule x y) p q))))
(check-sat)
(reset)

; T is uint16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvugt x y) false)) p q) (ite (bvugt x y) p q))))
(check-sat)
(reset)

; T is uint16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvuge x y) false)) p q) (ite (bvuge x y) p q))))
(check-sat)
(reset)

; T is int16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (= x y) false)) p q) (ite (= x y) p q))))
(check-sat)
(reset)

; T is int16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (= x y)) false)) p q) (ite (not (= x y)) p q))))
(check-sat)
(reset)

; T is int16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvslt x y) false)) p q) (ite (bvslt x y) p q))))
(check-sat)
(reset)

; T is int16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsle x y) false)) p q) (ite (bvsle x y) p q))))
(check-sat)
(reset)

; T is int16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsgt x y) false)) p q) (ite (bvsgt x y) p q))))
(check-sat)
(reset)

; T is int16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const y (_ BitVec 16))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsge x y) false)) p q) (ite (bvsge x y) p q))))
(check-sat)
(reset)

; T is uint32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (= x y) false)) p q) (ite (= x y) p q))))
(check-sat)
(reset)

; T is uint32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (= x y)) false)) p q) (ite (not (= x y)) p q))))
(check-sat)
(reset)

; T is uint32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvult x y) false)) p q) (ite (bvult x y) p q))))
(check-sat)
(reset)

; T is uint32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvule x y) false)) p q) (ite (bvule x y) p q))))
(check-sat)
(reset)

; T is uint32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvugt x y) false)) p q) (ite (bvugt x y) p q))))
(check-sat)
(reset)

; T is uint32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvuge x y) false)) p q) (ite (bvuge x y) p q))))
(check-sat)
(reset)

; T is int32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (= x y) false)) p q) (ite (= x y) p q))))
(check-sat)
(reset)

; T is int32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (= x y)) false)) p q) (ite (not (= x y)) p q))))
(check-sat)
(reset)

; T is int32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvslt x y) false)) p q) (ite (bvslt x y) p q))))
(check-sat)
(reset)

; T is int32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsle x y) false)) p q) (ite (bvsle x y) p q))))
(check-sat)
(reset)

; T is int32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsgt x y) false)) p q) (ite (bvsgt x y) p q))))
(check-sat)
(reset)

; T is int32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const y (_ BitVec 32))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsge x y) false)) p q) (ite (bvsge x y) p q))))
(check-sat)
(reset)

; T is uint64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (= x y) false)) p q) (ite (= x y) p q))))
(check-sat)
(reset)

; T is uint64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (= x y)) false)) p q) (ite (not (= x y)) p q))))
(check-sat)
(reset)

; T is uint64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvult x y) false)) p q) (ite (bvult x y) p q))))
(check-sat)
(reset)

; T is uint64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvule x y) false)) p q) (ite (bvule x y) p q))))
(check-sat)
(reset)

; T is uint64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvugt x y) false)) p q) (ite (bvugt x y) p q))))
(check-sat)
(reset)

; T is uint64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvuge x y) false)) p q) (ite (bvuge x y) p q))))
(check-sat)
(reset)

; T is int64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (= x y) false)) p q) (ite (= x y) p q))))
(check-sat)
(reset)

; T is int64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (not (= x y)) false)) p q) (ite (not (= x y)) p q))))
(check-sat)
(reset)

; T is int64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvslt x y) false)) p q) (ite (bvslt x y) p q))))
(check-sat)
(reset)

; T is int64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsle x y) false)) p q) (ite (bvsle x y) p q))))
(check-sat)
(reset)

; T is int64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsgt x y) false)) p q) (ite (bvsgt x y) p q))))
(check-sat)
(reset)

; T is int64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const y (_ BitVec 64))
(declare-const p Bool)
(declare-const q Bool)
(assert (not (= (ite (not (= (bvsge x y) false)) p q) (ite (bvsge x y) p q))))
(check-sat)
(reset)
