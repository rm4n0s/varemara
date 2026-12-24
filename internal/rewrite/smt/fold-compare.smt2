; fold-compare: c ~ s
;   becomes d
;   when d == (c ~ s)
; Written by internal/rewrite. Each question is whether the two sides differ for
; some value, or the right one has none; each answer must be "unsat".

; T is uint8, ~ is ==
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (= c s)))
(assert (not (= (= c s) d)))
(check-sat)
(reset)

; T is uint8, ~ is !=
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (not (= c s))))
(assert (not (= (not (= c s)) d)))
(check-sat)
(reset)

; T is uint8, ~ is <
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvult c s)))
(assert (not (= (bvult c s) d)))
(check-sat)
(reset)

; T is uint8, ~ is <=
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvule c s)))
(assert (not (= (bvule c s) d)))
(check-sat)
(reset)

; T is uint8, ~ is >
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvugt c s)))
(assert (not (= (bvugt c s) d)))
(check-sat)
(reset)

; T is uint8, ~ is >=
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvuge c s)))
(assert (not (= (bvuge c s) d)))
(check-sat)
(reset)

; T is int8, ~ is ==
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (= c s)))
(assert (not (= (= c s) d)))
(check-sat)
(reset)

; T is int8, ~ is !=
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (not (= c s))))
(assert (not (= (not (= c s)) d)))
(check-sat)
(reset)

; T is int8, ~ is <
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvslt c s)))
(assert (not (= (bvslt c s) d)))
(check-sat)
(reset)

; T is int8, ~ is <=
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvsle c s)))
(assert (not (= (bvsle c s) d)))
(check-sat)
(reset)

; T is int8, ~ is >
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvsgt c s)))
(assert (not (= (bvsgt c s) d)))
(check-sat)
(reset)

; T is int8, ~ is >=
(declare-const c (_ BitVec 8))
(declare-const s (_ BitVec 8))
(declare-const d Bool)
(assert (= d (bvsge c s)))
(assert (not (= (bvsge c s) d)))
(check-sat)
(reset)

; T is uint16, ~ is ==
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (= c s)))
(assert (not (= (= c s) d)))
(check-sat)
(reset)

; T is uint16, ~ is !=
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (not (= c s))))
(assert (not (= (not (= c s)) d)))
(check-sat)
(reset)

; T is uint16, ~ is <
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvult c s)))
(assert (not (= (bvult c s) d)))
(check-sat)
(reset)

; T is uint16, ~ is <=
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvule c s)))
(assert (not (= (bvule c s) d)))
(check-sat)
(reset)

; T is uint16, ~ is >
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvugt c s)))
(assert (not (= (bvugt c s) d)))
(check-sat)
(reset)

; T is uint16, ~ is >=
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvuge c s)))
(assert (not (= (bvuge c s) d)))
(check-sat)
(reset)

; T is int16, ~ is ==
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (= c s)))
(assert (not (= (= c s) d)))
(check-sat)
(reset)

; T is int16, ~ is !=
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (not (= c s))))
(assert (not (= (not (= c s)) d)))
(check-sat)
(reset)

; T is int16, ~ is <
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvslt c s)))
(assert (not (= (bvslt c s) d)))
(check-sat)
(reset)

; T is int16, ~ is <=
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvsle c s)))
(assert (not (= (bvsle c s) d)))
(check-sat)
(reset)

; T is int16, ~ is >
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvsgt c s)))
(assert (not (= (bvsgt c s) d)))
(check-sat)
(reset)

; T is int16, ~ is >=
(declare-const c (_ BitVec 16))
(declare-const s (_ BitVec 16))
(declare-const d Bool)
(assert (= d (bvsge c s)))
(assert (not (= (bvsge c s) d)))
(check-sat)
(reset)

; T is uint32, ~ is ==
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (= c s)))
(assert (not (= (= c s) d)))
(check-sat)
(reset)

; T is uint32, ~ is !=
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (not (= c s))))
(assert (not (= (not (= c s)) d)))
(check-sat)
(reset)

; T is uint32, ~ is <
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvult c s)))
(assert (not (= (bvult c s) d)))
(check-sat)
(reset)

; T is uint32, ~ is <=
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvule c s)))
(assert (not (= (bvule c s) d)))
(check-sat)
(reset)

; T is uint32, ~ is >
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvugt c s)))
(assert (not (= (bvugt c s) d)))
(check-sat)
(reset)

; T is uint32, ~ is >=
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvuge c s)))
(assert (not (= (bvuge c s) d)))
(check-sat)
(reset)

; T is int32, ~ is ==
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (= c s)))
(assert (not (= (= c s) d)))
(check-sat)
(reset)

; T is int32, ~ is !=
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (not (= c s))))
(assert (not (= (not (= c s)) d)))
(check-sat)
(reset)

; T is int32, ~ is <
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvslt c s)))
(assert (not (= (bvslt c s) d)))
(check-sat)
(reset)

; T is int32, ~ is <=
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvsle c s)))
(assert (not (= (bvsle c s) d)))
(check-sat)
(reset)

; T is int32, ~ is >
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvsgt c s)))
(assert (not (= (bvsgt c s) d)))
(check-sat)
(reset)

; T is int32, ~ is >=
(declare-const c (_ BitVec 32))
(declare-const s (_ BitVec 32))
(declare-const d Bool)
(assert (= d (bvsge c s)))
(assert (not (= (bvsge c s) d)))
(check-sat)
(reset)

; T is uint64, ~ is ==
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (= c s)))
(assert (not (= (= c s) d)))
(check-sat)
(reset)

; T is uint64, ~ is !=
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (not (= c s))))
(assert (not (= (not (= c s)) d)))
(check-sat)
(reset)

; T is uint64, ~ is <
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvult c s)))
(assert (not (= (bvult c s) d)))
(check-sat)
(reset)

; T is uint64, ~ is <=
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvule c s)))
(assert (not (= (bvule c s) d)))
(check-sat)
(reset)

; T is uint64, ~ is >
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvugt c s)))
(assert (not (= (bvugt c s) d)))
(check-sat)
(reset)

; T is uint64, ~ is >=
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvuge c s)))
(assert (not (= (bvuge c s) d)))
(check-sat)
(reset)

; T is int64, ~ is ==
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (= c s)))
(assert (not (= (= c s) d)))
(check-sat)
(reset)

; T is int64, ~ is !=
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (not (= c s))))
(assert (not (= (not (= c s)) d)))
(check-sat)
(reset)

; T is int64, ~ is <
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvslt c s)))
(assert (not (= (bvslt c s) d)))
(check-sat)
(reset)

; T is int64, ~ is <=
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvsle c s)))
(assert (not (= (bvsle c s) d)))
(check-sat)
(reset)

; T is int64, ~ is >
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvsgt c s)))
(assert (not (= (bvsgt c s) d)))
(check-sat)
(reset)

; T is int64, ~ is >=
(declare-const c (_ BitVec 64))
(declare-const s (_ BitVec 64))
(declare-const d Bool)
(assert (= d (bvsge c s)))
(assert (not (= (bvsge c s) d)))
(check-sat)
(reset)
