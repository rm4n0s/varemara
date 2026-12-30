/* Functions whose names have a "$", as the headers of macOS give some of its
   functions one for the linker. C11 has it in no name; gcc and clang take it. */
#include <stdarg.h>
#include <stdint.h>

int32_t twice(int32_t x);
int32_t twice$NEW(int32_t x);
int32_t twice_NEW(int32_t x);
int64_t sum$ALL$2(int32_t n, ...);

int32_t twice(int32_t x) { return x * 200; }

int32_t twice$NEW(int32_t x) { return x * 2; }

int32_t twice_NEW(int32_t x) { return x * 2000; }

int64_t sum$ALL$2(int32_t n, ...) {
    va_list list;
    int64_t all = 0;
    va_start(list, n);
    while (n-- > 0) {
        all += va_arg(list, int64_t);
    }
    va_end(list);
    return all;
}
