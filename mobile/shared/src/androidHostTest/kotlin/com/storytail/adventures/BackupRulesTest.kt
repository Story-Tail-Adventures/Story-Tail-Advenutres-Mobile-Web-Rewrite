package com.storytail.adventures

import org.w3c.dom.Element
import java.io.File
import javax.xml.parsers.DocumentBuilderFactory
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertTrue

/**
 * The sign-in session and this phone's notification state stay on this phone: neither may go
 * into a cloud backup or a phone-to-phone transfer.
 *
 * The session's file name is supabase-kt's default store (`<applicationId>_preferences`), so it
 * is built here from the real application id. Renaming the app without updating the two rule
 * files fails this test. It reads androidApp's files because that module has no tests of its own.
 */
class BackupRulesTest {

    private val androidApp = File("../androidApp")

    private val private by lazy {
        val id = Regex("""applicationId = "([^"]+)"""")
            .find(androidApp.resolve("build.gradle.kts").readText())!!.groupValues[1]
        setOf("storytail.push.xml", "${id}_preferences.xml")
    }

    private fun root(name: String): Element = DocumentBuilderFactory.newInstance().newDocumentBuilder()
        .parse(androidApp.resolve("src/main/res/xml/$name")).documentElement

    private fun Element.excluded(): Set<String> = getElementsByTagName("exclude").let { list ->
        (0 until list.length).map { list.item(it) as Element }
            .filter { it.getAttribute("domain") == "sharedpref" }
            .map { it.getAttribute("path") }.toSet()
    }

    @Test
    fun `Android 11 and older back up neither file`() {
        assertEquals(private, root("backup_rules.xml").excluded())
    }

    @Test
    fun `Android 12 and newer neither back up nor transfer either file`() {
        val rules = root("data_extraction_rules.xml")
        for (section in listOf("cloud-backup", "device-transfer")) {
            assertEquals(private, (rules.getElementsByTagName(section).item(0) as Element).excluded(), section)
        }
    }

    @Test
    fun `the manifest points at both rule files`() {
        val manifest = androidApp.resolve("src/main/AndroidManifest.xml").readText()
        assertTrue("android:fullBackupContent=\"@xml/backup_rules\"" in manifest)
        assertTrue("android:dataExtractionRules=\"@xml/data_extraction_rules\"" in manifest)
    }
}
