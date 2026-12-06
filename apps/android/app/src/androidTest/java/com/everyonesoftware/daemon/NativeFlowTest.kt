package com.everyonesoftware.daemon

import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import okhttp3.mockwebserver.*
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import java.net.InetAddress

class NativeFlowTest {
 private fun submitLogin(controller: AgentController, timeoutMillis: Long) {
  val view = compose.activity.window.decorView
  compose.runOnUiThread {
   WindowInsetsControllerCompat(compose.activity.window, view).hide(WindowInsetsCompat.Type.ime())
  }
  compose.waitUntil(timeoutMillis) {
   ViewCompat.getRootWindowInsets(view)?.isVisible(WindowInsetsCompat.Type.ime()) == false
  }
  compose.onNodeWithTag("login").performScrollTo().assertIsDisplayed().assertIsEnabled().performClick()
  try {
   compose.waitUntil(timeoutMillis) { compose.onAllNodesWithTag("composer").fetchSemanticsNodes().isNotEmpty() }
  } catch (e: ComposeTimeoutException) {
   throw AssertionError("Login did not open chat: ${controller.state.value.error}", e)
  }
 }
 @Test fun productionRouterChatAndSessionRestore() {
  val args=androidx.test.platform.app.InstrumentationRegistry.getArguments()
  val endpoint=requireNotNull(args.getString("agentFixture")) { "Pass -e agentFixture with the opt-in real-router fixture URL" }
  val store=SecureSessionStore(compose.activity)
  store.write(null)
  val controller=AgentController(store,CoroutineScope(SupervisorJob()+Dispatchers.Main.immediate))
  compose.runOnUiThread { compose.activity.setContent { DaemonTheme { AgentApp(controller) } } }
  compose.onNodeWithText("Create a Daemon account").performScrollTo().performClick()
  compose.onNodeWithTag("server").performTextInput(endpoint)
  compose.onNodeWithTag("username").performTextInput("android-${System.currentTimeMillis()}")
  compose.onNodeWithTag("password").performTextInput("native-fixture-password")
  submitLogin(controller, 30000)
  compose.waitUntil(30000) { compose.onAllNodes(hasTestTag("composer") and isEnabled()).fetchSemanticsNodes().isNotEmpty() }
  compose.onNodeWithTag("composer").performTextInput("Native Android real-router acceptance")
  compose.onNodeWithTag("send").performClick()
  compose.waitUntil(30000) { compose.onAllNodesWithText("Native acceptance fixture reply. This response traversed the real Agent server and local test provider.").fetchSemanticsNodes().isNotEmpty() }
  assertNotNull(store.read())
  controller.close()
  val restored=AgentController(store,CoroutineScope(SupervisorJob()+Dispatchers.Main.immediate))
  compose.runOnUiThread { compose.activity.setContent { DaemonTheme { AgentApp(restored) } } }
  compose.waitUntil(30000) { compose.onAllNodesWithTag("composer").fetchSemanticsNodes().isNotEmpty() }
  compose.onNodeWithContentDescription("Conversations").performClick()
  compose.waitUntil(30000) { compose.onAllNodesWithText("Native Android real-router acceptance").fetchSemanticsNodes().isNotEmpty() }
  compose.onNodeWithText("Native Android real-router acceptance").assertExists()
  restored.close()
 }
 @get:Rule val compose = createAndroidComposeRule<ComponentActivity>()
 @Test fun productionRouterSearchPermissionCanBeGrantedAndRevoked() {
  val args=androidx.test.platform.app.InstrumentationRegistry.getArguments()
  val endpoint=requireNotNull(args.getString("agentFixture")) { "Pass -e agentFixture with the opt-in real-router fixture URL" }
  val controller=AgentController(MemorySessionStore(),CoroutineScope(SupervisorJob()+Dispatchers.Main.immediate))
  val prompt="Native Android permission search acceptance"
  val reply="Native acceptance fixture reply. This response traversed the real Agent server and local test provider."
  fun idle() { compose.waitUntil(30000) { !controller.state.value.busy } }
  fun awaitSearch() {
   compose.waitUntil(30000) { controller.state.value.pendingResearch!=null || !controller.state.value.busy }
   assertEquals(controller.state.value.error,"native fixture public search",controller.state.value.pendingResearch?.query)
   compose.onNodeWithText("native fixture public search").assertIsDisplayed()
  }
  try {
   compose.runOnUiThread {
    compose.activity.setContent { DaemonTheme { AgentApp(controller) } }
    controller.login(endpoint,"android-search-${System.currentTimeMillis()}","native-fixture-password",true)
   }
   idle()
   assertNotNull(controller.state.value.error,controller.state.value.user)
   compose.onNodeWithContentDescription("Settings").performClick()
   idle()
   val settings=compose.onNodeWithTag("settings-scroll")
   settings.performScrollToNode(hasText("Brave Search API key"))
   compose.onNodeWithText("Brave Search API key").performTextInput("synthetic-native-android-permissions")
   settings.performScrollToNode(hasText("Verify and save key"))
   compose.onNodeWithText("Verify and save key").performClick()
   idle()
   assertTrue(controller.state.value.error,controller.state.value.researchSettings?.flag("configured")==true)
   compose.onNodeWithContentDescription("Back to chat").performClick()
   compose.onNodeWithText("Request web research").assertDoesNotExist()
   compose.onNodeWithTag("composer").performTextInput(prompt)
   compose.onNodeWithTag("send").performClick()
   awaitSearch()
   compose.onNodeWithContentDescription("Choose approval duration").performClick()
   compose.onNodeWithText("Allow session").performClick()
   compose.onNodeWithText("Allow session").performClick()
   idle()
   compose.onNodeWithText(reply).assertIsDisplayed()
   compose.onNodeWithText("Request web research").assertDoesNotExist()
   compose.onNodeWithTag("composer").performTextInput("An ordinary follow-up with a saved search grant")
   compose.onNodeWithTag("send").performClick()
   idle()
   assertEquals(4,controller.state.value.messages.size)
   compose.onNodeWithText("Search the public web?").assertDoesNotExist()
   val ordinary=controller.state.value.messages.last()
   assertEquals(reply,ordinary.text("content"))
   compose.runOnUiThread { controller.inspectRun(ordinary.text("run_id")) }
   idle()
   val run=controller.state.value.run!!.obj("run")
   assertEquals(ordinary.text("run_id"),run.text("id"))
   val research=run.obj("research")
   assertEquals("public_web_search",research.text("scope"))
   assertTrue(research.rows("tool_calls").isEmpty())
   compose.runOnUiThread { controller.navigate("chat") }
   compose.onNodeWithContentDescription("Settings").performClick()
   idle()
   val revoke=hasContentDescription("Revoke search permission for $prompt")
   settings.performScrollToNode(revoke)
   compose.onNode(revoke).performClick()
   idle()
   settings.performScrollToNode(hasText("No saved search permissions."))
   compose.onNodeWithText("No saved search permissions.").assertIsDisplayed()
   compose.onNodeWithContentDescription("Back to chat").performClick()
   compose.onNodeWithTag("composer").performTextInput("A follow-up search needs a new permission")
   compose.onNodeWithTag("send").performClick()
   awaitSearch()
   compose.onNodeWithText("Allow once").assertIsDisplayed()
   compose.onNodeWithText("Cancel").performClick()
   idle()
   compose.onNodeWithText("Search the public web?").assertDoesNotExist()
   assertEquals(4,controller.state.value.messages.size)
  } finally { compose.runOnUiThread { controller.close() } }
 }
 @Test fun loginChatHistoryAndApprovedSettingsReachRealTransport() {
  MockWebServer().use { server ->
   server.dispatcher = object: Dispatcher() { override fun dispatch(r: RecordedRequest): MockResponse {
    val body = when(r.requestUrl!!.encodedPath) {
     "/api/auth/login", "/api/auth/me" -> "{\"id\":\"u\",\"username\":\"fixture\"}"
     "/api/conversations" -> "{\"conversations\":[{\"id\":\"c\",\"title\":\"Saved chat\"}]}"
     "/api/conversations/c" -> "{\"messages\":[{\"role\":\"user\",\"content\":\"saved question\"},{\"role\":\"assistant\",\"content\":\"saved answer\",\"run_id\":\"run\"}]}"
     "/api/models" -> "{\"models\":[{\"id\":\"fixture-model\",\"name\":\"Fixture Model\"}]}"
     "/api/research/tasks" -> if(r.path=="/api/research/tasks?mode=auto") """{"task":null}""" else return MockResponse().setResponseCode(404)
     "/api/chat" -> "{\"reply\":\"Fixture reply\",\"conversation_id\":\"c\",\"run_id\":\"run\"}"
     "/api/auth/status" -> "{\"connected\":false,\"state\":\"disconnected\"}"
     "/api/auth/profiles" -> "{\"active_profile_id\":\"\",\"profiles\":[]}"
     "/api/research/settings" -> "{\"settings\":{\"revision\":\"r\",\"configured\":false,\"status\":\"not_configured\",\"budget\":{\"enabled\":false,\"maximum\":100,\"period\":\"month\",\"timezone\":\"UTC\",\"revision\":\"b\"}}}"
     "/api/research/permissions" -> "{\"grants\":[]}"
     "/api/memories" -> "{\"enabled\":true,\"entries\":[]}"
     else -> "{}"
    }
    return MockResponse().setHeader("Content-Type","application/json").setBody(body).apply { if(r.path == "/api/auth/login") setHeader("Set-Cookie","everyoneagent_session=fixture; Path=/; HttpOnly") }
   } }
   server.start(InetAddress.getByName("127.0.0.1"), 0)
   val controller = AgentController(MemorySessionStore(), CoroutineScope(SupervisorJob()+Dispatchers.Main.immediate))
   compose.runOnUiThread { compose.activity.setContent { DaemonTheme { AgentApp(controller) } } }
   compose.onNodeWithTag("server").performTextInput("http://127.0.0.1:${server.port}/")
   compose.onNodeWithTag("username").performTextInput("fixture")
   compose.onNodeWithTag("password").performTextInput("fixture-not-real-password")
   submitLogin(controller, 20000)
   compose.onNodeWithTag("composer").performTextInput("hello")
   compose.onNodeWithTag("send").performClick()
   compose.waitUntil(20000) { compose.onAllNodesWithText("Fixture reply").fetchSemanticsNodes().isNotEmpty() }
   compose.onNodeWithContentDescription("Conversations").performClick()
   compose.onNodeWithText("Saved chat").performClick()
   compose.waitUntil(20000) { compose.onAllNodesWithText("saved answer").fetchSemanticsNodes().isNotEmpty() }
   compose.onNodeWithContentDescription("Settings").performClick()
   listOf("Themes","Updates","Connection","ChatGPT Connection","Web Research","Permissions","Memory","Reset Password","Sign Out").forEach { section -> compose.onNodeWithTag("settings-scroll").performScrollToNode(hasText(section)); compose.onNodeWithText(section).assertExists() }
   assertTrue(server.requestCount >= 9)
   controller.close()
  }
 }
}
