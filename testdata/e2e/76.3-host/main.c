#include "applib.h"
#include <assert.h>
#include <pthread.h>
#include <stdio.h>
#include <string.h>
#ifdef LOADED
#include <dlfcn.h>
#endif

struct api {
    int32_t (*start)(void);
    int32_t (*post)(int32_t, uint8_t *, int32_t);
    int32_t (*take)(int32_t, uint8_t *, int32_t);
    int32_t (*stop)(int32_t);
};
struct job {
    struct api api;
    int32_t handle;
};

static void *send_event(void *arg) {
    struct job *j = arg;
    uint8_t data[] = {1, 0, 7};
    assert(j->api.post(j->handle, data, 3) == 1);
    memset(data, 0, sizeof data);
    assert(j->api.take(j->handle, data, 3) == -1);
    assert(j->api.stop(j->handle) == -1);
    return NULL;
}

int main(int argc, char **argv) {
#ifdef LOADED
    assert(argc == 2);
    void *lib = dlopen(argv[1], RTLD_NOW | RTLD_LOCAL);
    if (!lib) { fprintf(stderr, "%s\n", dlerror()); return 1; }
    struct api api = {dlsym(lib, "applib_start"), dlsym(lib, "applib_post"),
                      dlsym(lib, "applib_take"), dlsym(lib, "applib_stop")};
    assert(api.start && api.post && api.take && api.stop);
#else
    (void)argc;
    (void)argv;
    struct api api = {applib_start, applib_post, applib_take, applib_stop};
#endif
    int32_t old = 0;
    for (int i = 0; i < 50; i++) {
        struct job j = {api, api.start()};
        int32_t h = j.handle;
        uint8_t data[3] = {1, 0, 7};
        assert(h > 0 && h != old && api.start() == 0);
        assert(api.post(old, data, 3) == -1);
        assert(api.post(h, NULL, 3) == -1 && api.post(h, data, -1) == -1);
        assert(api.post(h, data, 3) == 1);
        memset(data, 0, sizeof data);
        assert(api.take(h, data, 3) == 3 && memcmp(data, "\1\0\7", 3) == 0);
        pthread_t worker;
        assert(pthread_create(&worker, NULL, send_event, &j) == 0);
        assert(pthread_join(worker, NULL) == 0);
        assert(api.post(h, data, 3) == 0 && api.stop(h) == -1);
        memset(data, 0, sizeof data);
        assert(api.take(h, data, 2) == -1 && api.take(h, data, 3) == 3);
        assert(memcmp(data, "\1\0\7", 3) == 0);
        assert(api.take(h, data, 3) == 0 && api.stop(h) == 1);
        assert(api.post(h, data, 3) == -1 && api.stop(h) == -1);
        old = h;
    }
#ifdef LOADED
    assert(dlclose(lib) == 0);
#endif
    puts("50 cycles, owner and worker bytes match, drained, stale events rejected");
    return 0;
}
