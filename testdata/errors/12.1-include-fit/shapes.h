#ifndef SHAPES_H
#define SHAPES_H
#include <stdint.h>
int64_t area(int32_t w, int32_t h);
int32_t narrow(int32_t n);
void label(char *text, int32_t n);
float ratio(float x);
void nothing(void);
unsigned count(void);
const char *title(void);
int64_t wide(int64_t n);
#define BIG 5000000000
#define NEGATIVE (-1)
#define WORD "word"
#define HALF 0.5
#endif
