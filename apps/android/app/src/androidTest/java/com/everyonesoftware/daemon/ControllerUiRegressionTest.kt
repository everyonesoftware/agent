package com.everyonesoftware.daemon

import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import kotlinx.coroutines.*
import okhttp3.mockwebserver.*
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import java.io.Closeable
import java.net.InetAddress
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

class ControllerUiRegressionTest {
 @get:Rule val compose=createAndroidComposeRule<ComponentActivity>()
 private inner class Fixture(val pending: Boolean=false, val resets: Boolean=false, val failConsume: Boolean=false, edgeToEdgeChat: Boolean=false, search: Boolean=false, history: Boolean=false) : Closeable {
  val requests=CopyOnWriteArrayList<RecordedRequest>()
  val actionPosts get()=requests.filter { it.method=="POST" && it.path!="/api/auth/login" }
  private val searchFinished=CountDownLatch(1)
  private val grants="""{"grants":[{"id":"grant-session","scope":"session","conversation_id":"c","title":"Saved conversation"},{"id":"grant-always","scope":"always"}]}"""
  private val profile="profile_abcdefghijklmnopqrstuv"
  private val expiry=4102444800L
  private val status="""{"profile_id":"$profile","connection_id":"connection","state":"connected","available":true,"resets":{"available_count":1,"expirations":[{"count":1,"expires_at":$expiry}],"details_complete":true,"next":{"credit_id":"first-credit","expires_at":$expiry},"history":[{"kind":"expired","at":1795050000}]}}"""
  val server=MockWebServer()
  val controller=AgentController(MemorySessionStore(),CoroutineScope(SupervisorJob()+Dispatchers.Main.immediate))
  init {
   server.dispatcher=object: Dispatcher() { override fun dispatch(r: RecordedRequest): MockResponse {
    requests.add(r)
    val body=when(r.requestUrl!!.encodedPath) {
     "/api/auth/login", "/api/auth/me" -> "{\"id\":\"user\",\"username\":\"fixture\"}"
     "/api/conversations" -> if(history) """{"conversations":[{"id":"a","title":"Sage garden"},{"id":"b","title":"Weekend plans"}]}""" else """{"conversations":[]}"""
     "/api/models" -> "{\"models\":[{\"id\":\"model\"}]}"
     "/api/auth/status" -> "{\"connected\":false}"
     "/api/auth/profiles" -> "{\"active_profile_id\":\"${if(pending) "" else "profile_abcdefghijklmnopqrstuv"}\",\"profiles\":[{\"id\":\"profile_abcdefghijklmnopqrstuv\",\"label\":\"Saved account\",\"registration_pending\":$pending}]}"
     "/api/usage/status" -> if(resets) status else """{"profile_id":"$profile","connection_id":"connection"}"""
     "/api/usage/resets/consume" -> if(failConsume) return MockResponse().setResponseCode(503).setBody("""{"error":"Could not verify the reset."}""") else
      """{"outcome":"reset","status":{"profile_id":"$profile","connection_id":"connection","state":"connected","available":true,"resets":{"available_count":0,"expirations":[],"details_complete":true,"history":[{"kind":"used","at":1796000000},{"kind":"expired","at":1795050000}]}}}"""
     "/api/research/settings" -> "{\"settings\":{\"revision\":\"current-revision\",\"configured\":true}}"
     "/api/research/settings/check" -> "{}"
     "/api/research/permissions" -> grants
     "/api/research/permissions/revoke" -> """{"grants":[{"id":"grant-always","scope":"always"}]}"""
     "/api/research/tasks" -> {
      if(r.path!="/api/research/tasks?mode=auto" || !search) return MockResponse().setResponseCode(404)
      return MockResponse().setResponseCode(201).setBody("""{"task":{"id":"t","scope":"public_web_search","status":"approved","search_available":true}}""")
     }
     "/api/research/tasks/t" -> """{"task":{"id":"t","status":"running","pending_search":{"id":"search-1","query":"LED bulb recycling Portland"}}}"""
     "/api/research/tasks/t/search" -> { searchFinished.countDown(); """{"task":{"id":"t","status":"running"}}""" }
     "/api/chat" -> { searchFinished.await(45,TimeUnit.SECONDS); """{"reply":"Search result answer","conversation_id":"c"}""" }
     "/api/memories" -> "{\"entries\":[]}"
     "/auth/start" -> "{\"connected\":true,\"profile_id\":\"profile_abcdefghijklmnopqrstuv\"}"
     else -> return MockResponse().setResponseCode(404).setBody("{\"error\":\"Not found\"}")
    }
    return MockResponse().setBody(body).setHeader("Content-Type","application/json")
   } }
   server.start(InetAddress.getByName("127.0.0.1"),0)
   val endpoint="http://127.0.0.1:${server.port}/"
   compose.runOnUiThread {
    if(edgeToEdgeChat) compose.activity.enableEdgeToEdge()
    compose.activity.setContent { DaemonTheme { AgentApp(controller) } }
    controller.login(endpoint,"fixture","fixture-password",false)
   }
   compose.waitUntil(30000) { !controller.state.value.busy }
   assertNotNull("Fixture sign-in failed: ${controller.state.value.error}; requests=${requests.map { it.path }}",controller.state.value.user)
   if(!edgeToEdgeChat && !search && !history) {
    compose.onNodeWithContentDescription("Settings").performClick()
    compose.waitUntil(30000) { !controller.state.value.busy }
    assertNotNull("Fixture Settings failed: ${controller.state.value.error}; requests=${requests.map { it.path }}",controller.state.value.researchSettings)
   }
  }
  fun click(label: String) {
   compose.onNodeWithTag("settings-scroll").performScrollToNode(hasText(label))
   compose.onNodeWithText(label).performClick()
   compose.waitUntil(10000) { !controller.state.value.busy }
  }
  override fun close() { searchFinished.countDown(); compose.runOnUiThread { controller.close() }; server.close() }
 }
 @Test fun inlineSearchScopeSelectionDoesNotApproveUntilPrimaryAction() {
  Fixture(search=true).use { f ->
   compose.onNodeWithText("Request web research").assertDoesNotExist()
   compose.onNodeWithTag("composer").performTextInput("Where can I recycle LED bulbs?")
   compose.onNodeWithTag("send").performClick()
   compose.waitUntil(30000) { f.controller.state.value.pendingResearch!=null }
   compose.onNodeWithText("Search the public web?").assertIsDisplayed()
   compose.onNodeWithText("Query to send to Brave Search").assertIsDisplayed()
   compose.onNodeWithText("LED bulb recycling Portland").assertIsDisplayed()
   compose.onNodeWithText("Allow once").assertIsDisplayed()
   compose.onNodeWithContentDescription("Choose approval duration").performClick()
   compose.onNodeWithText("Allow always").performClick()
   compose.onNodeWithContentDescription("Choose approval duration").assertIsDisplayed()
   compose.onNodeWithText("Allow session").assertDoesNotExist()
   assertEquals(listOf("/api/research/tasks?mode=auto","/api/chat"),f.actionPosts.map { it.path })
   compose.onNodeWithText("Allow always").performClick()
   compose.waitUntil(30000) { !f.controller.state.value.busy }
   val decision=f.actionPosts.single { it.path=="/api/research/tasks/t/search" }
   assertEquals(json("id" to "search-1","scope" to "always"),parseObject(decision.body.clone().readUtf8()))
   compose.onNodeWithText("Search the public web?").assertDoesNotExist()
   compose.onNodeWithText("Search result answer").assertIsDisplayed()
  }
 }
 @Test fun permissionsRevokeReadsBackRemainingGrants() {
  Fixture().use { f ->
   val settings=compose.onNodeWithTag("settings-scroll")
   settings.performScrollToNode(hasText("Permissions"))
   compose.onNodeWithText("Permissions").assertExists()
   val revoke=hasContentDescription("Revoke search permission for Saved conversation")
   settings.performScrollToNode(revoke)
   compose.onNode(revoke).performClick()
   compose.waitUntil(30000) { !f.controller.state.value.busy }
   val request=f.actionPosts.single()
   assertEquals("/api/research/permissions/revoke",request.path)
   assertEquals(json("id" to "grant-session"),parseObject(request.body.clone().readUtf8()))
   compose.onNode(revoke).assertDoesNotExist()
   settings.performScrollToNode(hasText("All conversations"))
   compose.onNodeWithText("All conversations").assertIsDisplayed()
  }
 }
 @Test fun edgeToEdgeConversationMenuIsBelowStatusBarAndOpensWithTouch() {
  Fixture(edgeToEdgeChat=true).use {
   val menu=compose.onNodeWithContentDescription("Conversations")
   val statusBarBottom=compose.runOnIdle {
    checkNotNull(ViewCompat.getRootWindowInsets(compose.activity.window.decorView))
     .getInsets(WindowInsetsCompat.Type.statusBars()).top
   }
   assertTrue("Test requires a visible status bar",statusBarBottom>0)
   val menuTop=menu.fetchSemanticsNode().boundsInWindow.top
   assertTrue("Menu starts at $menuTop px, behind the status bar ending at $statusBarBottom px",menuTop>=statusBarBottom)
   val drawerAction=compose.onNodeWithContentDescription("Search conversations")
   drawerAction.assertIsNotDisplayed()
   menu.performTouchInput { click() }
   drawerAction.assertIsDisplayed()
  }
 }
 @OptIn(ExperimentalTestApi::class)
 @Test fun conversationSearchTogglesFiltersAndResetsWithoutLeavingHistoryOnEscape() {
  Fixture(history=true).use { fixture ->
   val menu=compose.onNodeWithContentDescription("Conversations")
   val toggle=compose.onNodeWithContentDescription("Search conversations")
   val field=compose.onNodeWithTag("conversation-search")
   val sage=compose.onNode(hasText("Sage garden") and hasClickAction())
   val weekend=compose.onNode(hasText("Weekend plans") and hasClickAction())
   val newChat=compose.onNodeWithTag("drawer-new-conversation")
   val requests=fixture.requests.map { it.path }

   menu.performTouchInput { click() }
   toggle.assertIsOff()
   field.assertDoesNotExist()
   sage.assertIsDisplayed()
   weekend.assertIsDisplayed()

   toggle.performTouchInput { click() }
   toggle.assertIsOn()
   field.assertIsFocused().performTextInput("  sAgE  ")
   sage.assertIsDisplayed()
   weekend.assertDoesNotExist()
   field.performKeyInput { pressKey(Key.Escape) }
   field.assertDoesNotExist()
   toggle.assertIsOff().assertIsFocused()
   weekend.assertIsDisplayed()
   toggle.performKeyInput { pressKey(Key.Escape) }
   toggle.assertIsNotDisplayed()
   menu.performTouchInput { click() }
   toggle.assertIsOff()

   toggle.performTouchInput { click() }
   field.assertIsFocused().performTextInput("week")
   sage.assertDoesNotExist()
   toggle.performTouchInput { click() }
   field.assertDoesNotExist()
   sage.assertIsDisplayed()
   weekend.assertIsDisplayed()

   toggle.performTouchInput { click() }
   field.performTextInput("week")
   newChat.performTouchInput { click() }
   toggle.assertIsNotDisplayed()
   menu.performTouchInput { click() }
   field.assertDoesNotExist()
   weekend.assertIsDisplayed()
   sage.assertIsDisplayed()
   assertEquals(requests,fixture.requests.map { it.path })
  }
 }
 @Test fun testSavedKeyButtonUsesActualCheckEndpoint() {
  Fixture().use { f ->
   f.click("Test saved key")
   val request=f.requests.last { it.method=="POST" }
   assertEquals("/api/research/settings/check",request.path)
   assertEquals(json("expected_revision" to "current-revision"),parseObject(request.body.clone().readUtf8()))
   assertEquals("",f.controller.state.value.error)
  }
 }
 @Test fun savedDisconnectedAccountHasReconnectSeparateFromAddAccount() {
  Fixture().use { f ->
   f.click("Reconnect with ChatGPT")
   assertEquals("/auth/start",f.requests.last { it.method=="POST" }.path)
   f.click("Add account")
   assertEquals("/auth/start?mode=add",f.requests.last { it.method=="POST" }.path)
  }
 }
 @Test fun pendingAccountSelectorResumesExactAccountWithoutPasswordConfirmation() {
  Fixture(pending=true).use { f ->
   compose.onNodeWithTag("settings-scroll").performScrollToNode(hasText("Select active account"))
   compose.onNodeWithText("Select active account").performClick()
   compose.onNodeWithText("Saved account").performClick()
   compose.waitUntil(10000) { f.requests.any { it.path?.startsWith("/auth/start?")==true } && !f.controller.state.value.busy }
   assertEquals("/auth/start?mode=retry&profile_id=profile_abcdefghijklmnopqrstuv",f.requests.last { it.method=="POST" }.path)
   compose.onNodeWithText("Daemon password").assertDoesNotExist()
   f.click("Add account")
   assertEquals("/auth/start?mode=add",f.requests.last { it.method=="POST" }.path)
  }
 }
 @Test fun resetConfirmationCancelsWithoutWriteAndPublishesOnlyServerHistory() {
  Fixture(resets=true).use { f ->
   f.click("Use a reset")
   compose.onNodeWithText("Use 1 reset?").assertIsDisplayed()
   compose.onNode(hasText("Saved account",substring=true) and hasText("This can’t be undone.",substring=true)).assertExists()
   compose.onNodeWithText("This can’t be undone.",substring=true).assertExists()
   compose.onNodeWithText("Cancel").performClick()
   assertTrue(f.actionPosts.isEmpty())
   f.click("Use a reset")
   compose.onNodeWithText("Use reset").performClick()
   compose.waitUntil(10000) { !f.controller.state.value.busy }
   val request=f.actionPosts.single()
   assertEquals("/api/usage/resets/consume",request.path)
   val body=parseObject(request.body.clone().readUtf8())
   java.util.UUID.fromString(body.text("attempt_id"))
   assertEquals(json("profile_id" to "profile_abcdefghijklmnopqrstuv","connection_id" to "connection","credit_id" to "first-credit","attempt_id" to body.text("attempt_id"),
    "confirmed_count" to 1,"confirmed_expires_at" to 4102444800L),body)
   compose.onNodeWithTag("settings-scroll").performScrollToNode(hasText("Use a reset"))
   compose.onNodeWithText("Use a reset").assertIsNotEnabled()
   f.click("Reset history")
   compose.onNodeWithTag("settings-scroll").performScrollToNode(hasText("1 reset used"))
   compose.onAllNodesWithText("1 reset used").assertCountEquals(1)
  }
 }
 @Test fun uncertainResetDoesNotReplayOrKeepTheObsoleteOffer() {
  Fixture(resets=true,failConsume=true).use { f ->
   f.click("Use a reset")
   compose.onNodeWithText("Use reset").performClick()
   compose.waitUntil(10000) { !f.controller.state.value.busy }
   compose.onNodeWithTag("settings-scroll").performScrollToNode(hasText("Use a reset"))
   compose.onNodeWithText("Use a reset").assertIsNotEnabled()
   compose.onNodeWithText("Could not verify the reset.",substring=true).assertExists()
   assertEquals(listOf("/api/usage/resets/consume"),f.actionPosts.map { it.path })
  }
 }
}
