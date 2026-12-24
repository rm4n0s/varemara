; compare-itself: x ~ x
;   becomes d
;   when d == (0 ~ 0)
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is bool, ~ is ==
(declare-const x Bool)
(declare-const d Bool)
(assert (= d (= false false)))
(assert (not (= (= x x) d)))
(check-sat)
(reset)

; T is bool, ~ is !=
(declare-const x Bool)
(declare-const d Bool)
(assert (= d (not (= false false))))
(assert (not (= (not (= x x)) d)))
(check-sat)
(reset)

; T is uint8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (= (_ bv0 8) (_ bv0 8))))
(assert (not (= (= x x) d)))
(check-sat)
(reset)

; T is uint8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (not (= (_ bv0 8) (_ bv0 8)))))
(assert (not (= (not (= x x)) d)))
(check-sat)
(reset)

; T is uint8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvult (_ bv0 8) (_ bv0 8))))
(assert (not (= (bvult x x) d)))
(check-sat)
(reset)

; T is uint8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvule (_ bv0 8) (_ bv0 8))))
(assert (not (= (bvule x x) d)))
(check-sat)
(reset)

; T is uint8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvugt (_ bv0 8) (_ bv0 8))))
(assert (not (= (bvugt x x) d)))
(check-sat)
(reset)

; T is uint8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvuge (_ bv0 8) (_ bv0 8))))
(assert (not (= (bvuge x x) d)))
(check-sat)
(reset)

; T is int8, ~ is ==
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (= (_ bv0 8) (_ bv0 8))))
(assert (not (= (= x x) d)))
(check-sat)
(reset)

; T is int8, ~ is !=
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (not (= (_ bv0 8) (_ bv0 8)))))
(assert (not (= (not (= x x)) d)))
(check-sat)
(reset)

; T is int8, ~ is <
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvslt (_ bv0 8) (_ bv0 8))))
(assert (not (= (bvslt x x) d)))
(check-sat)
(reset)

; T is int8, ~ is <=
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvsle (_ bv0 8) (_ bv0 8))))
(assert (not (= (bvsle x x) d)))
(check-sat)
(reset)

; T is int8, ~ is >
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvsgt (_ bv0 8) (_ bv0 8))))
(assert (not (= (bvsgt x x) d)))
(check-sat)
(reset)

; T is int8, ~ is >=
(declare-const x (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvsge (_ bv0 8) (_ bv0 8))))
(assert (not (= (bvsge x x) d)))
(check-sat)
(reset)

; T is uint16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (= (_ bv0 16) (_ bv0 16))))
(assert (not (= (= x x) d)))
(check-sat)
(reset)

; T is uint16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (not (= (_ bv0 16) (_ bv0 16)))))
(assert (not (= (not (= x x)) d)))
(check-sat)
(reset)

; T is uint16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvult (_ bv0 16) (_ bv0 16))))
(assert (not (= (bvult x x) d)))
(check-sat)
(reset)

; T is uint16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvule (_ bv0 16) (_ bv0 16))))
(assert (not (= (bvule x x) d)))
(check-sat)
(reset)

; T is uint16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvugt (_ bv0 16) (_ bv0 16))))
(assert (not (= (bvugt x x) d)))
(check-sat)
(reset)

; T is uint16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvuge (_ bv0 16) (_ bv0 16))))
(assert (not (= (bvuge x x) d)))
(check-sat)
(reset)

; T is int16, ~ is ==
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (= (_ bv0 16) (_ bv0 16))))
(assert (not (= (= x x) d)))
(check-sat)
(reset)

; T is int16, ~ is !=
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (not (= (_ bv0 16) (_ bv0 16)))))
(assert (not (= (not (= x x)) d)))
(check-sat)
(reset)

; T is int16, ~ is <
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvslt (_ bv0 16) (_ bv0 16))))
(assert (not (= (bvslt x x) d)))
(check-sat)
(reset)

; T is int16, ~ is <=
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvsle (_ bv0 16) (_ bv0 16))))
(assert (not (= (bvsle x x) d)))
(check-sat)
(reset)

; T is int16, ~ is >
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvsgt (_ bv0 16) (_ bv0 16))))
(assert (not (= (bvsgt x x) d)))
(check-sat)
(reset)

; T is int16, ~ is >=
(declare-const x (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvsge (_ bv0 16) (_ bv0 16))))
(assert (not (= (bvsge x x) d)))
(check-sat)
(reset)

; T is uint32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (= (_ bv0 32) (_ bv0 32))))
(assert (not (= (= x x) d)))
(check-sat)
(reset)

; T is uint32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (not (= (_ bv0 32) (_ bv0 32)))))
(assert (not (= (not (= x x)) d)))
(check-sat)
(reset)

; T is uint32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvult (_ bv0 32) (_ bv0 32))))
(assert (not (= (bvult x x) d)))
(check-sat)
(reset)

; T is uint32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvule (_ bv0 32) (_ bv0 32))))
(assert (not (= (bvule x x) d)))
(check-sat)
(reset)

; T is uint32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvugt (_ bv0 32) (_ bv0 32))))
(assert (not (= (bvugt x x) d)))
(check-sat)
(reset)

; T is uint32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvuge (_ bv0 32) (_ bv0 32))))
(assert (not (= (bvuge x x) d)))
(check-sat)
(reset)

; T is int32, ~ is ==
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (= (_ bv0 32) (_ bv0 32))))
(assert (not (= (= x x) d)))
(check-sat)
(reset)

; T is int32, ~ is !=
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (not (= (_ bv0 32) (_ bv0 32)))))
(assert (not (= (not (= x x)) d)))
(check-sat)
(reset)

; T is int32, ~ is <
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvslt (_ bv0 32) (_ bv0 32))))
(assert (not (= (bvslt x x) d)))
(check-sat)
(reset)

; T is int32, ~ is <=
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvsle (_ bv0 32) (_ bv0 32))))
(assert (not (= (bvsle x x) d)))
(check-sat)
(reset)

; T is int32, ~ is >
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvsgt (_ bv0 32) (_ bv0 32))))
(assert (not (= (bvsgt x x) d)))
(check-sat)
(reset)

; T is int32, ~ is >=
(declare-const x (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvsge (_ bv0 32) (_ bv0 32))))
(assert (not (= (bvsge x x) d)))
(check-sat)
(reset)

; T is uint64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (= (_ bv0 64) (_ bv0 64))))
(assert (not (= (= x x) d)))
(check-sat)
(reset)

; T is uint64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (not (= (_ bv0 64) (_ bv0 64)))))
(assert (not (= (not (= x x)) d)))
(check-sat)
(reset)

; T is uint64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvult (_ bv0 64) (_ bv0 64))))
(assert (not (= (bvult x x) d)))
(check-sat)
(reset)

; T is uint64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvule (_ bv0 64) (_ bv0 64))))
(assert (not (= (bvule x x) d)))
(check-sat)
(reset)

; T is uint64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvugt (_ bv0 64) (_ bv0 64))))
(assert (not (= (bvugt x x) d)))
(check-sat)
(reset)

; T is uint64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvuge (_ bv0 64) (_ bv0 64))))
(assert (not (= (bvuge x x) d)))
(check-sat)
(reset)

; T is int64, ~ is ==
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (= (_ bv0 64) (_ bv0 64))))
(assert (not (= (= x x) d)))
(check-sat)
(reset)

; T is int64, ~ is !=
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (not (= (_ bv0 64) (_ bv0 64)))))
(assert (not (= (not (= x x)) d)))
(check-sat)
(reset)

; T is int64, ~ is <
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvslt (_ bv0 64) (_ bv0 64))))
(assert (not (= (bvslt x x) d)))
(check-sat)
(reset)

; T is int64, ~ is <=
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvsle (_ bv0 64) (_ bv0 64))))
(assert (not (= (bvsle x x) d)))
(check-sat)
(reset)

; T is int64, ~ is >
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvsgt (_ bv0 64) (_ bv0 64))))
(assert (not (= (bvsgt x x) d)))
(check-sat)
(reset)

; T is int64, ~ is >=
(declare-const x (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvsge (_ bv0 64) (_ bv0 64))))
(assert (not (= (bvsge x x) d)))
(check-sat)
(reset)
