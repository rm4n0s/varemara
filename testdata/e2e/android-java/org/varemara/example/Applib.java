package org.varemara.example;

/** What Applib.kt of examples/android is, in Java: the functions of jni.c. */
final class Applib {
    static {
        String dir = System.getProperty("applib.dir");
        System.load(dir + "/libapplib.so");
        System.load(dir + "/libapplibjni.so");
    }

    native int count(String text);

    native String check(String text);

    native String[] words(String text);

    native boolean event(byte activation);
}
