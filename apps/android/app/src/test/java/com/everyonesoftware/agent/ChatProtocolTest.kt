package com.everyonesoftware.agent

import kotlinx.coroutines.runBlocking

import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.*
import org.junit.Test

class ChatProtocolTest {
 @Test fun chatBoundsContextAndSendsNoToolsOrConsentForOrdinaryChat() {
  val old = (0..49).map { json("role" to if(it%2==0) "user" else "assistant", "content" to "message $it", "run_id" to "ignored") }
  val request = chatRequest(old, "hello", "real-discovered-model", "conversation")
  assertEquals(40, request.rows("messages").size)
  assertEquals(11, request.number("omitted_messages")!!.toInt())
  assertEquals("hello", request.rows("messages").last().text("content"))
  assertFalse(request.containsKey("tools")); assertFalse(request.containsKey("research_task_id"))
  assertEquals(setOf("role", "content"), request.rows("messages").first().keys)
  assertThrows(IllegalArgumentException::class.java) { chatRequest(emptyList(), "x".repeat(8193), "m", "") }
 }
 @Test fun researchRejectsLegacyBroadPermission() = runBlocking {
  MockWebServer().use { server ->
   server.enqueue(MockResponse().setBody("{\"task\":{\"id\":\"t\",\"status\":\"pending\",\"scope\":\"public_web\"}}"))

   val api = AgentApi(server.url("/").toString(), MemorySessionStore())
   val flow = ResearchFlow(api, chatRequest(emptyList(), "research this", "m", ""))
   assertTrue(runCatching { flow.prepare() }.exceptionOrNull() is IllegalArgumentException)
   assertEquals(1, server.requestCount)
   assertEquals("/api/research/tasks?mode=search", server.takeRequest().path)
  }
 }
}
