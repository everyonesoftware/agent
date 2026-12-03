package com.everyonesoftware.agent

import kotlinx.coroutines.*
import org.junit.Assert.*
import org.junit.Test

/** Uses the opt-in native server fixture and its strictly local Brave transport. */
class AgentControllerSearchRouterTest {
 @Test fun grantReadbackAndCancelUseTheRealRouter() = runBlocking {
  val endpoint=requireNotNull(System.getenv("AGENT_NATIVE_FIXTURE_URL"))
  val controller=AgentController(MemorySessionStore(),CoroutineScope(coroutineContext+SupervisorJob()))
  val prompt="Android controller search acceptance"
  suspend fun idle() { withTimeout(30000) { while(controller.state.value.busy) delay(5) } }
  suspend fun pending(): PendingSearch {
   withTimeout(30000) { while(controller.state.value.busy && controller.state.value.pendingResearch==null) delay(5) }
   val s=controller.state.value
   assertEquals(s.error,"native fixture public search",s.pendingResearch?.query)
   return requireNotNull(s.pendingResearch)
  }
  try {
   controller.login(endpoint,"android-jvm-${System.currentTimeMillis()}","native-fixture-password",true)
   idle()
   assertNotNull(controller.state.value.error,controller.state.value.user)
   controller.navigate("settings"); idle()
   controller.researchSetting("verify","synthetic-native-android-jvm")!!.join()
   assertTrue(controller.state.value.error,controller.state.value.researchSettings?.flag("configured")==true)
   controller.navigate("chat")
   val chat=controller.send(prompt,true)!!
   val search=pending()
   controller.approveResearch(controller.state.value.activeResearch,search,SearchScope.SESSION)!!.join()
   chat.join()
   assertEquals(controller.state.value.error,2,controller.state.value.messages.size)
   val conversation=controller.state.value.conversation
   assertTrue(conversation.isNotEmpty())
   controller.navigate("settings"); idle()
   val grant=controller.state.value.searchGrants!!.single()
   assertEquals(SearchScope.SESSION,grant.scope)
   assertEquals(conversation,grant.conversationId)
   assertEquals(prompt,grant.title)
   controller.revokeSearchGrant(grant)!!.join()
   assertEquals(emptyList<SearchGrant>(),controller.state.value.searchGrants)
   controller.navigate("chat")
   val stopped=controller.send("Follow-up after revoke",true)!!
   pending()
   controller.endResearch(controller.state.value.activeResearch)!!.join()
   stopped.join()
   assertEquals("Response canceled",controller.state.value.notice)
   assertEquals(2,controller.state.value.messages.size)
  } finally { controller.close() }
 }
}
