// The other side of main.vare: functions of C with every kind and number of parameters, and
// calls of the functions of Varemara with the same.
#include <stdint.h>

static int32_t one = 1, two = -2;

int32_t *number(int32_t n) { return n == 1 ? &one : &two; }

int64_t c_0(void) {
	uint64_t h = 7;
	return (int64_t)h;
}

int64_t vare_0(void);
int32_t back_0(void) { return vare_0() == c_0(); }

double c_1(int64_t a0) {
	uint64_t h = 8;
	h = h * 31 + (uint64_t)(int64_t)a0;
	return (double)(int32_t)(h % 100000);
}

double vare_1(int64_t a0);
int32_t back_1(void) { return vare_1((int64_t)(77LL)) == c_1((int64_t)(77LL)); }

int8_t c_2(int64_t a0, int8_t a1) {
	uint64_t h = 9;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)a1;
	return (int8_t)h;
}

int8_t vare_2(int64_t a0, int8_t a1);
int32_t back_2(void) { return vare_2((int64_t)(-5000000000LL), (int8_t)(-5)) == c_2((int64_t)(-5000000000LL), (int8_t)(-5)); }

uint32_t c_3(int64_t a0, int8_t a1, uint16_t a2) {
	uint64_t h = 10;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	return (uint32_t)h;
}

uint32_t vare_3(int64_t a0, int8_t a1, uint16_t a2);
int32_t back_3(void) { return vare_3((int64_t)(77LL), (int8_t)(100), (uint16_t)(9)) == c_3((int64_t)(77LL), (int8_t)(100), (uint16_t)(9)); }

float c_4(int64_t a0, int8_t a1, uint16_t a2, int32_t a3) {
	uint64_t h = 11;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)a3;
	return (float)(int32_t)(h % 100000);
}

float vare_4(int64_t a0, int8_t a1, uint16_t a2, int32_t a3);
int32_t back_4(void) { return vare_4((int64_t)(-5000000000LL), (int8_t)(-128), (uint16_t)(65000), (int32_t)(2000000000)) == c_4((int64_t)(-5000000000LL), (int8_t)(-128), (uint16_t)(65000), (int32_t)(2000000000)); }

uint8_t c_5(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4) {
	uint64_t h = 12;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)a3;
	h = h * 31 + (uint64_t)(int64_t)a4;
	return (uint8_t)h;
}

uint8_t vare_5(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4);
int32_t back_5(void) { return vare_5((int64_t)(77LL), (int8_t)(-5), (uint16_t)(9), (int32_t)(-70000), (uint8_t)(3)) == c_5((int64_t)(77LL), (int8_t)(-5), (uint16_t)(9), (int32_t)(-70000), (uint8_t)(3)); }

int32_t c_6(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4, int32_t *a5) {
	uint64_t h = 13;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)a3;
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)*a5;
	return (int32_t)h;
}

int32_t vare_6(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4, int32_t *a5);
int32_t back_6(void) { return vare_6((int64_t)(-5000000000LL), (int8_t)(100), (uint16_t)(65000), (int32_t)(2000000000), (uint8_t)(250), &two) == c_6((int64_t)(-5000000000LL), (int8_t)(100), (uint16_t)(65000), (int32_t)(2000000000), (uint8_t)(250), &two); }

uint64_t c_7(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4, int32_t *a5, int16_t a6) {
	uint64_t h = 14;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)a3;
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)*a5;
	h = h * 31 + (uint64_t)(int64_t)a6;
	return (uint64_t)h;
}

uint64_t vare_7(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4, int32_t *a5, int16_t a6);
int32_t back_7(void) { return vare_7((int64_t)(77LL), (int8_t)(-128), (uint16_t)(9), (int32_t)(-70000), (uint8_t)(3), &one, (int16_t)(32000)) == c_7((int64_t)(77LL), (int8_t)(-128), (uint16_t)(9), (int32_t)(-70000), (uint8_t)(3), &one, (int16_t)(32000)); }

int16_t c_8(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4, int32_t *a5, int16_t a6, uint32_t a7) {
	uint64_t h = 15;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)a3;
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)*a5;
	h = h * 31 + (uint64_t)(int64_t)a6;
	h = h * 31 + (uint64_t)(int64_t)a7;
	return (int16_t)h;
}

int16_t vare_8(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4, int32_t *a5, int16_t a6, uint32_t a7);
int32_t back_8(void) { return vare_8((int64_t)(-5000000000LL), (int8_t)(-5), (uint16_t)(65000), (int32_t)(2000000000), (uint8_t)(250), &two, (int16_t)(-300), (uint32_t)(11U)) == c_8((int64_t)(-5000000000LL), (int8_t)(-5), (uint16_t)(65000), (int32_t)(2000000000), (uint8_t)(250), &two, (int16_t)(-300), (uint32_t)(11U)); }

uint16_t c_9(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4, int32_t *a5, int16_t a6, uint32_t a7, uint64_t a8) {
	uint64_t h = 16;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)a3;
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)*a5;
	h = h * 31 + (uint64_t)(int64_t)a6;
	h = h * 31 + (uint64_t)(int64_t)a7;
	h = h * 31 + (uint64_t)(int64_t)a8;
	return (uint16_t)h;
}

uint16_t vare_9(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4, int32_t *a5, int16_t a6, uint32_t a7, uint64_t a8);
int32_t back_9(void) { return vare_9((int64_t)(77LL), (int8_t)(100), (uint16_t)(9), (int32_t)(-70000), (uint8_t)(3), &one, (int16_t)(32000), (uint32_t)(4000000000U), (uint64_t)(13LL)) == c_9((int64_t)(77LL), (int8_t)(100), (uint16_t)(9), (int32_t)(-70000), (uint8_t)(3), &one, (int16_t)(32000), (uint32_t)(4000000000U), (uint64_t)(13LL)); }

int32_t *c_10(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4, int32_t *a5, int16_t a6, uint32_t a7, uint64_t a8, int64_t a9, uint8_t a10) {
	uint64_t h = 17;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)a3;
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)*a5;
	h = h * 31 + (uint64_t)(int64_t)a6;
	h = h * 31 + (uint64_t)(int64_t)a7;
	h = h * 31 + (uint64_t)(int64_t)a8;
	h = h * 31 + (uint64_t)(int64_t)a9;
	h = h * 31 + (uint64_t)(int64_t)a10;
	return number((int32_t)(h % 2 + 1));
}

int32_t *vare_10(int64_t a0, int8_t a1, uint16_t a2, int32_t a3, uint8_t a4, int32_t *a5, int16_t a6, uint32_t a7, uint64_t a8, int64_t a9, uint8_t a10);
int32_t back_10(void) { return vare_10((int64_t)(-5000000000LL), (int8_t)(-128), (uint16_t)(65000), (int32_t)(2000000000), (uint8_t)(250), &two, (int16_t)(-300), (uint32_t)(11U), (uint64_t)(10000000000LL), (int64_t)(77LL), (uint8_t)(250)) == c_10((int64_t)(-5000000000LL), (int8_t)(-128), (uint16_t)(65000), (int32_t)(2000000000), (uint8_t)(250), &two, (int16_t)(-300), (uint32_t)(11U), (uint64_t)(10000000000LL), (int64_t)(77LL), (uint8_t)(250)); }

int64_t c_11(double a0) {
	uint64_t h = 18;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	return (int64_t)h;
}

int64_t vare_11(double a0);
int32_t back_11(void) { return vare_11(3.75) == c_11(3.75); }

double c_12(double a0, float a1, double a2) {
	uint64_t h = 19;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a2 * 4);
	return (double)(int32_t)(h % 100000);
}

double vare_12(double a0, float a1, double a2);
int32_t back_12(void) { return vare_12(-0.5, -2.25f, 3.75) == c_12(-0.5, -2.25f, 3.75); }

int8_t c_13(double a0, float a1, double a2, float a3) {
	uint64_t h = 20;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a2 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	return (int8_t)h;
}

int8_t vare_13(double a0, float a1, double a2, float a3);
int32_t back_13(void) { return vare_13(123456.25, 1000.75f, -0.5, -2.25f) == c_13(123456.25, 1000.75f, -0.5, -2.25f); }

uint32_t c_14(double a0, float a1, double a2, float a3, double a4) {
	uint64_t h = 21;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a2 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a4 * 4);
	return (uint32_t)h;
}

uint32_t vare_14(double a0, float a1, double a2, float a3, double a4);
int32_t back_14(void) { return vare_14(3.75, 1.5f, 123456.25, 1000.75f, -0.5) == c_14(3.75, 1.5f, 123456.25, 1000.75f, -0.5); }

float c_15(double a0, float a1, double a2, float a3, double a4, float a5, double a6, float a7) {
	uint64_t h = 22;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a2 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a4 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a5 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a6 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a7 * 4);
	return (float)(int32_t)(h % 100000);
}

float vare_15(double a0, float a1, double a2, float a3, double a4, float a5, double a6, float a7);
int32_t back_15(void) { return vare_15(-0.5, -2.25f, 3.75, 1.5f, 123456.25, 1000.75f, -0.5, -2.25f) == c_15(-0.5, -2.25f, 3.75, 1.5f, 123456.25, 1000.75f, -0.5, -2.25f); }

uint8_t c_16(double a0, float a1, double a2, float a3, double a4, float a5, double a6, float a7, double a8) {
	uint64_t h = 23;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a2 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a4 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a5 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a6 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a7 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a8 * 4);
	return (uint8_t)h;
}

uint8_t vare_16(double a0, float a1, double a2, float a3, double a4, float a5, double a6, float a7, double a8);
int32_t back_16(void) { return vare_16(123456.25, 1000.75f, -0.5, -2.25f, 3.75, 1.5f, 123456.25, 1000.75f, -0.5) == c_16(123456.25, 1000.75f, -0.5, -2.25f, 3.75, 1.5f, 123456.25, 1000.75f, -0.5); }

int32_t c_17(double a0, float a1, double a2, float a3, double a4, float a5, double a6, float a7, double a8, float a9) {
	uint64_t h = 24;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a2 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a4 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a5 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a6 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a7 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a8 * 4);
	h = h * 31 + (uint64_t)(int64_t)(a9 * 4);
	return (int32_t)h;
}

int32_t vare_17(double a0, float a1, double a2, float a3, double a4, float a5, double a6, float a7, double a8, float a9);
int32_t back_17(void) { return vare_17(3.75, 1.5f, 123456.25, 1000.75f, -0.5, -2.25f, 3.75, 1.5f, 123456.25, 1000.75f) == c_17(3.75, 1.5f, 123456.25, 1000.75f, -0.5, -2.25f, 3.75, 1.5f, 123456.25, 1000.75f); }

uint64_t c_18(int64_t a0, float a1) {
	uint64_t h = 25;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	return (uint64_t)h;
}

uint64_t vare_18(int64_t a0, float a1);
int32_t back_18(void) { return vare_18((int64_t)(-5000000000LL), -2.25f) == c_18((int64_t)(-5000000000LL), -2.25f); }

int16_t c_19(int64_t a0, float a1, uint16_t a2, double a3) {
	uint64_t h = 26;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	return (int16_t)h;
}

int16_t vare_19(int64_t a0, float a1, uint16_t a2, double a3);
int32_t back_19(void) { return vare_19((int64_t)(77LL), 1000.75f, (uint16_t)(9), 123456.25) == c_19((int64_t)(77LL), 1000.75f, (uint16_t)(9), 123456.25); }

uint16_t c_20(int64_t a0, float a1, uint16_t a2, double a3, uint8_t a4) {
	uint64_t h = 27;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)a4;
	return (uint16_t)h;
}

uint16_t vare_20(int64_t a0, float a1, uint16_t a2, double a3, uint8_t a4);
int32_t back_20(void) { return vare_20((int64_t)(-5000000000LL), 1.5f, (uint16_t)(65000), 3.75, (uint8_t)(250)) == c_20((int64_t)(-5000000000LL), 1.5f, (uint16_t)(65000), 3.75, (uint8_t)(250)); }

int32_t *c_21(int64_t a0, float a1, uint16_t a2, double a3, uint8_t a4, float a5, int16_t a6) {
	uint64_t h = 28;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)(int64_t)(a5 * 4);
	h = h * 31 + (uint64_t)(int64_t)a6;
	return number((int32_t)(h % 2 + 1));
}

int32_t *vare_21(int64_t a0, float a1, uint16_t a2, double a3, uint8_t a4, float a5, int16_t a6);
int32_t back_21(void) { return vare_21((int64_t)(77LL), -2.25f, (uint16_t)(9), -0.5, (uint8_t)(3), 1000.75f, (int16_t)(32000)) == c_21((int64_t)(77LL), -2.25f, (uint16_t)(9), -0.5, (uint8_t)(3), 1000.75f, (int16_t)(32000)); }

int64_t c_22(int64_t a0, float a1, uint16_t a2, double a3, uint8_t a4, float a5, int16_t a6, double a7, uint64_t a8) {
	uint64_t h = 29;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)(int64_t)(a5 * 4);
	h = h * 31 + (uint64_t)(int64_t)a6;
	h = h * 31 + (uint64_t)(int64_t)(a7 * 4);
	h = h * 31 + (uint64_t)(int64_t)a8;
	return (int64_t)h;
}

int64_t vare_22(int64_t a0, float a1, uint16_t a2, double a3, uint8_t a4, float a5, int16_t a6, double a7, uint64_t a8);
int32_t back_22(void) { return vare_22((int64_t)(-5000000000LL), 1000.75f, (uint16_t)(65000), 123456.25, (uint8_t)(250), 1.5f, (int16_t)(-300), 3.75, (uint64_t)(10000000000LL)) == c_22((int64_t)(-5000000000LL), 1000.75f, (uint16_t)(65000), 123456.25, (uint8_t)(250), 1.5f, (int16_t)(-300), 3.75, (uint64_t)(10000000000LL)); }

double c_23(int64_t a0, float a1, uint16_t a2, double a3, uint8_t a4, float a5, int16_t a6, double a7, uint64_t a8, float a9, uint8_t a10, double a11) {
	uint64_t h = 30;
	h = h * 31 + (uint64_t)(int64_t)a0;
	h = h * 31 + (uint64_t)(int64_t)(a1 * 4);
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)(int64_t)(a5 * 4);
	h = h * 31 + (uint64_t)(int64_t)a6;
	h = h * 31 + (uint64_t)(int64_t)(a7 * 4);
	h = h * 31 + (uint64_t)(int64_t)a8;
	h = h * 31 + (uint64_t)(int64_t)(a9 * 4);
	h = h * 31 + (uint64_t)(int64_t)a10;
	h = h * 31 + (uint64_t)(int64_t)(a11 * 4);
	return (double)(int32_t)(h % 100000);
}

double vare_23(int64_t a0, float a1, uint16_t a2, double a3, uint8_t a4, float a5, int16_t a6, double a7, uint64_t a8, float a9, uint8_t a10, double a11);
int32_t back_23(void) { return vare_23((int64_t)(77LL), 1.5f, (uint16_t)(9), 3.75, (uint8_t)(3), -2.25f, (int16_t)(32000), -0.5, (uint64_t)(13LL), 1000.75f, (uint8_t)(3), 123456.25) == c_23((int64_t)(77LL), 1.5f, (uint16_t)(9), 3.75, (uint8_t)(3), -2.25f, (int16_t)(32000), -0.5, (uint64_t)(13LL), 1000.75f, (uint8_t)(3), 123456.25); }

int8_t c_24(double a0, int32_t a1, int16_t a2) {
	uint64_t h = 31;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	return (int8_t)h;
}

int8_t vare_24(double a0, int32_t a1, int16_t a2);
int32_t back_24(void) { return vare_24(-0.5, (int32_t)(2000000000), (int16_t)(-300)) == c_24(-0.5, (int32_t)(2000000000), (int16_t)(-300)); }

uint32_t c_25(double a0, int32_t a1, int16_t a2, float a3) {
	uint64_t h = 32;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	return (uint32_t)h;
}

uint32_t vare_25(double a0, int32_t a1, int16_t a2, float a3);
int32_t back_25(void) { return vare_25(123456.25, (int32_t)(-70000), (int16_t)(32000), -2.25f) == c_25(123456.25, (int32_t)(-70000), (int16_t)(32000), -2.25f); }

float c_26(double a0, int32_t a1, int16_t a2, float a3, int8_t a4, uint8_t a5) {
	uint64_t h = 33;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)(int64_t)a5;
	return (float)(int32_t)(h % 100000);
}

float vare_26(double a0, int32_t a1, int16_t a2, float a3, int8_t a4, uint8_t a5);
int32_t back_26(void) { return vare_26(3.75, (int32_t)(2000000000), (int16_t)(-300), 1000.75f, (int8_t)(-5), (uint8_t)(3)) == c_26(3.75, (int32_t)(2000000000), (int16_t)(-300), 1000.75f, (int8_t)(-5), (uint8_t)(3)); }

uint8_t c_27(double a0, int32_t a1, int16_t a2, float a3, int8_t a4, uint8_t a5, double a6, uint8_t a7, uint16_t a8, float a9) {
	uint64_t h = 34;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)(int64_t)a5;
	h = h * 31 + (uint64_t)(int64_t)(a6 * 4);
	h = h * 31 + (uint64_t)(int64_t)a7;
	h = h * 31 + (uint64_t)(int64_t)a8;
	h = h * 31 + (uint64_t)(int64_t)(a9 * 4);
	return (uint8_t)h;
}

uint8_t vare_27(double a0, int32_t a1, int16_t a2, float a3, int8_t a4, uint8_t a5, double a6, uint8_t a7, uint16_t a8, float a9);
int32_t back_27(void) { return vare_27(-0.5, (int32_t)(-70000), (int16_t)(32000), 1.5f, (int8_t)(100), (uint8_t)(250), -0.5, (uint8_t)(250), (uint16_t)(9), 1.5f) == c_27(-0.5, (int32_t)(-70000), (int16_t)(32000), 1.5f, (int8_t)(100), (uint8_t)(250), -0.5, (uint8_t)(250), (uint16_t)(9), 1.5f); }

int32_t c_28(double a0, int32_t a1, int16_t a2, float a3, int8_t a4, uint8_t a5, double a6, uint8_t a7, uint16_t a8, float a9, uint64_t a10, int64_t a11, double a12, int16_t a13) {
	uint64_t h = 35;
	h = h * 31 + (uint64_t)(int64_t)(a0 * 4);
	h = h * 31 + (uint64_t)(int64_t)a1;
	h = h * 31 + (uint64_t)(int64_t)a2;
	h = h * 31 + (uint64_t)(int64_t)(a3 * 4);
	h = h * 31 + (uint64_t)(int64_t)a4;
	h = h * 31 + (uint64_t)(int64_t)a5;
	h = h * 31 + (uint64_t)(int64_t)(a6 * 4);
	h = h * 31 + (uint64_t)(int64_t)a7;
	h = h * 31 + (uint64_t)(int64_t)a8;
	h = h * 31 + (uint64_t)(int64_t)(a9 * 4);
	h = h * 31 + (uint64_t)(int64_t)a10;
	h = h * 31 + (uint64_t)(int64_t)a11;
	h = h * 31 + (uint64_t)(int64_t)(a12 * 4);
	h = h * 31 + (uint64_t)(int64_t)a13;
	return (int32_t)h;
}

int32_t vare_28(double a0, int32_t a1, int16_t a2, float a3, int8_t a4, uint8_t a5, double a6, uint8_t a7, uint16_t a8, float a9, uint64_t a10, int64_t a11, double a12, int16_t a13);
int32_t back_28(void) { return vare_28(123456.25, (int32_t)(2000000000), (int16_t)(-300), -2.25f, (int8_t)(-128), (uint8_t)(3), 123456.25, (uint8_t)(3), (uint16_t)(65000), -2.25f, (uint64_t)(10000000000LL), (int64_t)(77LL), 123456.25, (int16_t)(32000)) == c_28(123456.25, (int32_t)(2000000000), (int16_t)(-300), -2.25f, (int8_t)(-128), (uint8_t)(3), 123456.25, (uint8_t)(3), (uint16_t)(65000), -2.25f, (uint64_t)(10000000000LL), (int64_t)(77LL), 123456.25, (int16_t)(32000)); }
