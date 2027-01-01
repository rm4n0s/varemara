void id_call(void *callback, void *slot) {
    ((void (*)(void *))callback)(slot);
}
