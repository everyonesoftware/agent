package com.everyonesoftware.daemon

import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.drawable.AdaptiveIconDrawable
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.graphics.toPixelMap
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createEmptyComposeRule
import androidx.test.core.app.ActivityScenario
import androidx.test.platform.app.InstrumentationRegistry
import java.net.InetAddress
import java.util.concurrent.CopyOnWriteArrayList
import okhttp3.mockwebserver.*
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test

class DaemonThemeTest {
 @get:Rule val compose = createEmptyComposeRule()

 @OptIn(ExperimentalTestApi::class)
 @Test fun settingsSelectsAllSixIconsAndRestoresTheSavedThemeBeforeSignIn() {
  val context = InstrumentationRegistry.getInstrumentation().targetContext
  assertEquals("Daemon", context.applicationInfo.loadLabel(context.packageManager).toString())
  val preferences = context.getSharedPreferences("appearance", Context.MODE_PRIVATE)
  val previous = preferences.getString("theme", null)
  val store = SecureSessionStore(context)
  val themes = listOf(
   Triple("fox", "Red fox", "FoxLauncher"), Triple("marten", "Pine marten", "MartenLauncher"),
   Triple("hare", "Arctic hare", "HareLauncher"), Triple("snow-leopard", "Snow leopard", "SnowLeopardLauncher"),
   Triple("mottled-cat", "Mottled cat", "MottledCatLauncher"), Triple("barn-owl", "Barn owl", "BarnOwlLauncher"),
  )
  fun resetAliases() = themes.forEach { (_, _, alias) ->
   context.packageManager.setComponentEnabledSetting(ComponentName(context.packageName, "${context.packageName}.$alias"),
    PackageManager.COMPONENT_ENABLED_STATE_DEFAULT, PackageManager.DONT_KILL_APP)
  }
  fun launcherPixels(alias: String): List<Int> {
   val pm = context.packageManager
   val entry = pm.queryIntentActivities(Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_LAUNCHER)
    .setPackage(context.packageName), 0).single()
   assertEquals("${context.packageName}.$alias", entry.activityInfo.name)
   assertEquals("Daemon", entry.loadLabel(pm).toString())
   val icon = entry.loadIcon(pm)
   assertTrue(icon is AdaptiveIconDrawable)
   val bitmap = Bitmap.createBitmap(96, 96, Bitmap.Config.ARGB_8888)
   icon.setBounds(0, 0, 96, 96)
   icon.draw(Canvas(bitmap))
   return IntArray(96 * 96).also { bitmap.getPixels(it, 0, 96, 0, 0, 96, 96) }.toList()
  }
  fun headerPixels(): List<Int> {
   val pixels = compose.onNodeWithTag("daemon-header-icon").captureToImage().toPixelMap()
   return (0 until pixels.height).flatMap { y -> (0 until pixels.width).map { x -> pixels[x,y].toArgb() } }
  }
  store.write(null)
  preferences.edit().remove("theme").commit()
  resetAliases()
  try {
   MockWebServer().use { server ->
    val paths = CopyOnWriteArrayList<String>()
    server.dispatcher = object : Dispatcher() {
     override fun dispatch(request: RecordedRequest): MockResponse {
      val path = request.requestUrl!!.encodedPath
      paths.add(path)
      val body = when (path) {
       "/api/auth/me" -> """{"id":"test","username":"theme-fixture"}"""
       "/api/conversations" -> """{"conversations":[]}"""
       "/api/models" -> """{"models":[{"id":"test-model"}]}"""
       "/api/auth/logout" -> "{}"
       else -> "{}"
      }
      return MockResponse().setBody(body).setHeader("Content-Type", "application/json")
     }
    }
    server.start(InetAddress.getByName("127.0.0.1"), 0)
    // Use the normal session restore path; this test exercises Settings, not keyboard login.
    store.write(Session("http://127.0.0.1:${server.port}/", "synthetic-theme-fixture"))
    ActivityScenario.launch(MainActivity::class.java).use { scenario ->
     fun await(tag: String) = compose.waitUntil("$tag; fixture requests: $paths", 30_000) {
      compose.onAllNodesWithTag(tag).fetchSemanticsNodes().isNotEmpty()
     }
     await("composer")
     assertTrue("Theme test must restore the isolated session", "/api/auth/me" in paths)
     val foxLauncher = launcherPixels("FoxLauncher")
     compose.onNodeWithContentDescription("Settings").performClick()
     await("settings-scroll")
     lateinit var before: MainActivity
     scenario.onActivity { before = it }
     val iconPixels = mutableSetOf(foxLauncher)
     val headers = mutableSetOf(headerPixels())
     val backgrounds = mutableSetOf(compose.onNodeWithTag("daemon-header").captureToImage().toPixelMap()[0,0].toArgb())
     for ((id, label, alias) in themes.drop(1) + themes.first() + themes.last()) {
      compose.onNodeWithTag("choose-theme").performTouchInput { click() }
      val rows = compose.onNodeWithTag("theme-options")
      val option = compose.onNodeWithTag("theme-$id")
      rows.performScrollToNode(hasTestTag("theme-$id"))
      option.assertIsDisplayed().performTouchInput { click() }
      option.assertIsSelected()
      compose.onNodeWithText("Done").performClick()
      compose.onNodeWithTag("choose-theme").assert(hasText(label))
      assertEquals(id, preferences.getString("theme", null))
      iconPixels += launcherPixels(alias)
      headers += headerPixels()
      backgrounds += compose.onNodeWithTag("daemon-header").captureToImage().toPixelMap()[0,0].toArgb()
      scenario.onActivity { assertSame(before, it) }
     }
     assertEquals(6, iconPixels.size)
     assertEquals(6, headers.size)
     assertEquals(6, backgrounds.size)
     val settings = compose.onNodeWithTag("settings-scroll")
     settings.performScrollToNode(hasText("Sign out", ignoreCase = false))
     compose.onNodeWithText("Sign out").performClick()
     compose.onNodeWithText("Confirm sign out").performClick()
     await("login")
     compose.onNodeWithText("Daemon").assertIsDisplayed()
     assertEquals("barn-owl", preferences.getString("theme", null))
     resetAliases()
     assertEquals(foxLauncher, launcherPixels("FoxLauncher"))
     scenario.recreate()
     await("login")
     compose.waitForIdle()
     assertTrue(launcherPixels("BarnOwlLauncher") in iconPixels)
    }
   }
  } finally {
   preferences.edit().putString("theme", previous).commit()
   store.write(null)
   resetAliases()
  }
 }
}
