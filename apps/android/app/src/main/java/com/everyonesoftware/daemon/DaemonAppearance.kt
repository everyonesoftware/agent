package com.everyonesoftware.daemon

import android.content.Context
import androidx.annotation.DrawableRes
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.KeyboardArrowDown
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.core.content.edit
import androidx.core.graphics.toColorInt
import net.everyonesoftware.android.launcher.LauncherIcons
import org.json.JSONObject

private val artwork = mapOf(
 "fox" to ThemeArtwork(R.drawable.daemon_fox, ".FoxLauncher"),
 "marten" to ThemeArtwork(R.drawable.daemon_marten, ".MartenLauncher"),
 "hare" to ThemeArtwork(R.drawable.daemon_hare, ".HareLauncher"),
 "snow-leopard" to ThemeArtwork(R.drawable.daemon_snow_leopard, ".SnowLeopardLauncher"),
 "mottled-cat" to ThemeArtwork(R.drawable.daemon_mottled_cat, ".MottledCatLauncher"),
 "barn-owl" to ThemeArtwork(R.drawable.daemon_barn_owl, ".BarnOwlLauncher"),
)
internal data class ThemeArtwork(@param:DrawableRes val preview: Int, val alias: String)

internal data class DaemonPalette(
 val id: String, val name: String, val artwork: ThemeArtwork,
 val background: Color, val surface: Color, val field: Color, val border: Color,
 val text: Color, val muted: Color, val accent: Color, val onAccent: Color, val selection: Color,
) {
 fun materialScheme() = darkColorScheme(
  primary = accent, onPrimary = onAccent, primaryContainer = selection, onPrimaryContainer = text,
  secondary = muted, onSecondary = onAccent, secondaryContainer = selection, onSecondaryContainer = text,
  tertiary = accent, onTertiary = onAccent, tertiaryContainer = selection, onTertiaryContainer = text,
  background = background, onBackground = text, surface = surface, onSurface = text,
  surfaceVariant = field, onSurfaceVariant = muted, surfaceTint = accent,
  surfaceDim = surface, surfaceBright = field, surfaceContainerLowest = surface,
  surfaceContainerLow = background, surfaceContainer = field, surfaceContainerHigh = field, surfaceContainerHighest = field,
  outline = border, outlineVariant = border,
 )
}

internal class DaemonAppearance(context: Context) {
 private val preferences = context.getSharedPreferences("appearance", Context.MODE_PRIVATE)
 private val catalog = context.assets.open("daemon-themes.json").bufferedReader().use { JSONObject(it.readText()) }
 val themes: List<DaemonPalette> = catalog.getJSONArray("themes").let { themes ->
  List(themes.length()) { index ->
   val item = themes.getJSONObject(index)
   val id = item.getString("id")
   fun color(key: String) = Color(item.getString(key).toColorInt())
   DaemonPalette(id, item.getString("name"), artwork.getValue(id), color("background"), color("surface"),
    color("field"), color("border"), color("text"), color("muted"), color("accent"), color("onAccent"), color("selection"))
  }
 }
 private val default = themes.single { it.id == catalog.getString("default") }
 private val launcher = LauncherIcons(context, default.artwork.alias,
  *themes.filterNot { it == default }.map { it.artwork.alias }.toTypedArray())
 private val saved = preferences.getString("theme", null)
 var current by mutableStateOf(themes.firstOrNull { it.id == saved } ?: default)
  private set

 fun reconcileLauncher() { launcher.select(current.artwork.alias) }

 fun select(theme: DaemonPalette) {
  if (theme == current) return
  preferences.edit { putString("theme", theme.id) }
  current = theme
  reconcileLauncher()
 }
}

internal val LocalDaemonAppearance = staticCompositionLocalOf<DaemonAppearance> { error("Missing Daemon theme") }

@Composable fun DaemonTheme(content: @Composable () -> Unit) {
 val context = LocalContext.current.applicationContext
 val appearance = remember(context) { DaemonAppearance(context) }
 LaunchedEffect(appearance) { appearance.reconcileLauncher() }
 val palette = appearance.current
 val scheme = remember(palette) { palette.materialScheme() }
 CompositionLocalProvider(LocalDaemonAppearance provides appearance) {
  MaterialTheme(colorScheme = scheme, content = content)
 }
}

@Composable internal fun DaemonArtwork(theme: DaemonPalette, modifier: Modifier = Modifier) {
 Image(painterResource(theme.artwork.preview), contentDescription = null, modifier = modifier)
}

@Composable internal fun daemonFieldColors(): TextFieldColors {
 val field = LocalDaemonAppearance.current.current.field
 return OutlinedTextFieldDefaults.colors(focusedContainerColor = field, unfocusedContainerColor = field,
  disabledContainerColor = field, errorContainerColor = field)
}

@Composable internal fun ThemePicker() {
 val appearance = LocalDaemonAppearance.current
 val selected = appearance.current
 var open by rememberSaveable { mutableStateOf(false) }
 OutlinedButton(onClick = { open = true }, modifier = Modifier.fillMaxWidth().testTag("choose-theme")) {
  DaemonArtwork(selected, Modifier.size(32.dp))
  Spacer(Modifier.width(12.dp))
  Text(selected.name, Modifier.weight(1f))
  Icon(Icons.Default.KeyboardArrowDown, contentDescription = null)
 }
 if (open) AlertDialog(
  onDismissRequest = { open = false },
  title = { Text("Choose a theme") },
  text = {
   LazyColumn(Modifier.heightIn(max = 388.dp).selectableGroup().testTag("theme-options"),
    verticalArrangement = Arrangement.spacedBy(4.dp)) {
    items(appearance.themes, key = { it.id }) { theme ->
     val checked = theme == selected
     Surface(shape = MaterialTheme.shapes.small, color = if (checked) selected.selection else selected.surface,
      contentColor = selected.text, border = BorderStroke(1.dp, if (checked) selected.accent else selected.border)) {
      Row(Modifier.fillMaxWidth().heightIn(min = 52.dp).testTag("theme-${theme.id}")
       .selectable(checked, role = Role.RadioButton, onClick = { appearance.select(theme) }).padding(horizontal = 12.dp, vertical = 6.dp),
       verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
       DaemonArtwork(theme, Modifier.size(34.dp))
       Text(theme.name, Modifier.weight(1f))
       RadioButton(selected = checked, onClick = null)
      }
     }
    }
   }
  },
  confirmButton = { TextButton(onClick = { open = false }) { Text("Done") } },
 )
}
