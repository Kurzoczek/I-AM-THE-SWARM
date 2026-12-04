import java.util.Properties

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

// Podpis wydania: plik keystore.properties (lokalnie) albo zmienne środowiskowe (GitHub Actions).
// Bez nich wydanie jest podpisywane kluczem debug – działa, ale aktualizacje z innego komputera
// wymagają odinstalowania poprzedniej wersji.
val ksProps = Properties().apply {
    val f = rootProject.file("keystore.properties")
    if (f.exists()) f.inputStream().use { load(it) }
}
fun ks(name: String, env: String): String? = ksProps.getProperty(name) ?: System.getenv(env)

android {
    namespace = "pl.iamtheswarm.app"
    compileSdk = 35

    defaultConfig {
        applicationId = "pl.iamtheswarm.app"
        minSdk = 29          // Android 10+ (WifiLock niskich opóźnień, stan termiczny)
        targetSdk = 35
        versionCode = (System.getenv("SWARM_VERSION_CODE") ?: "2").toInt()
        versionName = System.getenv("SWARM_VERSION_NAME") ?: "0.7.0"
    }

    // osobne APK dla każdej architektury procesora + jedno uniwersalne (wszystkie naraz)
    splits {
        abi {
            isEnable = true
            reset()
            include("arm64-v8a", "armeabi-v7a", "x86_64", "x86")
            isUniversalApk = true
        }
    }

    signingConfigs {
        val store = ks("storeFile", "SWARM_KEYSTORE_FILE")
        if (store != null && file(store).exists()) {
            create("release") {
                storeFile = file(store)
                storePassword = ks("storePassword", "SWARM_KEYSTORE_PASSWORD")
                keyAlias = ks("keyAlias", "SWARM_KEY_ALIAS")
                keyPassword = ks("keyPassword", "SWARM_KEY_PASSWORD")
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            signingConfig = signingConfigs.findByName("release") ?: signingConfigs.getByName("debug")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }

    // Programy (rdzeń roju, llama-server, rpc-server) są pakowane jako lib*.so,
    // a Android rozpakowuje je do katalogu z prawem uruchamiania.
    packaging {
        jniLibs {
            useLegacyPackaging = true
            keepDebugSymbols += listOf("**/*.so")
        }
    }

    lint {
        checkReleaseBuilds = false
        abortOnError = false
    }
}

dependencies {
    // skaner kodów QR z Usług Google Play (bez uprawnienia do aparatu, gotowy ekran skanowania)
    implementation("com.google.android.gms:play-services-code-scanner:16.1.0")
}

// Rdzeń musi istnieć przed budowaniem (GitHub Actions kompiluje go automatycznie).
tasks.register("checkNativeBinaries") {
    doLast {
        val f = file("src/main/jniLibs/arm64-v8a/libswarm.so")
        if (!f.exists()) {
            throw GradleException(
                "Brak rdzenia roju: android/app/src/main/jniLibs/arm64-v8a/libswarm.so\n" +
                "Zbuduj go poleceniem (w katalogu core): GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -o ../android/app/src/main/jniLibs/arm64-v8a/libswarm.so .\n" +
                "albo użyj GitHub Actions (zakładka Actions → Zbuduj wszystko)."
            )
        }
        for (abi in listOf("armeabi-v7a", "x86_64", "x86")) {
            if (!file("src/main/jniLibs/$abi/libswarm.so").exists()) {
                logger.warn("UWAGA: brak rdzenia dla $abi – APK tej architektury nie uruchomi roju.")
            }
        }
        if (!file("src/main/jniLibs/arm64-v8a/libllama_server.so").exists()) {
            logger.warn("UWAGA: brak wbudowanego llama-server – aplikacja zadziała, ale telefon będzie mógł liczyć tylko przez zewnętrzne serwery. Uruchom scripts/build-llama-android.sh.")
        }
    }
}
tasks.named("preBuild") { dependsOn("checkNativeBinaries") }
