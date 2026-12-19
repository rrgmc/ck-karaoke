plugins {
    id("com.android.application") version "8.13.2" apply false
    // 2.4.10 or later: the compiler in 2.0.21 cannot parse the version string
    // of the JDK 25 that Android Studio ships, and fails with a bare
    // "IllegalArgumentException: 25.0.2".
    id("org.jetbrains.kotlin.android") version "2.4.10" apply false
}
