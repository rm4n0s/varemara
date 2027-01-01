package org.varemara.example

/** The functions of the library in Varemara (examples/applib), through jni.c. */
object Applib {
    init {
        System.loadLibrary("applibjni") // which loads libapplib.so
    }

    /** How many words the text has. */
    external fun count(text: String): Int

    /** The value of a setting such as "width = 80", or the route of its error. */
    external fun check(text: String): String

    /** The words of the text, each handed over by a call from the library. */
    external fun words(text: String): Array<String>

    /** Send an activation through the native mailbox and retire it. */
    external fun event(activation: Byte): Boolean
}
