import java.util.Properties
import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    alias(libs.plugins.kotlinMultiplatform)
    alias(libs.plugins.androidMultiplatformLibrary)
    alias(libs.plugins.composeMultiplatform)
    alias(libs.plugins.composeCompiler)
    alias(libs.plugins.kotlinSerialization)
}

kotlin {
    listOf(
        iosArm64(),
        iosSimulatorArm64()
    ).forEach { iosTarget ->
        iosTarget.binaries.framework {
            baseName = "Shared"
            isStatic = true
        }
    }

    androidLibrary {
       namespace = "com.storytail.adventures.shared"
       compileSdk = libs.versions.android.compileSdk.get().toInt()
       minSdk = libs.versions.android.minSdk.get().toInt()

       compilerOptions {
           jvmTarget = JvmTarget.JVM_11
       }
       androidResources {
           enable = true
       }
       withHostTest {
           isIncludeAndroidResources = true
       }
    }

    sourceSets {
        androidMain.dependencies {
            implementation(libs.compose.uiToolingPreview)
            implementation(libs.ktor.client.okhttp)
            // For BackHandler, behind the PlatformBackHandler expect/actual — Android has
            // a system back gesture to honour and iOS does not.
            implementation(libs.androidx.activity.compose)
        }
        commonMain.dependencies {
            implementation(libs.compose.runtime)
            implementation(libs.compose.foundation)
            implementation(libs.compose.material3)
            implementation(libs.compose.ui)
            implementation(libs.compose.components.resources)
            implementation(libs.compose.uiToolingPreview)
            implementation(libs.androidx.lifecycle.viewmodelCompose)
            implementation(libs.androidx.lifecycle.runtimeCompose)

            implementation(libs.kotlinx.coroutines.core)
            implementation(libs.kotlinx.serialization.json)
            implementation(libs.kotlinx.datetime)

            // supabase-kt brings Ktor in as its transport; the BOM aligns the versions.
            implementation(project.dependencies.platform(libs.supabase.bom))
            implementation(libs.supabase.auth)
            implementation(libs.supabase.postgrest)
            implementation(libs.supabase.functions)
        }
        iosMain.dependencies {
            implementation(libs.ktor.client.darwin)
        }
        commonTest.dependencies {
            implementation(libs.kotlin.test)
            implementation(libs.kotlinx.coroutines.test)
            implementation(libs.turbine)
        }
    }
}

// Pin the generated resources package. Without this it is derived from
// rootProject.name and you end up importing `story_tailadventuresmobile.shared.
// generated.resources.Res` in every file that touches a font or drawable.
compose.resources {
    publicResClass = true
    packageOfResClass = "com.storytail.adventures.shared.resources"
    generateResClass = auto
}

dependencies {
    androidRuntimeClasspath(libs.compose.uiTooling)
}

// ─────────────────────────────────────────────────────────────────────────────
// Generated Supabase config.
//
// SUPABASE_URL and SUPABASE_ANON_KEY must reach Kotlin without being committed, so
// they are read from mobile/local.properties (already gitignored) and written into a
// generated source file. See mobile/local.properties.example.
//
// This is BuildKonfig's job, but a 20-line task avoids adding a plugin for three strings.
//
// Note for emulator work: the Android emulator reaches the host loopback at
// 10.0.2.2, NOT 127.0.0.1 — so the dev URL is http://10.0.2.2:54321.
// ─────────────────────────────────────────────────────────────────────────────
val generatedConfigDir = layout.buildDirectory.dir("generated/storytail/commonMain/kotlin")

val generateSupabaseConfig by tasks.registering {
    val outputDir = generatedConfigDir
    val localProps = rootProject.file("local.properties")

    // Read at configuration time so the configuration cache invalidates on change.
    val props = Properties().apply {
        if (localProps.exists()) localProps.inputStream().use { load(it) }
    }
    val url = props.getProperty("supabase.url", "")
    val anonKey = props.getProperty("supabase.anonKey", "")
    // Where the Functions plugin sends /functions/v1/{name}: the Go service. Unset or blank
    // means the Supabase URL, which is for local debug builds only. A release build refuses it
    // (checkReleaseSupabaseConfig, below).
    val functionsUrl = props.getProperty("supabase.functionsUrl", "").ifBlank { url }

    inputs.property("supabaseUrl", url)
    inputs.property("supabaseAnonKey", anonKey)
    inputs.property("supabaseFunctionsUrl", functionsUrl)
    outputs.dir(outputDir)

    doLast {
        val dir = outputDir.get().asFile.resolve("com/storytail/adventures/config")
        dir.mkdirs()
        dir.resolve("SupabaseConfig.kt").writeText(
            """
            |// GENERATED — do not edit. See the generateSupabaseConfig task in shared/build.gradle.kts.
            |package com.storytail.adventures.config
            |
            |object SupabaseConfig {
            |    // Deliberately NOT `const val`. Kotlin inlines const values into every call
            |    // site, so a consumer compiled while local.properties was still empty keeps
            |    // the empty string baked in even after this file is regenerated — the app
            |    // then reports "not configured" while the correct key sits in the APK.
            |    // A plain `val` is read from the object at runtime, so regenerating is enough.
            |    val URL: String = "$url"
            |    val ANON_KEY: String = "$anonKey"
            |
            |    // Base URL for Edge Function calls (the Functions plugin adds /functions/v1).
            |    // Equals URL unless local.properties sets supabase.functionsUrl.
            |    val FUNCTIONS_URL: String = "$functionsUrl"
            |
            |    /** False until local.properties carries both values. */
            |    val isConfigured: Boolean get() = URL.isNotBlank() && ANON_KEY.isNotBlank()
            |}
            |
            """.trimMargin()
        )
    }
}

// Generated API payload types from contracts/openapi.yaml, emitted by
// contracts/scripts/generate-kotlin.mjs. The output is COMMITTED, so a mobile build never
// needs Node — but `npm run generate -w contracts` has to be re-run when the contract
// changes, and the "Contracts codegen is current" CI job diffs it to make sure it was.
//
// It lives outside mobile/ on purpose: the contract is shared with web/, and
// .claude/hooks/stack-boundary-guard.py sanctions contracts/kotlin/ as the one place
// Kotlin may exist outside this tree.
val contractsKotlinDir = rootProject.file("../contracts/kotlin")

kotlin.sourceSets.commonMain {
    kotlin.srcDir(generatedConfigDir)
    kotlin.srcDir(contractsKotlinDir)
}

tasks.matching { it.name.startsWith("compile") }
    .configureEach { dependsOn(generateSupabaseConfig) }

/**
 * Stops a release build that has no Go service address, or is otherwise set up for the local
 * stack. A debug build never runs this, so a blank supabase.functionsUrl still works there.
 *
 * Names what is wrong and never prints a value: build logs get shared.
 */
abstract class CheckReleaseSupabaseConfig : DefaultTask() {
    @get:Input abstract val supabaseUrl: Property<String>
    @get:Input abstract val functionsUrl: Property<String>
    @get:Input abstract val hasAnonKey: Property<Boolean>

    @TaskAction
    fun check() {
        val url = supabaseUrl.get().trim().trimEnd('/')
        val functions = functionsUrl.get().trim().trimEnd('/')
        val problems = buildList {
            if (!url.startsWith("https://")) add("supabase.url must be the https:// address of the live Supabase project.")
            if (!hasAnonKey.get()) add("supabase.anonKey is missing.")
            when {
                functions.isEmpty() -> add("supabase.functionsUrl is missing. Set it to the https:// address of the Go service.")
                !functions.startsWith("https://") -> add("supabase.functionsUrl must start with https://.")
                functions.equals(url, ignoreCase = true) ->
                    add("supabase.functionsUrl is the Supabase address. Set it to the https:// address of the Go service.")
            }
        }
        if (problems.isNotEmpty()) {
            throw GradleException(
                "This release build is not set up. Fix these in mobile/local.properties " +
                    "(see mobile/local.properties.example):\n" + problems.joinToString("\n") { "  - $it" },
            )
        }
    }
}

val checkReleaseSupabaseConfig by tasks.registering(CheckReleaseSupabaseConfig::class) {
    description = "Fails a release build whose local.properties is not set up for production."
    val props = Properties().apply {
        rootProject.file("local.properties").takeIf { it.exists() }?.inputStream()?.use { load(it) }
    }
    supabaseUrl.set(props.getProperty("supabase.url", ""))
    functionsUrl.set(props.getProperty("supabase.functionsUrl", ""))
    hasAnonKey.set(props.getProperty("supabase.anonKey", "").isNotBlank())
}

// Android reaches it from androidApp's preReleaseBuild; an iOS release framework from here.
tasks.matching { it.name.startsWith("linkRelease") }
    .configureEach { dependsOn(checkReleaseSupabaseConfig) }

// BackupRulesTest reads these, so a change to one has to re-run it.
tasks.matching { it.name == "testAndroidHostTest" }.configureEach {
    inputs.files(
        "../androidApp/build.gradle.kts",
        "../androidApp/src/main/AndroidManifest.xml",
        "../androidApp/src/main/res/xml/backup_rules.xml",
        "../androidApp/src/main/res/xml/data_extraction_rules.xml",
    ).withPathSensitivity(PathSensitivity.RELATIVE)
}

