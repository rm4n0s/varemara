/* What the callback of the address sanitizer calls (internal/cgen, asan.go), with reports that no compiler writes: the test gives the text, the address and the kind. */
void runtime_asanExplain(void *ctx, unsigned char *text, unsigned long addr, unsigned char *kind);

void c_explain(void *text, void *addr, void *kind) {
    static unsigned long ctx[32]; /* a context of zeros */
    runtime_asanExplain(ctx, text, (unsigned long)addr, kind);
}
