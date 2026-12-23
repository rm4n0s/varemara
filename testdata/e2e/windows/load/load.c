/* A program of C for Windows that loads a library of Varemara while it runs: the start of the library runs then, inside
   the call that loads it, and never again. */
#include <stdint.h>
#include <stdio.h>
#include <windows.h>

typedef int32_t calls(void);

static DWORD WINAPI call(void *f) {
    ((calls *)f)();
    return 0;
}

int main(int argc, char **argv) {
    if (argc < 2) {
        return 1;
    }
    fprintf(stderr, "main of C\n");
    int console = SetConsoleOutputCP(1252); /* 0 when there is none */
    HMODULE library = LoadLibraryA(argv[1]);
    if (library == NULL) {
        fprintf(stderr, "no library: %lu\n", GetLastError());
        return 1;
    }
    fprintf(stderr, "the library is loaded\n");
    calls *f = (calls *)(void *)GetProcAddress(library, "start_calls");
    if (f == NULL) {
        fprintf(stderr, "no start_calls: %lu\n", GetLastError());
        return 1;
    }
    f();
    HANDLE thread = CreateThread(NULL, 0, call, (void *)f, 0, NULL);
    if (thread == NULL || WaitForSingleObject(thread, 60000) != WAIT_OBJECT_0) {
        return 1;
    }
    if (console) {
        fprintf(stderr, "the page of the console: %u\n", GetConsoleOutputCP());
    }
    fprintf(stderr, "again: %d\n", LoadLibraryA(argv[1]) == library);
    f();
    return 0;
}
