#include <stdint.h>

typedef void (*vare_word)(void *, uint8_t *, int32_t);

static void call_word(void *context, const char *word, int32_t index) {
    void *const *bridge = context;
    ((vare_word)bridge[0])(bridge[1], (uint8_t *)word, index);
}

void *applib_test_word_bridge(void);

void *applib_test_word_bridge(void) {
    return (void *)call_word;
}
