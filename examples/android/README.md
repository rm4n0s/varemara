# An app for Android

One screen in Kotlin that calls a library in Varemara: a line to write in, and below it how many words it has, what it is as a setting or the route of the error, and its words one by one. The library is [`examples/applib`](../applib).

| | |
|---|---|
| `jni.c` | the functions that Kotlin calls, with the names that JNI looks for: they turn strings of Java into those of C and call the library |
| `app/src/main/kotlin/.../Applib.kt` | the same functions as Kotlin sees them |
| `app/src/main/kotlin/.../MainActivity.kt` | the screen |
| `build.sh` | builds the library and `jni.c` for arm64 and x86-64, and then the app |

## Build it

`build.sh` needs the compiler (`VAREMARA=<path>`, or `varemara` in the path) and Android's NDK (`ANDROID_NDK_HOME`, or `ANDROID_HOME` with an NDK in it). That is enough for the libraries, which go into `app/src/main/jniLibs`.

For the app it needs Android's SDK in `ANDROID_HOME` and Gradle too, or Android Studio: open this directory in it after `build.sh` has made the libraries. Where one of them is missing `build.sh` builds the libraries and says so. The first build loads the plugins of Gradle from the internet.

To build the ARM64 library with the native backend, run `VAREMARA_ANDROID_ARM64=native sh build.sh` here. The NDK still links the library and builds the JNI bridge. The x86-64 library always uses the C backend. Leave the variable unset or set it to `c` to build both libraries through C.

## Put it on your phone

1. On the phone turn on "Developer options" (seven taps on the build number) and in them "USB debugging", connect the phone, and allow the computer.
2. `adb devices` lists the phone.
3. `adb install app/build/outputs/apk/debug/app-debug.apk`, and start "Varemara".

What `print`, `println` and a panic of the library write is in the log of the phone: `adb logcat -s applib`.

This is a debug build: Android's tools sign it with a key that they make on your machine for this alone, and a phone takes it over `adb`. A build for a shop has to be signed with a key of your own. Nothing here makes, asks for or touches one: Android's documentation, "Sign your app", says how.
