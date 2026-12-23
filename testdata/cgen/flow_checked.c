/* Functions. */
static void main_note(vr_ctx *ctx, int64_t n);
static int64_t main_deep(vr_ctx *ctx, int64_t n, int64_t stop);
static int64_t main_deferred(vr_ctx *ctx, int64_t n);
static int64_t main_named(vr_ctx *ctx, int64_t n);
static void main_early(vr_ctx *ctx, int64_t n);
static int64_t main_halves(vr_ctx *ctx, double x);
static int64_t main_small(vr_ctx *ctx, double x);
static int64_t main_first(vr_ctx *ctx, vr_slice_int64 xs, int64_t want);
static int64_t main_never(vr_ctx *ctx, int64_t n);
static int64_t main_three(vr_ctx *ctx);
static void main_named_func1(vr_ctx *ctx, void *env);

/* Constant bytes and variables. */
static int64_t main_trace = INT64_C(0);
static const vr_array_1 main_named_func1_vars = {{UINT64_C(1), UINT64_C(8), UINT64_C(8), UINT64_C(0)}};

#line 7 "../../testdata/cgen/flow.vare"
static void main_note(vr_ctx *ctx, int64_t n) {
    bool done = false;
#line 7
    main_trace = vr_add_s64(vr_mul_s64(main_trace, INT64_C(10)), n);
#line 7
    done = true;
}

#line 10 "../../testdata/cgen/flow.vare"
static int64_t main_deep(vr_ctx *ctx, int64_t n, int64_t stop) {
    int64_t total = INT64_C(0);
    int64_t i = INT64_C(0);
    int64_t j = INT64_C(0);
    int64_t k = INT64_C(0);
    int64_t x = INT64_C(0);
    int64_t sel = INT64_C(0);
    int64_t result = INT64_C(0);
    bool left_L1 = false;
    bool left_L2 = false;
    bool left_L3 = false;
    bool left_L4 = false;
    bool done = false;
    bool left_L5 = false;
    bool left_L6 = false;
    bool left_L7 = false;
#line 11
    total = INT64_C(0);
#line 13
    i = INT64_C(0);
#line 13
    left_L1 = false;
#line 13
    while (!(left_L1 || done)) {
#line 13
        if (vr_not_bool(vr_lt_s64(i, n))) {
#line 13
            left_L1 = true;
        } else {
        }
#line 15
        if (!(left_L1)) {
#line 15
            j = INT64_C(0);
#line 15
            left_L2 = false;
#line 15
            while (!(left_L1 || left_L2 || done)) {
#line 15
                if (vr_not_bool(vr_lt_s64(j, n))) {
#line 15
                    left_L2 = true;
                } else {
                }
#line 15
                if (!(left_L2)) {
#line 15
                    left_L7 = false;
                    {
#line 16
                        k = INT64_C(0);
#line 16
                        left_L3 = false;
#line 16
                        while (!(left_L1 || left_L2 || left_L3 || done || left_L7)) {
#line 16
                            if (vr_not_bool(vr_lt_s64(k, n))) {
#line 16
                                left_L3 = true;
                            } else {
                            }
#line 16
                            if (!(left_L3)) {
#line 16
                                left_L6 = false;
                                {
#line 17
                                    x = vr_add_s64(vr_add_s64(vr_mul_s64(i, INT64_C(100)), vr_mul_s64(j, INT64_C(10))), k);
#line 18
                                    sel = (-INT64_C(1));
#line 18
                                    left_L4 = false;
                                    {
#line 19
                                        if (vr_eq_s64(x, stop)) {
#line 19
                                            sel = INT64_C(0);
#line 19
                                            left_L4 = true;
                                        } else {
                                        }
#line 21
                                        if (!(left_L4)) {
#line 21
                                            if (vr_eq_s64(k, INT64_C(3))) {
#line 21
                                                sel = INT64_C(1);
#line 21
                                                left_L4 = true;
                                            } else {
                                            }
                                        }
#line 23
                                        if (!(left_L4)) {
#line 23
                                            if (vr_eq_s64(vr_rem_s64(x, INT64_C(7)), INT64_C(6))) {
#line 23
                                                sel = INT64_C(2);
#line 23
                                                left_L4 = true;
                                            } else {
                                            }
                                        }
#line 25
                                        if (!(left_L4)) {
#line 25
                                            if (vr_eq_s64(vr_rem_s64(x, INT64_C(11)), INT64_C(10))) {
#line 25
                                                sel = INT64_C(3);
#line 25
                                                left_L4 = true;
                                            } else {
                                            }
                                        }
#line 27
                                        if (!(left_L4)) {
#line 27
                                            if (vr_eq_s64(vr_rem_s64(x, INT64_C(50)), INT64_C(45))) {
#line 27
                                                sel = INT64_C(4);
#line 27
                                                left_L4 = true;
                                            } else {
                                            }
                                        }
#line 29
                                        if (!(left_L4)) {
#line 29
                                            if (vr_gt_s64(x, INT64_C(300))) {
#line 29
                                                sel = INT64_C(5);
#line 29
                                                left_L4 = true;
                                            } else {
                                            }
                                        }
                                    }
#line 18
                                    left_L5 = false;
                                    {
#line 19
                                        if (vr_eq_s64(sel, INT64_C(0))) {
#line 20
                                            result = vr_neg_s64(total);
#line 20
                                            done = true;
                                        } else {
                                        }
#line 21
                                        if (!(done)) {
#line 21
                                            if (vr_eq_s64(sel, INT64_C(1))) {
#line 22
                                                left_L5 = true;
                                            } else {
                                            }
                                        }
#line 23
                                        if (!(done || left_L5)) {
#line 23
                                            if (vr_eq_s64(sel, INT64_C(2))) {
#line 24
                                                left_L6 = true;
                                            } else {
                                            }
                                        }
#line 25
                                        if (!(done || left_L5 || left_L6)) {
#line 25
                                            if (vr_eq_s64(sel, INT64_C(3))) {
#line 26
                                                left_L7 = true;
                                            } else {
                                            }
                                        }
#line 27
                                        if (!(done || left_L5 || left_L6 || left_L7)) {
#line 27
                                            if (vr_eq_s64(sel, INT64_C(4))) {
#line 28
                                                left_L2 = true;
                                            } else {
                                            }
                                        }
#line 29
                                        if (!(left_L2 || done || left_L5 || left_L6 || left_L7)) {
#line 29
                                            if (vr_eq_s64(sel, INT64_C(5))) {
#line 30
                                                left_L1 = true;
                                            } else {
                                            }
                                        }
                                    }
#line 32
                                    if (!(left_L1 || left_L2 || done || left_L6 || left_L7)) {
#line 32
                                        total = vr_add_s64(total, k);
                                    }
                                }
                            }
#line 16
                            if (!(left_L1 || left_L2 || left_L3 || done || left_L7)) {
#line 16
                                k = vr_add_s64(k, INT64_C(1));
                            }
                        }
#line 34
                        if (!(left_L1 || left_L2 || done || left_L7)) {
#line 34
                            total = vr_add_s64(total, INT64_C(1000));
                        }
                    }
                }
#line 15
                if (!(left_L1 || left_L2 || done)) {
#line 15
                    j = vr_add_s64(j, INT64_C(1));
                }
            }
        }
#line 36
        if (!(left_L1 || done)) {
#line 36
            total = vr_add_s64(total, INT64_C(100000));
#line 13
            i = vr_add_s64(i, INT64_C(1));
        }
    }
#line 38
    if (!(done)) {
#line 38
        result = total;
#line 38
        done = true;
    }
#line 38
    return result;
}

#line 43 "../../testdata/cgen/flow.vare"
static int64_t main_deferred(vr_ctx *ctx, int64_t n) {
    int64_t result = INT64_C(0);
    bool done = false;
#line 45
    if (vr_lt_s64(n, INT64_C(0))) {
#line 44
        main_note(ctx, INT64_C(1));
#line 46
        result = INT64_C(7);
#line 46
        done = true;
    } else {
    }
#line 48
    if (!(done)) {
#line 48
        if (vr_eq_s64(n, INT64_C(0))) {
#line 44
            main_note(ctx, INT64_C(1));
#line 49
            result = INT64_C(8);
#line 49
            done = true;
        } else {
        }
    }
#line 51
    if (!(done)) {
#line 51
        main_note(ctx, INT64_C(2));
#line 44
        main_note(ctx, INT64_C(1));
#line 52
        result = INT64_C(9);
#line 52
        done = true;
    }
#line 52
    return result;
}

#line 56 "../../testdata/cgen/flow.vare"
static int64_t main_named(vr_ctx *ctx, int64_t n) {
    int64_t r = INT64_C(0);
    main_named_func1_env env = {0};
    vr_func t = {0};
    void *t_1 = NULL;
    void *t_2 = NULL;
    int64_t t_3 = INT64_C(0);
    int64_t result = INT64_C(0);
    bool done = false;
#line 56
    env.vars = (void *)(vr_array_1 *)(&main_named_func1_vars);
#line 56
    env.p0 = (int64_t *)(&r);
#line 57
    t.code = (void *)(uintptr_t)main_named_func1; /* E-17 */
#line 57
    t.env = (void *)(main_named_func1_env *)(&env);
#line 57
    t_1 = t.code;
#line 57
    t_2 = t.env;
#line 57
    if (vr_eq_ptr((uintptr_t)t_1, (uintptr_t)NULL)) {
#line 57
        vr_panic(ctx, 7, INT64_C(0), INT64_C(0), INT64_C(0)); /* NilFunc */
    } else {
    }
#line 58
    if (vr_gt_s64(n, INT64_C(0))) {
#line 59
        t_3 = n;
#line 59
        r = t_3;
#line 57
        ((vr_fn_1)(uintptr_t)t_1)(ctx, t_2); /* E-2 */
#line 59
        result = r;
#line 59
        done = true;
    } else {
    }
#line 61
    if (!(done)) {
#line 61
        r = INT64_C(40);
#line 57
        ((vr_fn_1)(uintptr_t)t_1)(ctx, t_2); /* E-2 */
#line 62
        result = r;
#line 62
        done = true;
    }
#line 62
    return result;
}

#line 66 "../../testdata/cgen/flow.vare"
static void main_early(vr_ctx *ctx, int64_t n) {
    bool done = false;
#line 68
    if (vr_gt_s64(n, INT64_C(0))) {
#line 69
        main_note(ctx, INT64_C(4));
#line 67
        main_note(ctx, INT64_C(3));
#line 70
        done = true;
    } else {
    }
#line 72
    if (!(done)) {
#line 72
        main_note(ctx, INT64_C(5));
#line 67
        main_note(ctx, INT64_C(3));
#line 73
        done = true;
    }
}

#line 76 "../../testdata/cgen/flow.vare"
static int64_t main_halves(vr_ctx *ctx, double x) {
    int64_t n = INT64_C(0);
    int64_t result = INT64_C(0);
    bool left_L1 = false;
    bool done = false;
#line 77
    n = INT64_C(0);
#line 78
    left_L1 = false;
#line 78
    while (!(left_L1)) {
#line 78
        if (vr_not_bool(vr_gt_f64(x, 0x1p+00))) {
#line 78
            left_L1 = true;
        } else {
        }
#line 79
        if (!(left_L1)) {
#line 79
            x = vr_div_f64(x, 0x1p+01);
#line 80
            n = vr_add_s64(n, INT64_C(1));
        }
    }
#line 82
    result = n;
#line 82
    done = true;
#line 82
    return result;
}

#line 87 "../../testdata/cgen/flow.vare"
static int64_t main_small(vr_ctx *ctx, double x) {
    int64_t n = INT64_C(0);
    int64_t result = INT64_C(0);
    bool left_L1 = false;
    bool done = false;
#line 88
    n = INT64_C(0);
#line 89
    left_L1 = false;
#line 89
    while (!(left_L1 || done)) {
#line 90
        if (vr_lt_f64(x, 0x1p+00)) {
#line 91
            left_L1 = true;
        } else {
        }
#line 93
        if (!(left_L1)) {
#line 93
            n = vr_add_s64(n, INT64_C(1));
#line 94
            if (vr_gt_s64(n, INT64_C(9))) {
#line 95
                result = n;
#line 95
                done = true;
            } else {
            }
        }
#line 97
        if (!(left_L1 || done)) {
#line 97
            x = vr_div_f64(x, 0x1p+01);
        }
    }
#line 99
    if (!(done)) {
#line 99
        result = vr_neg_s64(n);
#line 99
        done = true;
    }
#line 99
    return result;
}

#line 103 "../../testdata/cgen/flow.vare"
static int64_t main_first(vr_ctx *ctx, vr_slice_int64 xs, int64_t want) {
    int64_t i = INT64_C(0);
    int64_t result = INT64_C(0);
    bool left_L1 = false;
    bool done = false;
#line 104
    i = INT64_C(0);
#line 105
    left_L1 = false;
#line 105
    while (!(left_L1)) {
#line 105
        if (vr_not_bool(vr_lt_s64(i, xs.len))) {
#line 105
            left_L1 = true;
        } else {
        }
#line 106
        if (!(left_L1)) {
#line 106
            if (vr_ge_u64((uint64_t)i, (uint64_t)xs.len)) {
#line 106
                vr_panic(ctx, 2, vr_s64((uint64_t)i), vr_s64((uint64_t)xs.len), INT64_C(0)); /* IndexOutOfRange */
            } else {
            }
#line 106
            if (vr_eq_s64((*(xs.data + i)), want)) {
#line 107
                left_L1 = true;
            } else {
            }
        }
#line 105
        if (!(left_L1)) {
#line 105
            i = vr_add_s64(i, INT64_C(1));
        }
    }
#line 110
    result = i;
#line 110
    done = true;
#line 110
    return result;
}

#line 114 "../../testdata/cgen/flow.vare"
static int64_t main_never(vr_ctx *ctx, int64_t n) {
    int64_t result = INT64_C(0);
    bool done = false;
#line 115
    while (!(done)) {
#line 116
        if (vr_gt_s64(n, INT64_C(50))) {
#line 117
            result = n;
#line 117
            done = true;
        } else {
        }
#line 119
        if (!(done)) {
#line 119
            n = vr_mul_s64(n, INT64_C(3));
        }
    }
#line 121
    if (!(done)) {
#line 121
        vr_panic(ctx, 5, INT64_C(0), INT64_C(0), INT64_C(0)); /* Unreachable */
    }
#line 121
    return result;
}

#line 123 "../../testdata/cgen/flow.vare"
static int64_t main_three(vr_ctx *ctx) {
    vr_array_2 xs = {0};
    vr_array_2 lit = {0};
    vr_slice_int64 t = {0};
    int64_t t_1 = INT64_C(0);
    vr_slice_int64 t_2 = {0};
    int64_t t_3 = INT64_C(0);
    int64_t result = INT64_C(0);
    bool done = false;
#line 124
    lit = (vr_array_2){0};
#line 124
    lit.a[INT64_C(0)] = INT64_C(4);
#line 124
    lit.a[INT64_C(1)] = INT64_C(5);
#line 124
    lit.a[INT64_C(2)] = INT64_C(6);
#line 124
    xs = lit;
#line 125
    t.data = (int64_t *)(&xs.a[INT64_C(0)]);
#line 125
    t.len = INT64_C(3);
#line 125
    t.cap = INT64_C(3);
#line 125
    t_1 = main_first(ctx, t, INT64_C(5));
#line 125
    t_2.data = (int64_t *)(&xs.a[INT64_C(0)]);
#line 125
    t_2.len = INT64_C(3);
#line 125
    t_2.cap = INT64_C(3);
#line 125
    t_3 = main_first(ctx, t_2, INT64_C(9));
#line 125
    result = vr_add_s64(vr_mul_s64(t_1, INT64_C(100)), t_3);
#line 125
    done = true;
#line 125
    return result;
}

#line 57 "../../testdata/cgen/flow.vare"
static void main_named_func1(vr_ctx *ctx, void *env) {
    int64_t *r = NULL;
    bool done = false;
#line 57
    r = (*(main_named_func1_env *)env).p0; /* E-2 */
#line 57
    (*r) = vr_add_s64((*r), INT64_C(5));
#line 57
    done = true;
}
