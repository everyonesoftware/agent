package com.everyonesoftware.daemon

import java.io.File
import java.nio.file.Files
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.*
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.*
import org.junit.Test

class UpdateClientTest {
 private fun manifest(code: Int, apkName: String = "Daemon-android.apk") = json("schemaVersion" to 1, "platform" to "android", "versionName" to "0.1.$code", "versionCode" to code, "commit" to "a".repeat(40), "apk" to json("name" to apkName, "size" to 3, "sha256" to "b".repeat(64)), "signingCertificateSha256" to "c".repeat(64))
 private fun release(code: Int, vararg names: String, repository: String = "everyonesoftware/daemon") = json("tag_name" to "v0.1.$code", "published_at" to "2026-11-19T00:00:00Z", "draft" to false, "prerelease" to false, "assets" to JsonArray((names.toList().ifEmpty { listOf("Daemon-android.apk", "daemon-android-release.json") }).map { name -> json("name" to name, "size" to if(name.endsWith(".apk")) 3 else 500, "browser_download_url" to "https://github.com/$repository/releases/download/v0.1.$code/$name") }))
 @Test fun daemonDiscoveryIgnoresNewerWindowsAndLegacyAgentReleases() = runBlocking {
  MockWebServer().use { server ->
   server.enqueue(MockResponse().setBody(JsonArray(listOf(release(103,"Agent-android.apk","agent-android-release.json"),release(102,"DaemonWindows-0.1.102-win-x64-Setup.exe"),release(101),release(99))).toString()))
   server.enqueue(MockResponse().setBody(manifest(101).toString()))
   val offer = UpdateClient(server.url("/")).latest(100)!!
   assertEquals(101,offer.code); assertEquals("a".repeat(40),offer.commit)
   assertEquals("https://github.com/everyonesoftware/daemon/releases/download/v0.1.101/Daemon-android.apk",offer.url)
   assertEquals("/repos/everyonesoftware/daemon/releases?per_page=100&page=1",server.takeRequest().path)
   val metadataRequest=server.takeRequest()
   assertEquals("/everyonesoftware/daemon/releases/download/v0.1.101/daemon-android-release.json",metadataRequest.path)
   assertNull(metadataRequest.getHeader("Cookie"))
  }
 }
 @Test fun daemonDiscoveryRejectsAssetsPointingAtLegacyRepository() = runBlocking {
  MockWebServer().use { server ->
   server.enqueue(MockResponse().setBody(JsonArray(listOf(release(101,repository="everyonesoftware/agent"))).toString()))
   try { UpdateClient(server.url("/")).latest(100); fail("accepted assets in the legacy repository") } catch (_: IllegalArgumentException) {}
   assertEquals(1,server.requestCount)
  }
 }
 @Test fun highestInvalidManifestNeverFallsBack() = runBlocking {
  MockWebServer().use { server ->
   server.enqueue(MockResponse().setBody(JsonArray(listOf(release(101),release(102))).toString()))
   server.enqueue(MockResponse().setBody(manifest(101).toString()))
   try { UpdateClient(server.url("/")).latest(100); fail("accepted mismatched highest candidate") } catch (_: IllegalArgumentException) {}
   assertEquals(2,server.requestCount)
  }
 }
 @Test fun failedFileClaimNeverDeletesAnotherDownload() = runBlocking {
  val directory = Files.createTempDirectory("agent-update-test").toFile()
  try {
   val target = File(directory,"update.apk").apply { writeText("replacement") }
   val offer = UpdateOffer(101,"0.1.101","a".repeat(40),3,sha256("new".toByteArray()),"b".repeat(64),"https://github.com/everyonesoftware/daemon/releases/download/v0.1.101/Daemon-android.apk")
   try { UpdateClient().download(offer,target) {}; fail("accepted an occupied target") } catch (_: IllegalArgumentException) {}
   assertTrue("A failed file claim must not delete another attempt's file",target.exists())
   assertEquals("replacement",target.readText())
  } finally { directory.deleteRecursively() }
 }
 @Test fun manifestRejectsStringNumbersAndNonCanonicalIdentity() {
  val invalid = listOf(JsonObject(manifest(101)+("versionCode" to JsonPrimitive("101"))), JsonObject(manifest(101)+("platform" to JsonPrimitive("windows"))), JsonObject(manifest(101)+("commit" to JsonPrimitive("main"))))
  invalid.forEach { value -> assertThrows(IllegalArgumentException::class.java) { parseReleaseManifest(value,101,"url",3) } }
 }
 @Test fun daemonManifestRejectsLegacyApkName() {
  assertThrows(IllegalArgumentException::class.java) { parseReleaseManifest(manifest(101,"Agent-android.apk"),101,"url",3) }
 }
}
