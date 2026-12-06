package com.everyonesoftware.daemon

import kotlinx.serialization.json.*
import java.util.UUID

fun chatRequest(history: List<JsonObject>, content: String, model: String, conversation: String): JsonObject {
 require(content.isNotBlank() && content.toByteArray().size <= 8192) { "Message must be 1–8192 UTF-8 bytes" }
 val messages = history.takeLast(39).map { json("role" to it.text("role"), "content" to it.text("content")) } + json("role" to "user", "content" to content)
 require(messages.all { it.text("role") in setOf("user", "assistant") && it.text("content").toByteArray().size <= 8192 }) { "History contains an oversized message; start a new chat" }
 val request = json("messages" to JsonArray(messages), "model" to model, "conversation_id" to conversation, "run_id" to UUID.randomUUID().toString(), "omitted_messages" to (history.size - 39).coerceAtLeast(0))
 require(request.toString().toByteArray().size <= 65536) { "Conversation exceeds 64 KiB; start a new chat" }
 return request
}
enum class SearchScope(val wire: String, val label: String) {
 ONCE("once","Allow once"), SESSION("session","Allow session"), ALWAYS("always","Allow always")
}

data class PendingSearch(val id: String, val query: String)
data class SearchGrant(val id: String, val scope: SearchScope, val conversationId: String, val title: String) {
 val displayName: String get() = if(scope==SearchScope.ALWAYS) "All conversations" else title.ifBlank { "Untitled conversation" }
}
const val searchPermissionsPath = "/api/research/permissions"
fun JsonObject.searchGrants(): List<SearchGrant> {
 val rows = get("grants") as? JsonArray ?: error("Server returned an invalid permission list")
 return rows.map { item ->
  val row = item as? JsonObject ?: error("Server returned an invalid permission")
  val scope = SearchScope.entries.firstOrNull { it!=SearchScope.ONCE && it.wire==row.text("scope") }
  val id = row.text("id")
  check(scope!=null && id.isNotBlank()) { "Server returned an invalid permission" }
  SearchGrant(id,scope,row.text("conversation_id"),row.text("title"))
 }.also { grants -> check(grants.map { it.id }.distinct().size==grants.size) { "Server returned duplicate permissions" } }
}
class ResearchFlow(private val api: AgentApi, val request: JsonObject) {
 var id: String = ""; private set
 private val path get() = "/api/research/tasks/${enc(id)}"
 suspend fun prepare(): Boolean {
  check(id.isEmpty()) { "Research is already prepared" }
  val task = try { api.request("POST", "/api/research/tasks?mode=auto", request)["task"] }
  catch(e: ApiFailure) {
   // An older server explicitly declined this mode; ambiguous writes must not fall back.
   if(e.status==400 && e.data["error"]==JsonPrimitive("Invalid research mode.")) return false
   throw e
  }
  if(task === JsonNull) return false
  require(task is JsonObject && task.text("id").isNotBlank() && task.text("scope") == "public_web_search" && task.text("status") == "approved") { "Server did not authorize search-only research" }
  check(task.flag("search_available")) { "Public-web search is unavailable. Check Web Research in Settings." }
  id = task.text("id")
  return true
 }
 suspend fun send(): JsonObject = api.researchChat(JsonObject(request + ("research_task_id" to JsonPrimitive(id))))
 suspend fun pendingSearch(): PendingSearch? {
  val task = api.get(path).obj("task")
  check(task.text("id") == id) { "Server returned a different research task" }
  val pending = task.obj("pending_search")
  val searchId = (pending["id"] as? JsonPrimitive)?.takeIf { it.isString }?.content.orEmpty()
  val query = (pending["query"] as? JsonPrimitive)?.takeIf { it.isString }?.content.orEmpty()
  return if(searchId.isNotBlank() && query.isNotBlank()) PendingSearch(searchId,query) else null
 }
 suspend fun approve(search: PendingSearch, scope: SearchScope) {
  val task = api.request("POST", "$path/search", json("id" to search.id,"scope" to scope.wire)).obj("task")
  check(task.text("id") == id) { "Server did not confirm the search decision" }
 }
 suspend fun stop(): String {
  val result = api.request("POST", "$path/stop", json()).obj("task")
  check(result.text("id") == id) { "Server returned a different research task" }
  return result.text("status").also { check(it in setOf("revoked", "cancelled", "completed", "failed", "expired")) { "Server did not confirm cancellation; research may still be running" } }
 }
}
