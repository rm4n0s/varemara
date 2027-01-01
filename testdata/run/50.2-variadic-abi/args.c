#include <stdarg.h>
#include <stdint.h>

int32_t read_args(int64_t *numbers, double *fractions, int32_t count, ...) {
    va_list args;
    va_start(args, count);
    int32_t i = 0;
    if (count != 0) {
        numbers[0] = va_arg(args, int32_t);
        numbers[1] = va_arg(args, int64_t);
        fractions[i++] = va_arg(args, double);
        numbers[2] = *va_arg(args, uint8_t *);
        numbers[3] = va_arg(args, uint32_t);
        for (int j = 4; j < 8; j++) {
            numbers[j] = va_arg(args, int64_t);
        }
        for (int j = 0; j < count; j++) {
            fractions[i++] = va_arg(args, double);
        }
    }
    va_end(args);
    return i;
}

void write_args(int32_t a, double b, ...) {
    va_list args;
    va_start(args, b);
    *va_arg(args, int32_t *) = a;
    *va_arg(args, double *) = b;
    va_end(args);
}
