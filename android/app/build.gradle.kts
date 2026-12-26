import java.util.Properties

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
}

// The lab the app talks to. Override for local work:
//   ./gradlew :app:assembleDebug -PapiBase=http://127.0.0.1:9090
val apiBase = (project.findProperty("apiBase") as String?) ?: "https://leakyledger-lab.fly.dev"

// Release signing. The key never lives in the repo: CI passes it through
// environment variables (from repository secrets), a developer machine through
// android/keystore.properties (gitignored). With neither, the release build is
// signed with the local debug key so anyone can still build from source.
val keystoreProps = Properties().apply {
    val f = rootProject.file("keystore.properties")
    if (f.exists()) f.inputStream().use { load(it) }
}
fun signing(name: String): String? = System.getenv(name)?.takeIf { it.isNotBlank() } ?: keystoreProps.getProperty(name)
val labKeystore = signing("LL_KEYSTORE_FILE")

android {
    namespace = "com.leakyledger.client"
    compileSdk = 35

    defaultConfig {
        applicationId = "com.leakyledger.client"
        minSdk = 28
        targetSdk = 35
        versionCode = 2
        versionName = "0.2.0"

        // VULN: the API base and a shared "app key" are baked into the build, so
        // they are trivially recovered from the APK with jadx/strings. The key
        // opens /api/partner/config (the "Baked In" challenge).
        buildConfigField("String", "API_BASE", "\"$apiBase\"")
        buildConfigField("String", "APP_KEY", "\"ll_live_7f3ac91b2e8d4a60\"")
    }

    signingConfigs {
        if (labKeystore != null) {
            create("lab") {
                storeFile = file(labKeystore)
                storePassword = signing("LL_KEYSTORE_PASSWORD")
                keyAlias = signing("LL_KEY_ALIAS")
                keyPassword = signing("LL_KEY_PASSWORD")
            }
        }
    }

    buildTypes {
        release {
            // Shrunk and optimised like a real store build (small, fast), but not
            // obfuscated: this is a lab, the code is meant to be read in jadx.
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            signingConfig = signingConfigs.getByName(if (labKeystore != null) "lab" else "debug")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }
    kotlinOptions { jvmTarget = "11" }
    buildFeatures {
        compose = true
        buildConfig = true
    }
}

dependencies {
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.6")
    implementation("androidx.lifecycle:lifecycle-viewmodel-ktx:2.8.6")
    implementation("androidx.activity:activity-compose:1.9.3")
    implementation(platform("androidx.compose:compose-bom:2024.10.01"))
    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.ui:ui-graphics")
    implementation("androidx.compose.ui:ui-tooling-preview")
    implementation("androidx.compose.foundation:foundation")
    implementation("androidx.compose.animation:animation")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-core")
    debugImplementation("androidx.compose.ui:ui-tooling")
}
