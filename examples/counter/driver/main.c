#define _GNU_SOURCE
#include "counter.h"
#include <assert.h>
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <sys/mman.h>
#include <unistd.h>

/* The host has a linked renderer and loads the application mailbox.
 * Copy the completed frame into host memory before retiring the model. */
int main(int argc, char **argv) {
    assert(argc == 2);
    void *lib = dlopen(argv[1], RTLD_NOW | RTLD_LOCAL);
    if (!lib) { fprintf(stderr, "%s\n", dlerror()); return 1; }
    int32_t (*start)(void) = dlsym(lib, "applib_start");
    int32_t (*post)(int32_t, uint8_t *, int32_t) = dlsym(lib, "applib_post");
    int32_t (*take)(int32_t, uint8_t *, int32_t) = dlsym(lib, "applib_take");
    int32_t (*stop)(int32_t) = dlsym(lib, "applib_stop");
    assert(start && post && take && stop);
    const uint8_t colors[4][4] = {
        {255,0,0,255}, {0,255,0,255}, {0,0,255,255}, {255,255,255,255}
    };
    int32_t old = 0;
    for (int i = 0; i < 10; i++) {
        int32_t h = start();
        assert(h > 0 && counter_start() == 1 && counter_value() == 0);
        int ready[2];
        assert(pipe(ready) == 0);
        uint8_t *frame = mmap(NULL, 64, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANONYMOUS, -1, 0);
        assert(frame != MAP_FAILED);
        uint8_t event = 1;
        assert(post(old, &event, 1) == -1 && post(h, &event, 1) == 1);
        event = 0;
        assert(take(h, &event, 1) == 1 && counter_send(event) == 1);
        assert(counter_value() == 1 && counter_check() == 1 && counter_pixels(frame, 64) == 64);
        assert(write(ready[1], &event, 1) == 1);
        assert(stop(h) == 1 && counter_stop() == 1);
        assert(counter_send(1) == -1 && post(h, &event, 1) == -1);
        assert(read(ready[0], &event, 1) == 1 && event == 1);
        for (int pixel = 0; pixel < 16; pixel++)
            for (int k = 0; k < 4; k++)
                assert(frame[pixel * 4 + k] == colors[pixel / 8 * 2 + pixel % 4 / 2][k]);
        assert(munmap(frame, 64) == 0);
        for (int k = 0; k < 2; k++) {
            assert(close(ready[k]) == 0);
            assert(fcntl(ready[k], F_GETFD) == -1 && errno == EBADF);
        }
        old = h;
    }
    assert(dlclose(lib) == 0);
    puts("C host: 10 cycles, count 1, layout and delayed pixels match, stale event rejected, zero blocks, mappings and descriptors");
    return 0;
}
