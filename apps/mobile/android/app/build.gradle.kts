import java.io.FileInputStream
import java.util.Properties

plugins {
    id("com.android.application")
    // The Flutter Gradle Plugin must be applied after the Android and Kotlin Gradle plugins.
    id("dev.flutter.flutter-gradle-plugin")
}

// The release key, when there is one (ADR-0050). android/key.properties names
// the keystore and its passwords; both stay off git (android/.gitignore). The
// shape is Flutter's own, from docs.flutter.dev/deployment/android, read
// 2026-12-12: storePassword, keyPassword, keyAlias, storeFile.
val keystoreProperties = Properties()
val keystorePropertiesFile = rootProject.file("key.properties")
if (keystorePropertiesFile.exists()) {
    keystoreProperties.load(FileInputStream(keystorePropertiesFile))
}

android {
    // One identity across both platforms: this matches CFBundleIdentifier in
    // ios/Runner/Info.plist and PRODUCT_BUNDLE_IDENTIFIER in the Xcode
    // project. The generated default was com.evomem.evomem_mobile, which
    // would have shipped two different identities for the same app.
    namespace = "com.evomem.mobile"
    compileSdk = flutter.compileSdkVersion
    ndkVersion = flutter.ndkVersion

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    defaultConfig {
        applicationId = "com.evomem.mobile"

        // Pinned, not inherited from flutter.minSdkVersion. Two plugins in
        // this build set minSdk 24 in their own android/build.gradle, read
        // from the pub cache on 2026-10-10: record_android 2.2.0 (line 39)
        // and flutter_secure_storage 11.2.0 (line 30). Gradle refuses a
        // library floor above the application's, so a lower number here is
        // not a warning, it is a build failure.
        //
        // flutter.minSdkVersion happens to be 24 today. Inheriting it would
        // mean a Flutter upgrade that lowered the default silently broke the
        // build instead of changing a number somebody chose.
        minSdk = 24
        targetSdk = flutter.targetSdkVersion
        // Uses the version code from pubspec.yaml. When using split APKs, 1000 * ABI_VERSION
        // is added automatically by Flutter. (https://developer.android.com/studio/build/configure-apk-splits#configure-APK-versions)
        versionCode = flutter.versionCode
        versionName = flutter.versionName
    }

    signingConfigs {
        create("release") {
            keyAlias = keystoreProperties.getProperty("keyAlias")
            keyPassword = keystoreProperties.getProperty("keyPassword")
            storeFile = keystoreProperties.getProperty("storeFile")?.let { file(it) }
            storePassword = keystoreProperties.getProperty("storePassword")
        }
    }

    buildTypes {
        release {
            // The user's own key when key.properties exists. Without one, the
            // debug key, so a clone with no key and CI still build a release
            // and `flutter run --release` works. A debug-signed APK installs,
            // but an update signed with the real key will not install over it:
            // Android refuses a different signer (ADR-0050).
            signingConfig =
                if (keystorePropertiesFile.exists()) signingConfigs.getByName("release")
                else signingConfigs.getByName("debug")
        }
    }
}

kotlin {
    compilerOptions {
        jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17
    }
}

flutter {
    source = "../.."
}
