plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "org.varemara.example"
    compileSdk = 36

    defaultConfig {
        applicationId = "org.varemara.example"
        minSdk = 28 // the libraries are built for Android 9 (-android-api)
        targetSdk = 36
        versionCode = 1
        versionName = "1.0"
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    // build.sh puts the libraries into app/src/main/jniLibs/<processor>, where the
    // plugin takes them from.
}

kotlin {
    compilerOptions {
        jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
    }
}
