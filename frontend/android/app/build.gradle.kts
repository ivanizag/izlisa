import java.io.File

plugins {
    id("com.android.application")
}

val oldestAndroid = 30

// The version is that of the release, as -PreleaseVersion=0.6.0. Android updates
// an application only to a higher code. What is built by hand has none.
val releaseVersion = providers.gradleProperty("releaseVersion").orNull
val releaseCode = releaseVersion?.let { version ->
    val parts = version.split(".").map { it.toIntOrNull() ?: -1 }
    require(parts.size == 3 && parts.all { it in 0..99 }) { "$version is not a version as 0.6.0" }
    parts[0] * 10000 + parts[1] * 100 + parts[2]
}

// The key the releases are signed with is never here, but told by the
// environment: without it a release is built unsigned
val keystore: String? = System.getenv("IZLISA_KEYSTORE")

android {
    namespace = "org.izaguirre.izlisa"
    compileSdk = 36
    buildToolsVersion = "36.0.0"
    ndkVersion = "29.0.14206865"

    defaultConfig {
        applicationId = "org.izaguirre.izlisa"
        minSdk = oldestAndroid
        targetSdk = 36
        versionCode = releaseCode ?: 1
        versionName = releaseVersion ?: "in development"
    }

    if (keystore != null) {
        val password = System.getenv("IZLISA_KEYSTORE_PASSWORD")
        signingConfigs.create("release") {
            storeFile = File(keystore)
            storePassword = password
            keyAlias = "izlisa"
            keyPassword = password
        }
        buildTypes.getByName("release").signingConfig = signingConfigs.getByName("release")
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

/*
The machine is the Go of izlisa, which go.mod takes from this same checkout.
gomobile, at the version go.mod pins, turns the packages bridge and about into a
library for Android with the Java classes to call it, and the application takes
that as any other.
*/
val izlisa = rootDir.resolve("../..")
val goTools = layout.buildDirectory.dir("go/bin")
val goLibrary = layout.buildDirectory.file("go/izlisa.aar")

val buildGoTools = tasks.register<Exec>("buildGoTools") {
    description = "Builds gomobile and gobind"
    workingDir = rootDir
    inputs.files(rootDir.resolve("go.mod"), rootDir.resolve("go.sum"))
    outputs.dir(goTools)
    commandLine(
        "go", "build", "-o", goTools.get().asFile.path + File.separator,
        "golang.org/x/mobile/cmd/gomobile", "golang.org/x/mobile/cmd/gobind",
    )
}

val bindGo = tasks.register<Exec>("bindGo") {
    description = "Builds the emulator as an Android library"
    dependsOn(buildGoTools)
    workingDir = rootDir
    inputs.files(rootDir.resolve("go.mod"), rootDir.resolve("go.sum"))
    inputs.files(fileTree(rootDir.resolve("about")) {
        include("*.go", "*.json")
    })
    inputs.files(fileTree(izlisa) {
        include(
            "*.go", "audio/*.go", "component/*.go", "imagewriter/*.go", "go.mod", "go.sum",
            "frontend/shared/bridge/*.go", "frontend/shared/hand/*.go", "frontend/shared/lisalayout/*.go", "frontend/shared/typist/*.go",
        )
        exclude("**/*_test.go")
    })
    outputs.file(goLibrary)

    val sdk = androidComponents.sdkComponents
    environment("ANDROID_HOME", sdk.sdkDirectory.get().asFile.path)
    environment("ANDROID_NDK_HOME", sdk.ndkDirectory.get().asFile.path)
    // gomobile looks for gobind, and for the javac of the JDK Gradle runs on
    environment(
        "PATH",
        listOf(
            goTools.get().asFile.path,
            File(System.getProperty("java.home"), "bin").path,
            System.getenv("PATH"),
        ).joinToString(File.pathSeparator),
    )
    commandLine(
        goTools.get().asFile.resolve("gomobile").path, "bind",
        "-target=android/arm64,android/amd64", "-androidapi=$oldestAndroid",
        "-javapkg=org.izaguirre.izlisa", "-trimpath", "-ldflags=-s -w",
        "-o", goLibrary.get().asFile.path,
        "github.com/ivanizag/izlisa/frontend/shared/bridge",
        "github.com/ivanizag/izlisa/frontend/android/about",
    )
}

dependencies {
    implementation(files(goLibrary).builtBy(bindGo))
}
