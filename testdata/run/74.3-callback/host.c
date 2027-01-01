#include <stdatomic.h>
#include <stdint.h>
#include <stdlib.h>
#ifdef _WIN32
#include <windows.h>
#else
#include <pthread.h>
#endif

typedef int32_t (*listener)(void *, int32_t);
typedef int32_t (*dispatcher)(listener, void *, int32_t);

struct subscription {
    dispatcher call;
    listener fn;
    void *user;
    atomic_int accepting;
    int32_t result;
#ifdef _WIN32
    HANDLE worker;
#else
    pthread_t worker;
#endif
};

static int32_t direct(listener fn, void *user, int32_t n) {
    return fn(user, n);
}

void *subscribe(void *call, void *callback, void *user) {
    struct subscription *s = malloc(sizeof *s);
    if (!s) return NULL;
    s->call = call ? (dispatcher)call : direct;
    s->fn = (listener)callback;
    s->user = user;
    atomic_init(&s->accepting, 1);
    return s;
}

/* Only the owner and the single worker call deliver. The owner joins
   the worker before destroying the registration, even after removal. */
int32_t deliver(void *sub, int32_t n) {
    struct subscription *s = sub;
    if (!atomic_load(&s->accepting)) return -1;
    return s->call(s->fn, s->user, n);
}

#ifdef _WIN32
static DWORD WINAPI work(void *arg)
#else
static void *work(void *arg)
#endif
{
    struct subscription *s = arg;
    s->result = deliver(s, 3);
    return 0;
}

int32_t launch(void *sub) {
    struct subscription *s = sub;
#ifdef _WIN32
    s->worker = CreateThread(NULL, 0, work, s, 0, NULL);
    return s->worker != NULL;
#else
    return pthread_create(&s->worker, NULL, work, s) == 0;
#endif
}

void unsubscribe(void *sub) {
    struct subscription *s = sub;
    atomic_store(&s->accepting, 0);
}

int32_t drain(void *sub) {
    struct subscription *s = sub;
#ifdef _WIN32
    if (WaitForSingleObject(s->worker, INFINITE) != WAIT_OBJECT_0 ||
        !CloseHandle(s->worker)) return -1;
#else
    if (pthread_join(s->worker, NULL)) return -1;
#endif
    int32_t result = s->result;
    free(s);
    return result;
}
