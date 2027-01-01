package org.varemara.example;

/** Calls the library as the screen of the example does, and prints what it says. */
public final class Main {
    public static void main(String[] args) throws InterruptedException {
        Applib applib = new Applib();
        if (!applib.event((byte) 1) || !applib.event((byte) 2)) throw new AssertionError("event");
        System.out.println(applib.count("three words here"));
        System.out.println(applib.check("width = 80"));
        System.out.println(applib.check("width"));
        System.out.println(applib.check("width = 8O"));
        System.out.println(String.join("|", applib.words("  each   by a call ")));
        System.out.println(applib.words("").length);
        // From a thread of Java, which the library did not start.
        Thread thread = new Thread(() -> System.out.println(applib.count("on another thread")));
        thread.start();
        thread.join();
    }
}
