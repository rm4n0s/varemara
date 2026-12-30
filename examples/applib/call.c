/* The function of C that applib_each is given has this form. */
#include <stdint.h>

typedef void (*applib_word)(void *with, const char *word, int32_t index);

void applib_call(void *f, void *with, const uint8_t *word, int32_t index);

void applib_call(void *f, void *with, const uint8_t *word, int32_t index) {
    ((applib_word)f)(with, (const char *)word, index);
}
