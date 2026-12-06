package com.everyonesoftware.daemon

import android.os.Bundle
import android.content.Intent
import android.net.Uri
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.shape.RoundedCornerShape

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.Alignment
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusProperties
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.key.*
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.platform.testTag

import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.launch
import kotlinx.serialization.json.JsonObject
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter

class AgentViewModel(app: android.app.Application): androidx.lifecycle.AndroidViewModel(app) {
 val controller=AgentController(SecureSessionStore(app),viewModelScope)
 val updates=UpdateManager(app,viewModelScope)
 override fun onCleared() { controller.close() }
}
class MainActivity: ComponentActivity() {
 override fun onCreate(savedInstanceState: Bundle?) {
  super.onCreate(savedInstanceState)
  val model=ViewModelProvider(this)[AgentViewModel::class.java]
  setContent { DaemonTheme { AgentApp(model.controller,model.updates) } }
 }
}
@Composable private fun DaemonBrand(style: TextStyle) {
 Row(verticalAlignment=Alignment.CenterVertically,horizontalArrangement=Arrangement.spacedBy(10.dp)) {
  DaemonArtwork(LocalDaemonAppearance.current.current, Modifier.size(26.dp))
  Text("Daemon",style=style)
 }
}
@Composable private fun Field(label: String,value: String,change: (String)->Unit,secret: Boolean=false,tag: String="",enabled: Boolean=true) {
 OutlinedTextField(value,change,label={ Text(label) },modifier=Modifier.fillMaxWidth().testTag(tag),enabled=enabled,visualTransformation=if(secret) PasswordVisualTransformation() else VisualTransformation.None,singleLine=true,colors=daemonFieldColors())
}
@Composable private fun Action(label: String,enabled: Boolean=true,click: ()->Unit) { OutlinedButton(onClick=click,enabled=enabled) { Text(label) } }
@Composable private fun Section(title: String,content: @Composable ColumnScope.()->Unit) {
 Column(Modifier.fillMaxWidth(),verticalArrangement=Arrangement.spacedBy(10.dp)) { Text(title,style=MaterialTheme.typography.titleLarge); Surface(color=MaterialTheme.colorScheme.surfaceContainer,shape=MaterialTheme.shapes.medium) { Column(Modifier.padding(16.dp).fillMaxWidth(),verticalArrangement=Arrangement.spacedBy(10.dp),content=content) } }
}
@Composable private fun Disclosure(title: String,onOpen: ()->Unit={},content: @Composable ()->Unit) {
 var open by remember { mutableStateOf(false) }
 TextButton(onClick={ open=!open; if(open) onOpen() }) { Text((if(open) "▾ " else "› ")+title) }
 if(open) content()
}
@Composable fun AgentApp(controller: AgentController,updates: UpdateManager?=null) {
 val state by controller.state.collectAsState()
 val scheme=MaterialTheme.colorScheme
 BackHandler(state.screen!="chat" && state.user!=null) { controller.navigate("chat") }
 // Keep the background full-window, but inset every screen and the drawer together.
 Surface(Modifier.fillMaxSize(),color=scheme.background) { Box(Modifier.fillMaxSize().safeDrawingPadding()) {
 if(state.restoring) Box(Modifier.fillMaxSize(),contentAlignment=Alignment.Center) { Column(horizontalAlignment=Alignment.CenterHorizontally) { DaemonBrand(style=MaterialTheme.typography.headlineMedium); CircularProgressIndicator(); Text("Loading Daemon…") } }
 else if(state.user==null) Login(controller,state)
 else key(state.endpoint,state.user?.text("id"),state.user?.text("username")) {
 val drawer=rememberDrawerState(DrawerValue.Closed); val scope=rememberCoroutineScope()
 var searchOpen by remember { mutableStateOf(false) }
 var query by remember { mutableStateOf(TextFieldValue()) }
 var escapePressed by remember { mutableStateOf(false) }
 val searchButtonFocus=remember { FocusRequester() }
 val searchFieldFocus=remember { FocusRequester() }
 val focus=LocalFocusManager.current
 val keyboard=LocalSoftwareKeyboardController.current
 fun dismissSearch(restoreFocus: Boolean) {
  if(!searchOpen) return
  keyboard?.hide()
  if(!restoreFocus || !searchButtonFocus.requestFocus()) focus.clearFocus()
  searchOpen=false
  query=TextFieldValue()
 }
 fun closeDrawer() {
  dismissSearch(false)
  scope.launch { drawer.close() }
 }
 LaunchedEffect(state.screen) { if(state.screen!="chat") closeDrawer() }
 LaunchedEffect(drawer.targetValue) {
  if(drawer.targetValue==DrawerValue.Closed) {
   escapePressed=false
   dismissSearch(false)
  }
 }
 BackHandler(drawer.isOpen) { if(searchOpen) dismissSearch(true) else closeDrawer() }
 val filter=query.text.trim()
 val conversations=remember(state.conversations,filter) {
  if(filter.isEmpty()) state.conversations else state.conversations.filter { it.drawerTitle().contains(filter,ignoreCase=true) }
 }
 ModalNavigationDrawer(drawerState=drawer,drawerContent={ ModalDrawerSheet(
  drawerContainerColor=MaterialTheme.colorScheme.surface,
  modifier=Modifier.onPreviewKeyEvent { event ->
   if(event.key!=Key.Escape || !drawer.isOpen) false
   else when(event.type) {
    KeyEventType.KeyDown -> {
     if(event.nativeKeyEvent.repeatCount==0) escapePressed=query.composition==null
     escapePressed
    }
    KeyEventType.KeyUp -> {
     val dismiss=escapePressed && query.composition==null
     escapePressed=false
     if(dismiss) { if(searchOpen) dismissSearch(true) else closeDrawer() }
     dismiss
    }
    else -> false
   }
  }
 ) {
  Row(Modifier.fillMaxWidth().padding(start=24.dp,end=8.dp,top=8.dp,bottom=8.dp),verticalAlignment=Alignment.CenterVertically) {
   Box(Modifier.weight(1f)) { DaemonBrand(style=MaterialTheme.typography.headlineMedium) }
   IconButton(onClick={ closeDrawer(); controller.newChat() },modifier=Modifier.testTag("drawer-new-conversation")) {
    Icon(Icons.Default.Add,"New conversation")
   }
   // Escape can arrive from a keyboard while Android is still in touch mode.
   IconToggleButton(checked=searchOpen,onCheckedChange={ if(it) searchOpen=true else dismissSearch(true) },
    modifier=Modifier.focusRequester(searchButtonFocus).focusProperties { canFocus=true }) {
    Icon(Icons.Default.Search,"Search conversations",tint=if(searchOpen) MaterialTheme.colorScheme.primary else LocalContentColor.current)
   }
  }
  if(searchOpen) {
   OutlinedTextField(query,{ query=it },label={ Text("Search conversations") },singleLine=true,colors=daemonFieldColors(),
    modifier=Modifier.fillMaxWidth().padding(horizontal=16.dp).padding(bottom=8.dp).focusRequester(searchFieldFocus).testTag("conversation-search"))
   LaunchedEffect(Unit) { searchFieldFocus.requestFocus(); keyboard?.show() }
  }
  LazyColumn(Modifier.weight(1f)) {
   if(filter.isNotEmpty() && conversations.isEmpty()) item { Text("No matching conversations.",Modifier.padding(16.dp)) }
   items(conversations,key={ it.text("id") }) { item ->
    NavigationDrawerItem(label={ Text(item.drawerTitle()) },selected=state.conversation==item.text("id"),onClick={ closeDrawer(); controller.openConversation(item) })
   }
  }
  NavigationDrawerItem(label={ Text("Settings") },selected=state.screen=="settings",onClick={ closeDrawer(); controller.navigate("settings") })
 } }) {
 Scaffold(topBar={ Column(Modifier.background(scheme.surface).testTag("daemon-header")) { Row(Modifier.fillMaxWidth().padding(horizontal=8.dp),verticalAlignment=Alignment.CenterVertically) {
  IconButton(onClick={ if(state.screen=="chat") scope.launch { drawer.open() } else controller.navigate("chat") }) { Icon(if(state.screen=="chat") Icons.Default.Menu else Icons.AutoMirrored.Filled.ArrowBack,if(state.screen=="chat") "Conversations" else "Back to chat") }
  DaemonArtwork(LocalDaemonAppearance.current.current, Modifier.size(26.dp).testTag("daemon-header-icon"))
  Spacer(Modifier.width(8.dp))
  Text(if(state.screen=="chat") state.title else state.screen.replaceFirstChar { it.uppercase() },Modifier.weight(1f),style=MaterialTheme.typography.titleMedium,maxLines=2)
  IconButton(onClick={ dismissSearch(false); controller.newChat() }) { Icon(Icons.Default.Add,"New conversation") }
  IconButton(onClick={ controller.navigate("settings") }) { Icon(Icons.Default.Settings,"Settings") }
 }; if(state.busy) LinearProgressIndicator(Modifier.fillMaxWidth()) } },containerColor=scheme.background) { padding -> Column(Modifier.padding(padding).fillMaxSize()) {
  if(state.error.isNotEmpty()) Text(state.error,color=MaterialTheme.colorScheme.error,modifier=Modifier.padding(12.dp))
  if(state.notice.isNotEmpty()) Text(state.notice,modifier=Modifier.padding(12.dp),style=MaterialTheme.typography.bodySmall)
  when(state.screen) {
   "settings" -> SettingsView(controller,state,updates)
   "history" -> HistoryView(controller,state)
   "run" -> SelectionContainer { Text(state.run?.toString().orEmpty(),Modifier.padding(16.dp).verticalScroll(rememberScrollState())) }
   else -> ChatView(controller,state)
  }
 } }
 }

 }
 } }
}
private fun JsonObject.drawerTitle() = text("title").ifBlank { "Untitled conversation" }
@Composable private fun Login(controller: AgentController,state: AgentState) {
 var endpoint by remember { mutableStateOf(state.endpoint) }; var username by remember { mutableStateOf("") }; var password by remember { mutableStateOf("") }; var register by remember { mutableStateOf(false) }
 Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(24.dp),verticalArrangement=Arrangement.spacedBy(16.dp)) {
  Spacer(Modifier.height(40.dp)); DaemonBrand(style=MaterialTheme.typography.headlineLarge); Text("Your private conversation workspace")
  Field("Server address",endpoint,{ endpoint=it },tag="server"); Field("Username",username,{ username=it },tag="username"); Field("Password",password,{ password=it },true,"password")
  if(state.error.isNotEmpty()) Text(state.error,color=MaterialTheme.colorScheme.error)
  Button(onClick={ controller.login(endpoint,username,password,register); password="" },enabled=!state.busy && endpoint.isNotBlank() && username.isNotBlank() && password.isNotEmpty(),modifier=Modifier.testTag("login")) { Text(if(register) "Create account" else "Sign in") }
  TextButton(onClick={ register=!register },enabled=!state.busy) { Text(if(register) "Already have an account? Sign in" else "Create a Daemon account") }
 }
}
@Composable private fun ChatView(controller: AgentController,state: AgentState) {
 var draft by remember(state.conversation) { mutableStateOf("") }; var models by remember { mutableStateOf(false) }
 val focus=LocalFocusManager.current
 val transcript=state.messages+listOfNotNull(state.researchPrompt)
 val pending=state.pendingResearch
 Column(Modifier.fillMaxSize()) {
  val list=androidx.compose.foundation.lazy.rememberLazyListState()
  LaunchedEffect(transcript.size,pending?.id) { if(transcript.isNotEmpty()) list.animateScrollToItem(transcript.size-1+if(pending!=null) 1 else 0) }
  LazyColumn(Modifier.weight(1f).fillMaxWidth().testTag("chat-transcript"),state=list,contentPadding=PaddingValues(16.dp),verticalArrangement=Arrangement.spacedBy(16.dp)) {
   if(transcript.isEmpty()) item { Column(Modifier.padding(top=48.dp),verticalArrangement=Arrangement.spacedBy(12.dp)) { Text("What’s on your mind?",style=MaterialTheme.typography.headlineMedium); Text("Start a conversation. Your history stays on your Daemon server.") } }
   items(transcript) { message -> Column(Modifier.fillMaxWidth().background(if(message.text("role")=="user") MaterialTheme.colorScheme.secondaryContainer else Color.Transparent,MaterialTheme.shapes.medium).padding(12.dp)) { Text(if(message.text("role")=="user") "You" else "Daemon",color=MaterialTheme.colorScheme.primary,style=MaterialTheme.typography.labelMedium); SelectionContainer { Text(message.text("content")) }; if(message.text("run_id").isNotEmpty()) TextButton(onClick={ controller.inspectRun(message.text("run_id")) }) { Text("Inspect run") } } }
   if(pending!=null) item(key="search-${state.activeResearch}-${pending.id}") {
    SearchPermissionCard(pending,!state.researchStopping,{ controller.approveResearch(state.activeResearch,pending,it) },{ controller.endResearch(state.activeResearch) })
   }
  }
  Column(Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surface).padding(12.dp),verticalArrangement=Arrangement.spacedBy(6.dp)) {
   Box { TextButton(onClick={ models=true },enabled=!state.busy) { Text(state.models.firstOrNull { it.text("id")==state.model }?.text("name")?.ifBlank { state.model } ?: "Select model") }; DropdownMenu(expanded=models,onDismissRequest={ models=false }) { state.models.forEach { model -> DropdownMenuItem(text={ Text(model.text("name").ifBlank { model.text("id") }) },onClick={ controller.chooseModel(model.text("id")); models=false }) } } }
   OutlinedTextField(draft,{ draft=it },placeholder={ Text("Message Daemon…") },modifier=Modifier.fillMaxWidth().heightIn(max=180.dp).testTag("composer"),maxLines=5,enabled=!state.busy,colors=daemonFieldColors())
   Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.End) {
    if(state.activeResearch.isNotEmpty() && pending==null) Action("Stop research",!state.researchStopping) { controller.endResearch(state.activeResearch) }
    Button(onClick={
     focus.clearFocus()
     controller.send(draft)
     draft=""
    },enabled=!state.busy && draft.isNotBlank() && state.model.isNotBlank(),modifier=Modifier.testTag("send")) { Text("Send") }
   }
  }
 }
}
@OptIn(ExperimentalLayoutApi::class)
@Composable private fun SearchPermissionCard(search: PendingSearch,enabled: Boolean,approve: (SearchScope)->Unit,cancel: ()->Unit) {
 var scope by remember { mutableStateOf(SearchScope.ONCE) }
 var menu by remember { mutableStateOf(false) }
 val scheme=MaterialTheme.colorScheme
 Column(verticalArrangement=Arrangement.spacedBy(6.dp)) {
  Text("Daemon",color=scheme.primary,style=MaterialTheme.typography.labelMedium)
  Surface(color=scheme.surfaceContainer,shape=RoundedCornerShape(8.dp),border=BorderStroke(1.dp,scheme.outline)) {
   Column(Modifier.padding(12.dp),verticalArrangement=Arrangement.spacedBy(6.dp)) {
    Text("Search the public web?",style=MaterialTheme.typography.titleSmall)
    Column {
     Text("Query to send to Brave Search",style=MaterialTheme.typography.labelSmall,color=scheme.onSurfaceVariant)
     SelectionContainer { Text(search.query,style=MaterialTheme.typography.bodySmall,fontFamily=FontFamily.Monospace) }
    }
    FlowRow(horizontalArrangement=Arrangement.spacedBy(6.dp)) {
     Box {
      Row(horizontalArrangement=Arrangement.spacedBy(1.dp)) {
       Button(onClick={ approve(scope) },enabled=enabled,shape=RoundedCornerShape(topStart=6.dp,bottomStart=6.dp),contentPadding=PaddingValues(horizontal=12.dp)) { Text(scope.label) }
       Button(onClick={ menu=true },enabled=enabled,shape=RoundedCornerShape(topEnd=6.dp,bottomEnd=6.dp),modifier=Modifier.size(48.dp),contentPadding=PaddingValues(0.dp)) {
        Icon(Icons.Default.KeyboardArrowDown,"Choose approval duration")
       }
      }
      DropdownMenu(expanded=menu && enabled,onDismissRequest={ menu=false }) {
       for(option in SearchScope.entries) DropdownMenuItem(
        text={ Text(option.label) },onClick={ scope=option; menu=false },
        trailingIcon=if(scope==option) { { Icon(Icons.Default.Check,null) } } else null
       )
      }
     }
     TextButton(onClick=cancel,enabled=enabled) { Text("Cancel") }
    }
   }
  }
 }
}
@Composable private fun SettingsView(controller: AgentController,state: AgentState,updates: UpdateManager?) {
 LazyColumn(Modifier.fillMaxSize().testTag("settings-scroll"),contentPadding=PaddingValues(16.dp),verticalArrangement=Arrangement.spacedBy(24.dp)) {
  item { Section("Themes") { ThemePicker() } }
  item { Section("Updates") { UpdatesView(updates) } }
  item { Section("Connection") { Text("Home server",style=MaterialTheme.typography.titleMedium); Text(state.endpoint); Text(state.user?.text("username").orEmpty()); Action("Refresh connection",!state.busy) { controller.refreshSettings() }; Action("Change server",!state.busy) { controller.changeServer() } } }
  item { Section("ChatGPT Connection") { ChatGPTView(controller,state) } }
  item { Section("Web Research") { ResearchSettings(controller,state) } }
  item { Section("Permissions") { SearchPermissions(controller,state) } }
  item { Section("Memory") { MemoryView(controller,state) } }
  item { Section("Reset Password") { PasswordView(controller,state) } }
  item { Section("Sign Out") { var confirm by remember { mutableStateOf(false) }; Text("Sign out on this device. Saved conversations stay on your server."); Action("Sign out",!state.busy) { confirm=true }; if(confirm) AlertDialog(onDismissRequest={ confirm=false },title={ Text("Sign out of Daemon?") },confirmButton={ TextButton(onClick={ confirm=false; controller.signOut() }) { Text("Confirm sign out") } },dismissButton={ TextButton(onClick={ confirm=false }) { Text("Cancel") } }) } }
 }
}
@Composable private fun SearchPermissions(controller: AgentController,state: AgentState) {
 Text("Saved public-web search permissions are for Brave Search only. Revoking a permission makes Daemon ask again unless another saved permission applies.")
 val grants=state.searchGrants
 when {
  grants==null -> Text(if(state.busy) "Loading permissions…" else "Search permissions unavailable. Refresh to try again.")
  grants.isEmpty() -> Text("No saved search permissions.")
  else -> grants.forEach { grant ->
   HorizontalDivider()
   Column {
    Text(grant.displayName,style=MaterialTheme.typography.titleSmall)
    if(grant.scope==SearchScope.SESSION) Text("This conversation",style=MaterialTheme.typography.bodySmall)
    OutlinedButton(onClick={ controller.revokeSearchGrant(grant) },enabled=!state.busy,
     modifier=Modifier.semantics { contentDescription="Revoke search permission for ${grant.displayName}" }) { Text("Revoke") }
   }
  }
 }
 Action("Refresh permissions",!state.busy) { controller.refreshPermissions() }
}
@Composable private fun UpdatesView(manager: UpdateManager?) {
 val context=LocalContext.current
 Text("Current Version: ${BuildConfig.VERSION_NAME}",style=MaterialTheme.typography.titleMedium)
 if(manager==null) { Text("Not checked yet"); return }
 val state by manager.state.collectAsState()
 val working=state.phase in setOf("Checking…","Downloading…","Verifying…")
 Action("Check for updates",!working && state.phase!="Ready to install") { manager.check() }
 if(state.offer==null) Text(state.phase) else {
  Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.SpaceBetween) { Text("Update available",Modifier.weight(1f),style=MaterialTheme.typography.titleMedium); Text("Daemon ${state.offer!!.version}",Modifier.weight(1f),color=MaterialTheme.colorScheme.primary) }
  Disclosure("What’s new"+(state.notes?.let { " · ${it.count { change -> change.visible }} changes" } ?: ""),{ manager.loadNotes() }) {
   if(state.notes==null) { Text(state.notesStatus.ifBlank { "Changelog unavailable" }); if(state.notesStatus!="Loading…") Action("Retry changelog") { manager.loadNotes() } }
   else { val notes=state.notes!!; listOf(false,true).forEach { fixes -> val rows=notes.filter { it.visible && it.fix==fixes }; if(rows.isNotEmpty()) { Text(if(fixes) "Fixes" else "Improvements",color=MaterialTheme.colorScheme.primary); rows.forEach { Text("• ${it.bullet}") } } }; Disclosure("Commit details") { SelectionContainer { Column { Text("${BuildConfig.SOURCE_COMMIT}…${state.offer!!.commit}"); notes.forEach { Text("${it.sha.take(7)} ${it.subject}",style=MaterialTheme.typography.bodySmall) } } } } }
  }
  if(working) { Text(state.phase); LinearProgressIndicator(progress={ state.progress },modifier=Modifier.fillMaxWidth()); if(state.phase=="Downloading…") Action("Cancel download") { manager.cancelDownload() } }
  else if(state.phase=="Ready to install") Button(onClick={ manager.install { context.startActivity(it) } }) { Text("Install update") }
  else Button(onClick={ manager.download() }) { Text("Download update") }
 }
 if(state.error.isNotEmpty()) Text(state.error,color=MaterialTheme.colorScheme.error)
}
private fun timeText(seconds: Double?): String = if(seconds==null || seconds<=0) "Unknown" else DateTimeFormatter.ofPattern("MMM d, HH:mm").withZone(ZoneId.systemDefault()).format(Instant.ofEpochSecond(seconds.toLong()))
@Composable private fun ChatGPTView(controller: AgentController,state: AgentState) {
 val active=state.activeProfile; val profiles=state.profiles?.rows("profiles").orEmpty()
 var select by remember { mutableStateOf(false) }; var protectedId by remember { mutableStateOf<String?>(null) }; var disconnect by remember { mutableStateOf(false) }; var password by remember { mutableStateOf("") }
 Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.SpaceBetween) { Text(state.status?.text("state")?.ifBlank { if(state.status?.flag("connected")==true) "Connected" else "Not connected" } ?: "Status unavailable"); IconButton(onClick={ controller.refreshSettings() },enabled=!state.busy) { Icon(Icons.Default.Refresh,"Refresh ChatGPT status") } }
 Box { OutlinedButton(onClick={ select=true },enabled=!state.busy && profiles.isNotEmpty()) { Text(profiles.firstOrNull { it.text("id")==active }?.profileLabel() ?: "Select active account") }; DropdownMenu(select,{ select=false }) { profiles.forEach { profile -> DropdownMenuItem(text={ Text(profile.profileLabel()) },onClick={ select=false; if(profile.flag("registration_pending")) controller.startDevice("retry",profile.text("id")) else if(profile.text("id")!=active) { protectedId=profile.text("id"); disconnect=false } }) } } }
 deviceAuthorizations(state).forEach { authorization -> Action(authorization.label,!state.busy && state.profiles!=null && state.deviceLogin==null) { controller.startDevice(authorization.mode,authorization.profile) } }
 if(active.isNotEmpty()) Action("Disconnect",!state.busy) { protectedId=active; disconnect=true }
 state.deviceLogin?.let { login -> Text("Enter this code on the OpenAI verification page:"); SelectionContainer { Text(login.text("user_code"),style=MaterialTheme.typography.headlineMedium) }; val context=LocalContext.current; Action("Open verification page") { context.startActivity(Intent(Intent.ACTION_VIEW,Uri.parse(validatedVerificationUrl(login.text("verification_url"))))) }; Action("Cancel sign-in",!state.busy) { controller.cancelDevice() } }
 if(protectedId!=null) AlertDialog(onDismissRequest={ protectedId=null; password="" },title={ Text(if(disconnect) "Disconnect ChatGPT" else "Switch active account") },text={ Column { Text("Enter your Daemon password to confirm."); Field("Daemon password",password,{ password=it },true) } },confirmButton={ TextButton(onClick={ controller.changeProfile(protectedId!!,password,disconnect); protectedId=null; password="" },enabled=password.isNotEmpty() && !state.busy) { Text("Confirm") } },dismissButton={ TextButton(onClick={ protectedId=null; password="" }) { Text("Cancel") } })
 if(active.isNotEmpty()) {
  HorizontalDivider()
  Row(Modifier.fillMaxWidth(),verticalAlignment=Alignment.CenterVertically) {
   Text("Allowance",Modifier.weight(1f),style=MaterialTheme.typography.titleMedium)
   Text("All times ET",style=MaterialTheme.typography.bodySmall)
   IconButton(onClick={ controller.refreshAllowance() },enabled=!state.busy && state.usage?.text("connection_id")?.isNotBlank()==true) { Icon(Icons.Default.Refresh,"Refresh allowance") }
  }
  val snapshot=state.usage?.obj("snapshot"); val windows=snapshot?.rows("windows").orEmpty()
  if(windows.isEmpty()) Text("Allowance unavailable",style=MaterialTheme.typography.bodySmall)
  else if(snapshot!!.flag("stale")) Text("Last known · "+(renewalTime(snapshot.number("fetched_at")) ?: "Time unknown"),style=MaterialTheme.typography.bodySmall)
  if(state.usage?.text("error")?.isNotBlank()==true) Text(state.usage.text("error"),color=MaterialTheme.colorScheme.error)
  windows.forEach { window ->
   val remaining=window.number("used_percent")?.takeIf { it in 0.0..100.0 }?.let { 100-it }
   Column(verticalArrangement=Arrangement.spacedBy(4.dp)) {
    FlowRow(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.SpaceBetween) {
     Text("${remaining?.let { "${it.toInt()}% remaining" } ?: "Remaining unknown"} · ${window.text("label")}",style=MaterialTheme.typography.bodySmall)
     Text(renewalTime(window.number("reset_at"))?.let { "Renews $it" } ?: "Renewal unavailable",style=MaterialTheme.typography.bodySmall,color=MaterialTheme.colorScheme.onSurfaceVariant)
    }
    if(remaining!=null) LinearProgressIndicator(progress={ remaining.toFloat()/100 },modifier=Modifier.fillMaxWidth().height(6.dp),gapSize=0.dp,drawStopIndicator={})
   }
  }
  Action("View usage history",!state.busy) { controller.history("chatgpt") }
  Disclosure("About allowance") { Text("Allowance renews on its own schedule. The expiration dates below are for available resets, not for allowance windows.") }
  ResetsView(controller,state)
 }
}
@Composable private fun ResearchSettings(controller: AgentController,state: AgentState) {
 val settings=state.researchSettings
 var key by remember { mutableStateOf("") }
 Text("Brave Search",style=MaterialTheme.typography.titleMedium); Text(settings?.text("status") ?: "Status unavailable"); Text("Saving a key does not grant search permission. Manage saved permissions below.")
 Field("Brave Search API key",key,{ key=it },true)
 Action("Verify and save key",!state.busy && settings!=null && key.isNotBlank()) { controller.researchSetting("verify",key); key="" }
 if(settings?.flag("configured")==true) { Action("Test saved key",!state.busy) { controller.testSavedResearchKey() }; Action("Remove key",!state.busy) { controller.researchSetting("remove") } }
 if(settings!=null) { val budget=settings.obj("budget"); var enabled by remember(budget) { mutableStateOf(budget.flag("enabled")) }; var maximum by remember(budget) { mutableStateOf(budget.text("maximum")) }; var period by remember(budget) { mutableStateOf(budget.text("period").ifBlank { "month" }) }; var zone by remember(budget) { mutableStateOf(budget.text("timezone").ifBlank { "UTC" }) }
  Row(verticalAlignment=Alignment.CenterVertically) { Switch(enabled,{ enabled=it },enabled=!state.busy); Text("Limit search requests") }
  Field("Maximum requests",maximum,{ maximum=it }); Row { Action(if(period=="month") "Calendar month ✓" else "Calendar month") { period="month" }; Action(if(period=="day") "Day ✓" else "Day") { period="day" } }; Field("Reset timezone",zone,{ zone=it }); Action("Save cap",!state.busy) { controller.budget(enabled,maximum,period,zone) }
 }
 Action("View search usage history",!state.busy) { controller.history("brave") }
}
@Composable private fun MemoryView(controller: AgentController,state: AgentState) {
 val memory=state.memory
 Row(verticalAlignment=Alignment.CenterVertically) { Switch(memory?.flag("enabled") ?: false,{ controller.memoryEnabled(it) },enabled=!state.busy && memory!=null); Text("Include saved memory in new chats",Modifier.weight(1f)) }
 if(memory==null) Text("Memory unavailable. Refresh settings to retry.")
 var content by remember { mutableStateOf("") }; var category by remember { mutableStateOf("preference") }; var editing by remember { mutableStateOf("") }
 memory?.rows("entries")?.forEach { entry -> Column { Text(entry.text("category"),color=MaterialTheme.colorScheme.primary); SelectionContainer { Text(entry.text("content")) }; Row { Action("Edit",!state.busy) { editing=entry.text("id"); content=entry.text("content"); category=entry.text("category") }; Action("Delete",!state.busy) { controller.deleteMemory(entry) } } } }
 Field("Category",category,{ category=it }); OutlinedTextField(content,{ content=it },label={ Text("Memory to save") },modifier=Modifier.fillMaxWidth(),maxLines=6,colors=daemonFieldColors())
 Action(if(editing.isEmpty()) "Save memory" else "Save changes",!state.busy && memory!=null && content.isNotBlank()) { controller.saveMemory(editing,category,content); editing=""; content="" }
 if(editing.isNotEmpty()) Action("Cancel edit") { editing=""; content="" }
}
@Composable private fun PasswordView(controller: AgentController,state: AgentState) {
 var current by remember { mutableStateOf("") }; var next by remember { mutableStateOf("") }; var confirm by remember { mutableStateOf("") }
 Text("Change your Daemon password, not your ChatGPT password. Other Daemon sessions will be signed out.")
 Field("Current password",current,{ current=it },true); Field("New password",next,{ next=it },true); Field("Confirm new password",confirm,{ confirm=it },true)
 Action("Update password",!state.busy && current.isNotEmpty() && next.isNotEmpty() && confirm.isNotEmpty()) { controller.password(current,next,confirm); current=""; next=""; confirm="" }
}
@Composable private fun HistoryView(controller: AgentController,state: AgentState) {
 LazyColumn(Modifier.fillMaxSize(),contentPadding=PaddingValues(16.dp),verticalArrangement=Arrangement.spacedBy(12.dp)) {
  item { Text(if(state.historyProvider=="brave") "Search usage history" else "Allowance history",style=MaterialTheme.typography.titleLarge); Row { listOf("24h","week","period").forEach { range -> TextButton(onClick={ controller.history(state.historyProvider,range,state.historyWindow) },enabled=!state.busy) { Text(range) } } }
   state.history?.rows("windows")?.forEach { window -> Action(window.text("label").ifBlank { window.text("id") },!state.busy) { controller.history(state.historyProvider,state.historyRange,window.text("id")) } }
   if(state.history==null) Text(if(state.busy) "Loading history…" else "History unavailable. Choose a range to retry.")
   state.history?.text("warning")?.takeIf { it.isNotBlank() }?.let { Text(it) }
   if(state.history!=null && state.history.rows("points").isEmpty()) Text("No recorded observations in this range.")
  }
  items(state.history?.rows("points").orEmpty()) { point -> Text("${timeText(point.number("at"))} · ${point.number("remaining_percent")?.let { "$it% remaining" } ?: "Unknown"}"); if(point.number("reset_at")!=null) Text("Reset ${timeText(point.number("reset_at"))}",style=MaterialTheme.typography.bodySmall) }
 }
}
