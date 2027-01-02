import java.util.Properties
import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
}

// **The trial identity.** With it, these apps install beside the released ones and never touch their favorites.
// `false` gives them the real IDs and names, and is the one edit that the switch needs here.
val isTrial = true

// The version comes from version/VERSION, the same file the Go code embeds. The version code is
// MAJOR*10000 + MINOR*100 + PATCH, so it rises with every release. A suffix such as -rc1 does not change it.
val appVersion = rootDir.resolve("../../version/VERSION").readText().trim()
val appVersionCode = Regex("""^(\d+)\.(\d+)\.(\d+)""").find(appVersion)
    ?.destructured
    ?.let { (major, minor, patch) -> major.toInt() * 10000 + minor.toInt() * 100 + patch.toInt() }
    ?: error("version/VERSION holds \"$appVersion\", not MAJOR.MINOR.PATCH")

// A signing setting, under the names of ports/android: from the environment, which is how CI provides it, else
// from a Gradle property such as one in ~/.gradle/gradle.properties, else from local.properties beside gradlew.
// An empty one counts as none: a workflow passes a secret that nobody set as an empty text.
val localProperties = Properties().apply {
    rootDir.resolve("local.properties").takeIf { it.exists() }?.reader()?.use { load(it) }
}
fun signing(name: String): String? =
    (System.getenv(name) ?: findProperty(name) as String? ?: localProperties.getProperty(name))
        ?.takeIf { it.isNotEmpty() }
val releaseKeystore = signing("CK_KEYSTORE_FILE")

android {
    namespace = "com.rrgmc.ckkaraoke"
    compileSdk = 37
    ndkVersion = "28.2.13676358"

    defaultConfig {
        minSdk = 26
        targetSdk = 36
        versionCode = appVersionCode
        versionName = appVersion
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
        // The Go core is built for arm64 alone. A library from Maven brings more, and an app that holds one
        // processor for a part of its libraries installs there and then fails.
        ndk { abiFilters += "arm64-v8a" }
    }

    // Two apps from one source. Which one is fixed here, when it is built, so CK Queue Remote has no way to
    // reach the unit around the queue manager.
    flavorDimensions += "backend"
    productFlavors {
        create("unit") {
            dimension = "backend"
            applicationId = "com.rrgmc.ckkaraoke"
            manifestPlaceholders["appName"] = if (isTrial) "CK Native" else "CK Karaoke"
        }
        create("queue") {
            dimension = "backend"
            applicationId = "com.rrgmc.ckqueueremote"
            manifestPlaceholders["appName"] = if (isTrial) "CK Queue Native" else "CK Queue Remote"
        }
        // Not `.native`, which is a reserved word of Java and no part of a package name.
        if (isTrial) configureEach { applicationIdSuffix = ".trial" }
    }

    signingConfigs {
        if (releaseKeystore != null) {
            create("release") {
                storeFile = file(releaseKeystore)
                storePassword = signing("CK_KEYSTORE_PASSWORD")
                keyAlias = signing("CK_KEY_ALIAS")
                keyPassword = signing("CK_KEY_PASSWORD")
            }
        }
    }

    buildTypes {
        // `-Pshrink` gives a debug build R8 with the release's rules. What R8 removes by mistake fails on a
        // device alone.
        debug {
            isMinifyEnabled = hasProperty("shrink")
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
        }
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            // The release key when one is configured, and else the debug key. Android refuses an update that
            // another key signed, and uninstalling the app deletes the favorites.
            signingConfig = signingConfigs.getByName(if (releaseKeystore != null) "release" else "debug")
        }
    }

    buildFeatures { compose = true }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    lint {
        warningsAsErrors = true
        disable += setOf(
            // The versions are pinned on purpose.
            "OldTargetApi", "GradleDependency", "AndroidGradlePluginVersion", "NewerVersionAvailable",
            // A phone and a tablet, whose processors are ARM.
            "ChromeOsAbiSupport",
        )
    }
}

kotlin {
    compilerOptions {
        jvmTarget = JvmTarget.JVM_17
        allWarningsAsErrors = true
    }
}

dependencies {
    implementation(platform(libs.compose.bom))
    implementation(libs.activity.compose)
    implementation(libs.compose.material3)
    implementation(libs.coroutines.android)

    // The gallery and the previews.
    debugImplementation(libs.compose.tooling)
    debugImplementation(libs.compose.tooling.preview)
    debugImplementation(libs.compose.test.manifest)

    testImplementation(libs.junit)

    androidTestImplementation(platform(libs.compose.bom))
    androidTestImplementation(libs.androidx.espresso)
    androidTestImplementation(libs.androidx.junit)
    androidTestImplementation(libs.androidx.runner)
    androidTestImplementation(libs.compose.test.accessibility)
    androidTestImplementation(libs.compose.test.junit4)
}
