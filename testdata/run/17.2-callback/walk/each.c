#include <stdint.h>

/* The program has this function, with the directive //vare:export vr_visit. */
double vr_visit(void *data, int32_t i, double x);

typedef double (*visitor)(void *data, int32_t i, double x);

int64_t each(int32_t n, visitor visit, void *data) {
	int64_t calls = 0;
	for (int32_t i = 0; i < n; i++) {
		if (visit(data, i, i * 0.5) < 0) return -1;
		calls++;
	}
	vr_visit(data, 100, 0.25);
	return calls;
}

visitor chosen(void) { return vr_visit; }
