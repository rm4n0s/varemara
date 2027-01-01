/*
 * What Kotlin calls: functions with the names that JNI looks for, which hand the
 * call on to the library in Varemara. A string of Java becomes one of C here, and
 * the function that applib_each calls for every word puts it into an array of Java.
 */
#include <jni.h>
#include <stdio.h>

#include "applib.h"

JNIEXPORT jint JNICALL Java_org_varemara_example_Applib_count(JNIEnv *env, jobject self, jstring text) {
    (void)self;
    const char *c = (*env)->GetStringUTFChars(env, text, NULL);
    if (c == NULL) {
        return 0; /* no memory: Java has an exception */
    }
    jint n = applib_count((uint8_t *)c);
    (*env)->ReleaseStringUTFChars(env, text, c);
    return n;
}

JNIEXPORT jstring JNICALL Java_org_varemara_example_Applib_check(JNIEnv *env, jobject self, jstring text) {
    (void)self;
    const char *c = (*env)->GetStringUTFChars(env, text, NULL);
    if (c == NULL) {
        return NULL;
    }
    char said[256];
    int32_t value = applib_check((uint8_t *)c, (uint8_t *)said, sizeof said);
    (*env)->ReleaseStringUTFChars(env, text, c);
    if (value >= 0) {
        (void)snprintf(said, sizeof said, "%d", value);
    }
    return (*env)->NewStringUTF(env, said);
}

struct words {
    JNIEnv *env;
    jobjectArray array;
};

/* Called by applib_each. */
static void put_word(void *with, const char *word, int32_t index) {
    struct words *w = with;
    jstring s = (*w->env)->NewStringUTF(w->env, word);
    if (s != NULL) {
        (*w->env)->SetObjectArrayElement(w->env, w->array, index, s);
        (*w->env)->DeleteLocalRef(w->env, s);
    }
}

JNIEXPORT jobjectArray JNICALL Java_org_varemara_example_Applib_words(JNIEnv *env, jobject self, jstring text) {
    (void)self;
    const char *c = (*env)->GetStringUTFChars(env, text, NULL);
    if (c == NULL) {
        return NULL;
    }
    struct words w = {env, NULL};
    jclass string = (*env)->FindClass(env, "java/lang/String");
    if (string != NULL) {
        w.array = (*env)->NewObjectArray(env, applib_count((uint8_t *)c), string, NULL);
    }
    if (w.array != NULL) {
        (void)applib_each((uint8_t *)c, (void *)put_word, &w);
    }
    (*env)->ReleaseStringUTFChars(env, text, c);
    return w.array;
}

/* Exercise one event on the calling thread. The sender can reuse its
 * bytes immediately, and a late delivery cannot reach a new owner. */
JNIEXPORT jboolean JNICALL Java_org_varemara_example_Applib_event(JNIEnv *env, jobject self, jbyte activation) {
    (void)env;
    (void)self;
    int32_t h = applib_start();
    if (!h) return JNI_FALSE;
    uint8_t data = (uint8_t)activation;
    int32_t posted = applib_post(h, &data, 1);
    data = 0;
    int32_t taken = applib_take(h, &data, 1);
    int32_t stopped = applib_stop(h);
    return posted == 1 && taken == 1 && data == (uint8_t)activation &&
           stopped == 1 && applib_post(h, &data, 1) == -1;
}
