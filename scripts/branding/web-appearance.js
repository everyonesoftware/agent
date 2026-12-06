// This script runs before first paint. Only catalog IDs may be restored as themes.
const themes = new Map(catalog.themes.map(theme => [theme.id, theme]));
const storageKey = 'daemon.appearance';
const root = document.documentElement;
let saved;
try { saved = localStorage.getItem(storageKey); } catch (_) {}
let selected = themes.get(saved) || themes.get(catalog.default);

function apply(theme, persist = false) {
  selected = theme;
  root.dataset.daemonTheme = theme.id;
  document.querySelector('meta[name="theme-color"]').content = theme.background;
  document.querySelector('link[rel="icon"]').href = `/icons/daemon-${theme.id}.svg`;
  if (persist) {
    try { localStorage.setItem(storageKey, theme.id); } catch (_) {}
  }
}
apply(selected);

document.addEventListener('DOMContentLoaded', () => {
  const picker = document.getElementById('daemon-themes');
  for (const theme of themes.values()) {
    const label = document.createElement('label');
    const input = document.createElement('input');
    input.type = 'radio';
    input.name = 'daemon-theme';
    input.value = theme.id;
    input.checked = selected.id === theme.id;
    const icon = document.createElement('img');
    icon.src = `/icons/daemon-${theme.id}.svg`;
    icon.alt = '';
    icon.width = 28;
    icon.height = 28;
    const name = document.createElement('span');
    name.textContent = theme.name;
    label.append(input, icon, name);
    picker.append(label);
    input.addEventListener('change', () => { if (input.checked) apply(theme, true); });
  }
});
