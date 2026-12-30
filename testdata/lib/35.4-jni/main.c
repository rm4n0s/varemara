/* A program of C that calls the library from two threads. On Android it loads the
   library while it runs, as an app does; its argument is what jni_say is given. */
#include "jni.h"
#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>
#ifdef __ANDROID__
#include <dlfcn.h>
#endif

typedef int32_t (*add_function)(void *, void *, int32_t, int32_t);

static add_function add;

static void *work(void *arg) {
    int32_t first = *(int32_t *)arg;
    for (int32_t i = 0; i < 100000; i++) {
        if (add(NULL, NULL, first, i) != first + i) {
            return "a wrong sum";
        }
    }
    return NULL;
}

int main(int argc, char **argv) {
    int32_t (*two)(void *, void *, int32_t);
    add_function typed;
    void (*say)(int32_t);
#ifdef __ANDROID__
    void *library = dlopen("./libjni.so", RTLD_NOW);
    if (library == NULL) {
        printf("%s\n", dlerror());
        return 1;
    }
    *(void **)&add = dlsym(library, "Java_org_example_Tally_add");
    *(void **)&two = dlsym(library, "Java_org_example_Tally_add_1two");
    *(void **)&typed = dlsym(library, "Java_org_example_Tally_add__II");
    *(void **)&say = dlsym(library, "jni_say");
#else
    add = Java_org_example_Tally_add;
    two = Java_org_example_Tally_add_1two;
    typed = Java_org_example_Tally_add__II;
    say = jni_say;
#endif
    if (add == NULL || two == NULL || typed == NULL || say == NULL) {
        printf("a function is not there\n");
        return 1;
    }
    printf("%d %d %d\n", add(NULL, NULL, 40, 2), two(NULL, NULL, 40), typed(NULL, NULL, 40, 2));
    int32_t one = 1, thousand = 1000;
    pthread_t a, b;
    if (pthread_create(&a, NULL, work, &one) != 0 || pthread_create(&b, NULL, work, &thousand) != 0) {
        return 1;
    }
    void *first, *second;
    pthread_join(a, &first);
    pthread_join(b, &second);
    printf("threads: %s, %s\n", first == NULL ? "well" : (char *)first, second == NULL ? "well" : (char *)second);
    fflush(stdout);
    say(argc > 1 ? atoi(argv[1]) : 1);
    printf("end\n");
    return 0;
}
