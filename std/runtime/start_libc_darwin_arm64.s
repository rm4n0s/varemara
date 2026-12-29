// dyld calls the LC_MAIN entry as main(argc, argv, envp, apple).
// Keep the incoming frame and pass a zero Context as in start.c.
.text
.global vr_mac_start
vr_mac_start:
	stp x29, x30, [sp, -16]!
	mov x29, sp
	mov x2, x1
	mov w1, w0
	stp xzr, xzr, [sp, -80]!
	stp xzr, xzr, [sp, 16]
	stp xzr, xzr, [sp, 32]
	stp xzr, xzr, [sp, 48]
	stp xzr, xzr, [sp, 64]
	mov x0, sp
	bl runtime_rt0
	udf 0

// The native backend has no address sanitizer (SPEC §27.4).
.global vr_asan_active
vr_asan_active:
	mov w0, 0
	ret
.global vr_asan_poison
vr_asan_poison:
	ret
.global vr_asan_unpoison
vr_asan_unpoison:
	ret
.global vr_asan_install
vr_asan_install:
	ret
