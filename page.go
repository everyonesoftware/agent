package main

const homePage = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="color-scheme" content="dark">
  <meta name="app-version" content="{{APP_VERSION}}">
  <meta name="theme-color" content="#24201f">
  <link rel="icon" type="image/svg+xml" href="/icons/agent.svg">
  <link rel="stylesheet" href="/daemon-themes.css">
  <script src="/daemon-appearance.js"></script>
  <title>Daemon</title>
  <style>
    :root { color-scheme: dark; font: 14px/1.6 'Segoe UI', Arial, sans-serif; color: var(--text); background: var(--background); }
    * { box-sizing: border-box; }
    html, body { margin: 0; width: 100%; height: 100%; overflow: hidden; }
    .visually-hidden { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0; }
    /* Focus: a bounded workspace with independent history and message scroll. */
    [hidden] { display: none !important; }
    button, input, textarea, select { font: inherit; }
    button { color: inherit; border: 1px solid transparent; border-radius: 5px; background: transparent; cursor: pointer; }
    header { display: flex; align-items: center; justify-content: space-between; }
    button:focus-visible, input:focus-visible, select:focus-visible, a:focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; }
    button:disabled { opacity: .5; cursor: wait; }
    a { color: var(--accent); }
    .brand { display: flex; align-items: center; gap: 9px; color: var(--text); font-size: 15px; font-weight: 600; letter-spacing: -.4px; }
    .mark { display: block; width: 26px; height: 26px; flex-shrink: 0; background: var(--brand-icon, url('/icons/agent.svg')) center / contain no-repeat; }
    .app { position: relative; display: grid; grid-template-columns: clamp(180px, var(--sidebar-width, 232px), min(480px, 45vw)) minmax(0, 1fr); width: 100%; height: 100vh; height: 100dvh; margin: 0; border: 0; background: var(--background); }
    .sidebar { position: relative; min-width: 0; display: flex; flex-direction: column; gap: 18px; min-height: 0; padding: 16px 14px 12px; border-right: 1px solid var(--line); background: var(--surface); container-type: inline-size; }
    .sidebar-resize { position: absolute; top: 0; right: -4px; bottom: 0; width: 8px; z-index: 5; cursor: col-resize; touch-action: none; }
    .sidebar-resize:hover, .sidebar-resize:focus-visible { background: color-mix(in srgb, var(--accent) 33%, transparent); }
    .sidebar .brand { padding-inline: 6px; }
    .reset, .connect { padding: 9px 12px; color: var(--text); background: var(--field); border: 1px solid var(--line); font-size: 12px; font-weight: 400; }
    .reset:hover:not(:disabled), .connect:hover:not(:disabled) { background: var(--selection); }
    .sidebar-actions { display: flex; }
    .sidebar-action { display: grid; place-items: center; flex: 0 0 44px; width: 44px; height: 44px; padding: 0; color: var(--muted); }
    .sidebar-action:hover:not(:disabled), .sidebar-action:focus-visible, .sidebar-action[aria-expanded="true"] { color: var(--accent); background: var(--field); }
    .new-chat { font-size: 22px; line-height: 1; }
    @container (width < 178px) {
      .sidebar > header { margin-inline: -8px; }
      .sidebar .brand { padding-inline: 0; gap: 5px; font-size: 13px; }
      .sidebar .mark { width: 22px; height: 22px; }
    }
    .search-label { display: block; }
    .search-label input { width: 100%; min-width: 0; padding: 9px 10px; border: 1px solid var(--line); border-radius: 5px; background: transparent; color: inherit; font-size: 12px; }
    .history { position: relative; overflow-y: auto; flex: 1; min-height: 0; }
    .history-group { color: var(--muted); font-size: 10px; font-weight: 500; margin: 18px 9px 6px; }
    .history-group:first-child { margin-top: 0; }
    .session { width: 100%; display: block; padding: 10px; text-align: left; font-size: 12px; overflow-wrap: anywhere; }
    .session:hover { background: var(--field); }
    .session-title { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow: hidden; }
    .session[aria-current="true"] { color: var(--accent); background: var(--selection); }
    .session small { display: block; color: var(--muted); font-size: 10px; margin-top: 3px; }
    .history-state { color: var(--muted); font-size: 12px; padding: 6px 9px; }
    .history-state.error { color: #efada5; }
    .account-area { position: relative; border-top: 1px solid var(--line); padding-top: 10px; }
    .account-row { display: flex; align-items: center; gap: 4px; }
    .app-version { display: block; padding: 2px 6px 0; color: var(--muted); font-size: 10px; overflow-wrap: anywhere; }
    .account-toggle { flex: 1; min-width: 0; display: flex; align-items: center; gap: 10px; padding: 8px 6px; text-align: left; font-size: 12px; }
    .account-toggle > span:last-child { min-width: 0; }
    .settings-button { display: grid; place-items: center; flex: 0 0 36px; height: 36px; color: var(--muted); }
    .settings-button:hover, .settings-button[aria-pressed="true"] { color: var(--accent); background: var(--field); }
    .avatar { display: grid; place-items: center; width: 30px; height: 30px; border-radius: 50%; background: #2c322e; color: var(--muted); }
    .account-toggle small { display: block; color: var(--muted); font-size: 10px; }
    #current-username { display: block; max-width: 140px; overflow: hidden; text-overflow: ellipsis; }
    .account-menu { position: absolute; z-index: 12; bottom: calc(100% + 8px); left: 0; width: 300px; max-width: calc(100vw - 28px); max-height: calc(100dvh - 100px); overflow-y: auto; padding: 16px; background: var(--field); border: 1px solid var(--line); border-radius: 7px; box-shadow: 0 12px 35px #0005; }
    .account-menu h2 { margin: 0 0 10px; font-size: 13px; font-weight: 600; }
    .account-menu .model-select { width: 100%; max-width: 100%; margin-bottom: 8px; }
    .provider-actions { display: flex; gap: 7px; flex-wrap: wrap; }
    .connection-status { margin: 0 0 12px; padding: 0; border: 0; color: var(--muted); font-size: 11px; overflow-wrap: anywhere; }
    .menu-error { margin: 8px 0; color: #efada5; font-size: 12px; }
    .settings-panel { position: relative; flex: 1; min-height: 0; overflow-y: auto; scrollbar-gutter: stable; padding: 30px; }
    .settings-content { max-width: 600px; margin: 0 auto; }
    .settings-content > p, .settings-card > p { color: var(--muted); font-size: 12px; }
    .settings-card { margin-top: 24px; padding: 22px; border: 1px solid var(--line); border-radius: 8px; background: var(--field); }
    .settings-card h2 { margin: 0 0 6px; font-size: 16px; font-weight: 500; }
    .settings-card label { display: block; margin: 16px 0 6px; font-size: 12px; }
    .settings-card input { display: block; width: 100%; padding: 10px 12px; color: inherit; background: var(--background); border: 1px solid var(--line); border-radius: 5px; }
    .theme-options { min-width: 0; margin: 12px 0 0; padding: 0; border: 0; display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 145px), 1fr)); gap: 6px 8px; }
    .theme-options label { display: flex; align-items: center; gap: 8px; margin: 0; min-width: 0; min-height: 44px; padding: 5px 8px; border: 1px solid var(--line); border-radius: 6px; cursor: pointer; }
    .theme-options label:has(:checked) { background: var(--selection); color: var(--accent); border-color: var(--accent); }
    .theme-options input { flex: 0 0 auto; width: 14px; height: 14px; margin: 0; padding: 0; accent-color: var(--accent); }
    .settings-card .send { margin: 16px 0 0; }
    #memory-card { overflow-wrap: anywhere; }
    #memory-card button, #memory-card select { min-height: 44px; }
    #memory-card .memory-toggle { display: flex; gap: 10px; align-items: center; min-height: 44px; }
    #memory-enabled { width: 18px; height: 18px; margin: 0; flex: 0 0 18px; accent-color: var(--accent); }
    #memory-content { display: block; width: 100%; max-width: 100%; min-height: 100px; resize: vertical; padding: 10px 12px; border: 1px solid var(--line); border-radius: 5px; background: var(--background); color: inherit; font: inherit; }
    #memory-category { width: 100%; background: var(--background); }
    #memory-form { margin-top: 20px; padding-top: 12px; border-top: 1px solid var(--line); }
    .memory-entry { padding: 16px 0; border-bottom: 1px solid var(--line); }
    .memory-entry h3 { font-size: 12px; margin: 0 0 8px; }
    .memory-fact { font-size: 13px; white-space: pre-wrap; overflow-wrap: anywhere; }
    .message.user .sender { position: relative; gap: 4px; }
    .reply-action { position: relative; display: inline-grid; place-items: center; width: 44px; height: 44px; flex: 0 0 44px; margin: -10px 0; padding: 0; color: var(--muted); }
    .reply-action:hover, .reply-action:focus-visible, .reply-action[data-copied] { color: var(--accent); }
    .reply-action svg { width: 17px; height: 17px; }
    .reply-action .reply-check, .reply-action[data-copied] .reply-copy-icon { display: none; }
    .reply-action[data-copied] .reply-check { display: inline; }
    .reply-tooltip { position: absolute; z-index: 15; top: 100%; left: 50%; transform: translateX(-50%); padding: 5px 8px; border: 1px solid var(--line); border-radius: 5px; background: #252a27; color: #e1e6e2; font-size: 11px; font-weight: 500; white-space: nowrap; pointer-events: none; visibility: hidden; }
    .reply-action:focus-visible .reply-tooltip, .reply-action[data-mouse-hover] .reply-tooltip, .reply-action[data-copy-failed] .reply-tooltip { visibility: visible; }
    .message-actions-toggle { width: 44px; height: 44px; margin: -10px 0; flex: 0 0 44px; color: var(--muted); font-size: 20px; }
    .message-actions-toggle:hover { color: var(--accent); background: var(--field); }
    .message-action-menu { position: absolute; z-index: 15; top: calc(100% + 10px); right: 0; width: 210px; max-width: calc(100vw - 70px); padding: 5px; background: #252a27; border: 1px solid var(--line); border-radius: 7px; box-shadow: 0 8px 24px #0005; }
    .message-action-menu button { display: block; width: 100%; min-height: 44px; padding: 9px; text-align: left; font-size: 12px; }
    .message-action-menu button:hover { background: var(--field); }
    #memory-suggestion-dialog { width: min(560px, calc(100vw - 32px)); max-width: calc(100vw - 32px); max-height: calc(100dvh - 40px); padding: 22px; overflow-y: auto; overflow-wrap: anywhere; color: #e1e6e2; background: #252a27; border: 1px solid var(--line); border-radius: 10px; }
    #memory-suggestion-dialog::backdrop { background: #0008; }
    #memory-suggestion-dialog h2 { margin: 0 0 10px; font-size: 18px; font-weight: 500; }
    #memory-suggestion-dialog p, #memory-suggestion-dialog label { font-size: 12px; }
    #memory-suggestion-dialog textarea { width: 100%; min-width: 0; max-width: 100%; min-height: 76px; resize: vertical; padding: 10px; border: 1px solid var(--line); border-radius: 5px; background: #202322; color: inherit; font: inherit; font-size: 13px; }
    .memory-suggestion-row { display: grid; grid-template-columns: 44px minmax(0, 1fr); margin: 14px 0; }
    .memory-suggestion-choice { display: grid; place-items: center; min-height: 44px; align-self: start; }
    .memory-suggestion-select { width: 18px; height: 18px; accent-color: var(--accent); }
    .memory-suggestion-row small { grid-column: 2; color: var(--muted); font-size: 11px; }
    .memory-suggestion-actions { position: sticky; bottom: -22px; display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 8px; padding: 14px 0; background: #252a27; }
    .memory-suggestion-actions button, .memory-saved-confirmation button { min-height: 44px; }
    .memory-saved-confirmation { margin-top: 12px; font-size: 12px; color: var(--muted); overflow-wrap: anywhere; }
    @media (max-width: 640px) {
      #memory-suggestion-dialog { position: fixed; inset: auto 0 0; margin: 0; width: 100%; max-width: 100%; max-height: 85dvh; border-radius: 14px 14px 0 0; padding: 20px 16px max(20px, env(safe-area-inset-bottom)); }
      .memory-suggestion-actions { bottom: -20px; padding-bottom: max(14px, env(safe-area-inset-bottom)); }
    }
    #run-memory .memory-fact { font-size: 12px; }
    .connection-heading { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 12px; margin-bottom: 6px; }
    .connection-heading h2 { margin: 0; }
    .connection-refresh { display: inline-flex; align-items: center; gap: 7px; min-height: 32px; padding: 4px 10px; border: 1px solid #45513f; border-radius: 20px; color: var(--accent); }
    .connection-refresh:has(.off) { border-color: var(--line); color: var(--muted); }
    .connection-refresh:has(.warning) { border-color: #5c513b; color: #dfc38e; }
    .connection-refresh:hover:not(:disabled) { border-color: var(--accent); background: var(--selection); }
    .connection-refresh svg { width: 13px; height: 13px; flex-shrink: 0; }
    .connection-refresh[aria-busy="true"] svg { animation: connection-refresh 1s linear infinite; }
    @keyframes connection-refresh { to { transform: rotate(360deg); } }
    @media (prefers-reduced-motion: reduce) { .connection-refresh[aria-busy="true"] svg { animation: none; } }
    @media (max-width: 480px) { .connection-refresh { min-height: 44px; } }
    .connection-badge { display: inline-flex; align-items: center; gap: 6px; white-space: nowrap; font-size: 11px; color: var(--accent); }
    .connection-badge::before { content: ''; width: 5px; height: 5px; border-radius: 50%; background: currentColor; }
    .connection-badge.warning { color: #dfc38e; }
    .connection-badge.off { color: var(--muted); }
    .connection-setup { margin-top: 14px; font-size: 12px; }
    .connection-setup .setup-lead { margin: 0 0 4px; font-size: 14px; font-weight: 500; }
    .connection-setup p { margin: 8px 0; }
    .connection-setup .setup-intro, .connection-setup li > span, .connection-setup .setup-return { color: var(--muted); }
    .connection-setup ol { list-style: none; padding: 0; margin: 20px 0; counter-reset: setup-step; }
    .connection-setup li { position: relative; padding-left: 31px; margin: 15px 0; counter-increment: setup-step; }
    .connection-setup li::before { content: counter(setup-step); position: absolute; left: 0; top: 0; width: 21px; height: 21px; border: 1px solid #475249; border-radius: 50%; color: var(--accent); font-size: 11px; text-align: center; line-height: 19px; }
    .connection-setup strong { font-weight: 500; }
    .connection-setup li > span { display: block; margin-top: 2px; }
    .connection-setup .setup-return { border-top: 1px solid var(--line); padding-top: 15px; }
    .connection-help { margin-top: 17px; font-size: 12px; color: var(--muted); }
    .connection-help summary { cursor: pointer; width: fit-content; padding: 4px 0; }
    .connection-help p { margin: 8px 0 0; }
    .settings-card #account-select { display: block; width: 100%; max-width: 100%; min-height: 40px; margin-bottom: 14px; font-size: 12px; background: var(--background); }
    .settings-card .connection-status { margin: 14px 0 3px; color: inherit; font-size: 12px; }
    .connection-detail { margin: 0; color: var(--muted); font-size: 11px; }
    .local-connection-address { display: flex; align-items: center; gap: 12px; margin-top: 14px; padding: 8px 10px; border: 1px solid var(--line); border-radius: 5px; background: #202322; }
    .local-connection-address > div { flex: 1; min-width: 0; }
    .local-connection-address code { display: block; overflow-wrap: anywhere; font-size: 12px; user-select: all; }
    .local-connection-address button { min-height: 44px; flex-shrink: 0; }
    #local-connection-config-error { margin-top: 12px; color: #dfc38e; }
    .settings-card .provider-actions { margin-top: 18px; gap: 8px; align-items: center; }
    .settings-card .provider-actions .send { margin: 0; }
    .danger { color: #efada5; }
    .provider-actions .danger { margin-left: auto; background: transparent; }
    .settings-card .provider-actions.with-guidance { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 0 12px; align-items: start; }
    .with-guidance > .connection-help { display: contents; }
    .with-guidance > .connection-help::details-content { display: contents; }
    .with-guidance > .connection-help > summary { grid-column: 1; grid-row: 1; display: flex; align-items: center; gap: 7px; width: 100%; min-height: 44px; padding: 9px 0; list-style: none; }
    .with-guidance > .connection-help > summary::-webkit-details-marker { display: none; }
    .with-guidance > .connection-help > summary::before { content: '›'; font-size: 17px; line-height: 1; flex: none; }
    .with-guidance > .connection-help[open] > summary::before { transform: rotate(90deg); }
    .with-guidance > .connection-help > summary:focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; }
    .with-guidance > .connection-help > div { grid-column: 1 / -1; grid-row: 2; padding-top: 6px; }
    .with-guidance > .connection-help:not([open]) > div { display: none; }
    .with-guidance > .danger { grid-column: 2; grid-row: 1; min-height: 44px; }

    #provider-feedback { margin: 14px 0 0; color: var(--accent); font-size: 12px; }
    #provider-feedback.warning { color: #dfc38e; }
    #research-settings-card { overflow-wrap: anywhere; }
    #research-settings-card button, #research-key-remove-dialog button { min-height: 44px; }
    .research-key-field { position: relative; display: flex; min-width: 0; }
    .research-key-field input { min-width: 0; min-height: 44px; padding-right: 66px; }
    #research-key-show { position: absolute; right: 2px; top: 0; padding: 0 10px; color: var(--muted); }
    .research-settings-actions { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-top: 16px; }
    #research-settings-card .send { margin: 0; }
    .research-settings-notice { margin-top: 16px; padding: 12px; border: 1px solid #3c493e; border-radius: 5px; background: #232d26; color: var(--muted); font-size: 12px; }
    .research-saved { margin-top: 18px; padding: 12px; border: 1px solid var(--line); border-radius: 5px; background: #202322; }
    #research-key-suffix { font: 13px Consolas, monospace; }
    #research-key-error:empty, #research-key-feedback:empty { display: none; }
    #research-settings-card .connection-help summary { min-height: 44px; }
    .research-usage { margin-top: 20px; padding-top: 18px; border-top: 1px solid var(--line); font-size: 12px; }
    .research-usage h3, .research-usage h4 { margin: 0; font-size: 13px; font-weight: 500; }
    .research-usage-heading { display: flex; justify-content: space-between; gap: 12px; align-items: baseline; }
    .research-usage-heading > span, .research-usage p { color: var(--muted); font-size: 11px; }
    .research-usage-window { margin-top: 16px; }
    .research-usage-number { display: flex; flex-wrap: wrap; align-items: baseline; gap: 8px; margin-top: 8px; }
    .research-usage-number strong { font-size: 32px; line-height: 1.2; font-weight: 500; letter-spacing: -1px; font-variant-numeric: tabular-nums; }
    .research-usage-number span { color: var(--muted); }
    .research-usage-track { height: 6px; margin: 13px 0 8px; overflow: hidden; background: #39413b; border-radius: 4px; }
    .research-usage-fill { height: 100%; background: var(--accent); border-radius: 4px; }
    .research-usage-stats { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 4px 12px; color: var(--muted); font-size: 11px; font-variant-numeric: tabular-nums; }
    .research-usage-window.warning .research-usage-number strong { color: #dfc38e; }
    .research-usage-window.warning .research-usage-fill { background: #dfc38e; }
    .research-usage-window .research-usage-notice { padding: 10px 12px; border-left: 2px solid #dfc38e; background: #353126; color: #dfc38e; }
    .research-usage-footer { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 10px 16px; margin-top: 15px; padding-top: 13px; border-top: 1px solid var(--line); }
    .research-usage-footer > span { color: var(--muted); font-size: 11px; }
    .research-usage-footer a { display: inline-flex; align-items: center; min-height: 44px; border-radius: 5px; text-decoration: none; }
    .research-usage .connection-help { margin-top: 16px; }
    .research-budget-fields { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 12px; margin-top: 14px; }
    .research-budget-fields label { display: block; margin: 0; min-width: 0; font-size: 12px; }
    #research-budget-form input:not([type="checkbox"]), #research-budget-form select { display: block; width: 100%; min-width: 0; min-height: 44px; margin-top: 6px; padding: 8px 10px; border: 1px solid #465049; border-radius: 5px; background: #202322; color: inherit; font: inherit; }
    .research-budget-toggle { display: flex; justify-content: space-between; gap: 16px; align-items: center; }
    #research-budget-enabled { appearance: none; position: relative; width: 44px; height: 44px; flex: none; margin: 0; border: 0; background: transparent; cursor: pointer; }
    #research-budget-enabled::before { content: ''; position: absolute; top: 10px; left: 2px; width: 40px; height: 24px; border-radius: 14px; background: #465049; }
    #research-budget-enabled::after { content: ''; position: absolute; top: 14px; left: 6px; width: 16px; height: 16px; border-radius: 50%; background: #e1e6e2; }
    #research-budget-enabled:checked::before { background: var(--accent); }
    #research-budget-enabled:checked::after { left: 22px; background: #202322; }
    #research-budget-enabled:disabled { opacity: .5; cursor: default; }
    #research-budget-enabled:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
    #research-budget-form { margin-top: 18px; padding-top: 16px; border-top: 1px solid var(--line); }
    #research-budget-feedback { margin: 0; }
    #research-budget-notice:not(:empty) { padding: 10px 12px; border-left: 2px solid #dfc38e; background: #353126; color: #dfc38e; }
    #research-budget-provider { border-top: 1px solid var(--line); padding-top: 12px; }
    @media (max-width: 420px) { .research-budget-fields { grid-template-columns: minmax(0, 1fr); } .research-usage-heading { flex-wrap: wrap; gap: 4px 12px; } }
    .security-toggle { display: flex; align-items: center; justify-content: space-between; width: 100%; padding: 0; text-align: left; }
    .security-toggle h2 { margin: 0; }
    .security-copy { margin: 7px 0 0; }
    .connection-dialog { width: 420px; max-width: calc(100% - 32px); max-height: calc(100dvh - 32px); overflow-y: auto; padding: 24px; border: 1px solid #465049; border-radius: 8px; background: var(--field); color: #e1e6e2; }
    .connection-dialog::backdrop { background: #0009; }
    .connection-dialog h2 { margin: 0 0 12px; font-size: 16px; font-weight: 500; }
    .connection-dialog p { font-size: 12px; color: var(--muted); overflow-wrap: anywhere; }
    .connection-dialog label { display: block; margin: 16px 0 6px; font-size: 12px; }
    .connection-dialog input { display: block; width: 100%; min-height: 44px; padding: 10px 12px; color: inherit; background: #202322; border: 1px solid var(--line); border-radius: 5px; }
    .connection-dialog .menu-error { color: #efada5; }
    .dialog-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
    #password-status { margin: 12px 0 0; font-size: 12px; color: var(--accent); }
    #password-status.error { color: #efada5; }
    #settings-title { margin: 0; font-size: 13px; font-weight: 500; }
    .workspace { display: flex; flex-direction: column; min-width: 0; min-height: 0; }
    .workspace-header { min-height: 65px; padding: 12px 30px; border-bottom: 1px solid var(--line); display: none; justify-content: flex-start; gap: 12px; }
    .workspace-header:has(#settings-title:not([hidden])) { display: flex; }
    .sidebar-toggle, .sidebar-backdrop { display: none; }
    .messages { position: relative; flex: 1; min-height: 0; overflow-y: auto; padding: 34px max(24px, calc((100% - 740px) / 2)); scroll-behavior: auto; }
    .welcome { max-width: 540px; margin: clamp(25px, 12vh, 130px) auto 0; text-align: left; }
    .welcome h1 { margin: 0 0 8px; font-size: clamp(24px, 3vw, 32px); font-weight: 450; letter-spacing: -.8px; }
    .welcome p { color: var(--muted); font-size: 13px; }
    .message { width: 100%; max-width: 740px; min-width: 0; padding: 0; margin: 0 auto 30px; border: 0; border-radius: 0; background: transparent; }
    .message.user { width: fit-content; max-width: 86%; margin-right: 0; margin-left: auto; }
    .sender { display: flex; align-items: center; gap: 8px; margin-bottom: 10px; font-size: 11px; color: var(--muted); font-weight: 500; text-transform: none; letter-spacing: 0; }
    .message.user .sender { justify-content: flex-end; margin-bottom: 7px; }
    .message.user .message-text { padding: 12px 17px; color: var(--text); background: var(--selection); border: 1px solid var(--line); border-radius: 12px 12px 3px 12px; }
    .message.assistant .sender { color: var(--text); font-weight: 600; }
    .message.assistant .sender::before { content: ''; display: block; width: 21px; height: 21px; flex: none; background: var(--brand-icon, url('/icons/agent.svg')) center / contain no-repeat; }
    .message-text { font-size: 14px; line-height: 1.75; white-space: pre-wrap; overflow-wrap: anywhere; }
    .message.assistant .message-text { white-space: normal; }
    .message-text p { margin: 0 0 15px; white-space: pre-wrap; }
    .message-text h2, .message-text h3, .message-text h4 { margin: 23px 0 9px; font-size: 15px; line-height: 1.5; font-weight: 600; letter-spacing: -.15px; }
    .message-text h3, .message-text h4 { font-size: 14px; }
    .message-text ul, .message-text ol { margin: 0 0 17px; padding-left: 21px; }
    .message-text li { margin: 7px 0; padding-left: 3px; white-space: pre-wrap; }
    .message-text strong { color: #eef2ee; font-weight: 600; }
    .message-text code { font: 12px/1.65 Consolas, monospace; background: var(--surface); padding: 2px 5px; border-radius: 4px; }
    .message-text pre { max-width: 100%; overflow-x: auto; padding: 14px 16px; margin: 16px 0; border: 1px solid var(--line); border-radius: 6px; background: var(--surface); white-space: pre; overflow-wrap: normal; }
    .message-text pre code { padding: 0; border-radius: 0; }
    .message-text blockquote { margin: 16px 0; padding: 0 16px; border-left: 2px solid #56645a; color: var(--muted); white-space: pre-wrap; }
    .message-table-scroll { max-width: 100%; overflow-x: auto; margin: 16px 0; border: 1px solid var(--line); border-radius: 6px; }
    .message-table-scroll table { width: 100%; border-collapse: collapse; line-height: 1.55; }
    .message-table-scroll th, .message-table-scroll td { min-width: 8.5rem; padding: 8px 12px; vertical-align: top; text-align: start; }
    .message-table-scroll th { color: #eef2ee; background: #262b28; font-weight: 600; }
    .message-table-scroll tbody tr { border-top: 1px solid var(--line); }
    .message-text > :first-child { margin-top: 0; }
    .message-text > :last-child { margin-bottom: 0; }

    .research-card { width: fit-content; max-width: calc(100% - 28px); margin: 8px 0 0 28px; padding: 12px; border: 1px solid #46554a; border-radius: 8px; background: #242a26; overflow-wrap: anywhere; }
    .research-card h2 { font-size: 15px; font-weight: 650; margin: 0; }
    .research-card dl { margin: 6px 0 0; }
    .research-card dt { color: var(--muted); font-size: 11px; margin-bottom: 2px; }
    .research-card dd { margin: 0; white-space: pre-wrap; font-size: 12px; }
    .research-card code { font-family: ui-monospace, Consolas, monospace; }
    .research-actions { display: flex; flex-wrap: wrap; gap: 6px; align-items: center; }
    .research-card .research-actions { margin-top: 10px; }
    .research-actions button, .research-settings-grant button { min-height: 44px; font-size: 12px; }
    .research-split { position: relative; display: inline-flex; }
    .research-split > button { background: var(--accent); color: #192219; font-weight: 650; border-radius: 6px 0 0 6px; }
    .research-split > button:hover:not(:disabled) { background: #c7e3ba; }
    .research-split > button:focus-visible { z-index: 2; }
    #research-approve { min-width: 104px; padding: 7px 12px; }
    #research-scope-toggle { width: 44px; padding: 0; border-radius: 0 6px 6px 0; border-left: 1px solid #19221944; }
    #research-scope-toggle svg { vertical-align: middle; }
    .research-scope-options { position: absolute; z-index: 3; top: calc(100% + 5px); left: 0; width: 152px; padding: 4px; border: 1px solid #536357; border-radius: 6px; background: #252d27; box-shadow: 0 8px 20px #0005; }
    .research-scope-options button { display: flex; align-items: center; justify-content: space-between; width: 100%; border-radius: 4px; padding: 6px 8px; }
    .research-scope-options button:hover, .research-scope-options button:focus-visible { background: #343f36; }
    .research-scope-options button[aria-pressed="true"] { color: var(--accent); }
    .research-scope-options button[aria-pressed="true"]::after { content: '✓'; }
    .message:has(.research-scope-options:not([hidden])) { padding-bottom: 105px; }
    #research-scope { margin-bottom: 8px; }
    .chat-thread:has(#research-consent:not([hidden])) #research-scope { display: none; }

    #research-feedback, #research-control-feedback { font-size: 12px; margin: 7px 0 0; overflow-wrap: anywhere; }
    #research-feedback:empty, #research-control-feedback:empty, #permissions-error:empty { display: none; }
    #permissions-list { padding: 0; margin: 0; list-style: none; }
    .research-settings-grant { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 5px 0; border-top: 1px solid var(--line); overflow-wrap: anywhere; }
    @media (max-width: 660px) { .research-card { margin-left: 0; max-width: 100%; } }
    .composer-wrap { width: 100%; max-width: 796px; margin: 0 auto; padding: 10px 28px 18px; border: 0; }
    .notice { min-height: 18px; color: var(--muted); font-size: 11px; margin: 0 0 8px; }
    .notice.error { color: #efada5; }
    .composer { position: relative; display: flex; flex-wrap: wrap; align-items: center; gap: 10px; padding: 12px; border: 1px solid var(--line); border-radius: 8px; background: var(--field); box-shadow: none; }
    textarea { width: 100%; flex: 1 0 100%; min-width: 0; min-height: 42px; max-height: min(400px, 45dvh); padding: 3px 32px 3px 3px; border: 0; resize: none; outline: none; color: inherit; background: transparent; }
    .composer-resize { position: absolute; top: 0; right: 0; display: flex; align-items: flex-start; justify-content: flex-end; width: 44px; height: 44px; padding: 0; color: #7f8b82; cursor: nesw-resize; touch-action: none; }
    .composer-resize svg { margin: 8px 8px 0 0; }
    .composer-resize:hover, .composer-resize:focus-visible { color: var(--accent); }
    textarea::placeholder { color: var(--muted); }
    .model-select { min-width: 0; max-width: min(70%, 300px); padding: 6px 8px; border: 1px solid var(--line); border-radius: 5px; background: var(--field); color: #c5cec7; font-size: 11px; }
    .send { margin-left: auto; min-width: 54px; padding: 7px 12px; border-radius: 5px; background: var(--accent); color: var(--on-accent); font-size: 12px; font-weight: 600; }
    .send:hover:not(:disabled) { background: color-mix(in srgb, var(--accent) 86%, white); }
    .hint { margin: 7px 0 0; color: var(--muted); font-size: 10px; text-align: center; }
    .chat-layout { display: flex; position: relative; flex: 1; min-height: 0; min-width: 0; }
    .chat-thread { display: flex; flex-direction: column; flex: 1; min-width: 0; min-height: 0; }

    .run-inspector { display: flex; flex-direction: column; flex: 0 0 430px; max-width: 44%; min-width: 0; min-height: 0; background: #1b1f1c; border-left: 1px solid #3c453f; }
    .run-heading { display: flex; justify-content: space-between; gap: 8px; align-items: center; padding: 12px 17px 5px; }
    .run-heading > div { display: flex; align-items: center; flex-wrap: wrap; gap: 9px; }
    .run-heading h2 { font-size: 13px; font-weight: 600; margin: 0; }
    .run-state { display: inline-flex; align-items: center; gap: 5px; color: var(--muted); font-size: 10px; }
    .run-state::before { content: ''; width: 5px; height: 5px; border-radius: 50%; background: currentColor; }
    .run-state.completed { color: var(--accent); }
    .run-state.failed, .run-state.interrupted { color: #efada5; }
    .run-state.running { color: #dfc38e; }
    .run-close { min-width: 36px; min-height: 36px; font-size: 20px; line-height: 1; padding: 0; color: var(--muted); }
    .run-meta { padding: 0 17px 11px; color: var(--muted); font-size: 10px; overflow-wrap: anywhere; }
    .run-tabs { display: flex; gap: 20px; padding: 0 17px; border-bottom: 1px solid var(--line); }
    .run-tabs button { min-height: 40px; border-radius: 0; border-bottom: 2px solid transparent; padding: 6px 0; color: var(--muted); font-size: 12px; }
    .run-tabs button[aria-selected="true"] { color: var(--accent); border-bottom-color: var(--accent); }
    .run-scroll { flex: 1; min-height: 0; overflow-y: auto; padding: 17px; position: relative; }
    .run-caption { margin: 0 0 15px; font-size: 11px; color: var(--muted); }
    .run-panel-heading { display: flex; justify-content: space-between; align-items: center; gap: 8px 12px; margin-bottom: 12px; }
    .run-panel-heading .run-caption { margin: 0; }
    .run-panel-copy { display: grid; place-items: center; isolation: isolate; flex: none; width: 44px; height: 44px; padding: 0; color: var(--accent); }
    .run-panel-copy svg, .run-panel-copy::before { grid-area: 1 / 1; pointer-events: none; }
    .run-panel-copy svg { width: 17px; height: 17px; z-index: 1; }
    .run-panel-copy::before { content: ''; width: 24px; height: 24px; border-radius: 5px; background: #354b3a; }
    .run-panel-copy:not(:disabled):hover .run-copy-glyph { color: #d3e7d7; }
    .run-panel-copy::before, .run-copy-glyph, .run-copy-check { transition: opacity 780ms cubic-bezier(.25,.1,.3,1); }
    .run-panel-copy::before, .run-copy-check, .run-panel-copy[data-copied] .run-copy-glyph { opacity: 0; }
    .run-panel-copy[data-copied]::before, .run-panel-copy[data-copied] .run-copy-check { opacity: 1; }
    .run-panel-copy[data-copied]::before, .run-panel-copy[data-copied] .run-copy-glyph, .run-panel-copy[data-copied] .run-copy-check,
    .run-panel-copy:disabled::before, .run-panel-copy:disabled .run-copy-glyph, .run-panel-copy:disabled .run-copy-check { transition: none; }
    @media (prefers-reduced-motion: reduce) {
      .run-panel-copy::before, .run-copy-glyph, .run-copy-check { transition: none; }
    }
    .run-panel-copy-status { color: #dfc38e; font-size: 11px; }
    .run-feedback { margin-bottom: 15px; color: #dfc38e; font-size: 12px; }
    .run-feedback p { margin: 0 0 7px; }
    .run-inspector dl { margin: 0 0 18px; }
    .run-inspector dl > div { display: grid; grid-template-columns: 112px minmax(0, 1fr); gap: 12px; padding: 7px 0; border-bottom: 1px solid #2c332e; font-size: 12px; }
    .run-inspector dt { color: var(--muted); }
    .run-inspector dd { margin: 0; overflow-wrap: anywhere; }
    .run-inspector h3 { margin: 17px 0 9px; font-size: 11px; font-weight: 600; }
    .run-block { padding: 12px; border: 1px solid var(--line); border-radius: 5px; margin: 0 0 12px; background: #202522; white-space: pre-wrap; overflow-wrap: anywhere; font-size: 12px; }
    .run-inspector pre { font: 11px/1.65 Consolas, monospace; white-space: pre-wrap; overflow-wrap: anywhere; margin: 0 0 15px; padding: 12px; border: 1px solid var(--line); border-radius: 5px; background: #151916; }
    .run-inspector summary { min-height: 36px; cursor: pointer; color: var(--accent); font-size: 12px; padding: 6px 0; }
    .run-inspector summary:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
    .run-event { position: relative; display: grid; grid-template-columns: 22px minmax(0, 1fr); gap: 9px; padding-bottom: 19px; }
    .run-event:not(:last-child)::before { content: ''; position: absolute; left: 10px; width: 1px; top: 23px; bottom: 3px; background: #3a453c; }
    .run-event-mark { display: grid; place-items: center; width: 21px; height: 21px; border: 1px solid #465543; border-radius: 50%; color: var(--accent); font-size: 11px; }
    .run-event.failed .run-event-mark { color: #efada5; border-color: #78514b; }
    .run-event.running .run-event-mark { color: #dfc38e; border-color: #665d44; }
    .run-event-title { font-size: 12px; font-weight: 500; }
    .run-event-detail, .run-event-time { color: var(--muted); font-size: 11px; overflow-wrap: anywhere; }
    .run-event-time { margin-top: 3px; font-size: 10px; }
    .run-event button { min-height: 30px; padding: 3px 0; color: var(--accent); font-size: 11px; }
    .run-footer { padding: 10px 17px; border-top: 1px solid var(--line); color: var(--muted); font-size: 10px; }
    @media (max-width: 1000px) {
      .run-inspector { position: absolute; inset: 0; z-index: 8; max-width: none; width: 100%; border-left: 0; }
    }
    @media (max-width: 700px) {
      .run-close, .run-tabs button, .run-inspector summary, .run-event button { min-height: 44px; }
      .run-close { min-width: 44px; }
      .run-heading { padding: 8px 14px 4px; }
      .run-scroll { padding: 14px; }
      .run-tabs { padding: 0 14px; }
      .run-inspector dl > div { grid-template-columns: 90px minmax(0, 1fr); gap: 10px; font-size: 11px; }
    }
    .auth-gate { width: 100%; height: 100vh; height: 100dvh; margin: 0; padding: 0; border: 0; border-radius: 0; background: var(--background); display: flex; flex-direction: column; overflow-y: auto; }
    .auth-header { min-height: 90px; padding: 20px 44px; border: 0; }
    .auth-loading-center { flex: 1; display: grid; place-items: center; padding: 24px 24px 100px; }
    .auth-loading-status { display: flex; flex-direction: column; align-items: center; gap: 16px; }
    .auth-loading-status p { margin: 0; color: var(--muted); font-size: 13px; }
    .auth-loading-spinner { width: 22px; height: 22px; border: 2px solid #39413c; border-top-color: var(--accent); border-radius: 50%; animation: auth-loading-spin 1s linear infinite; }
    @keyframes auth-loading-spin { to { transform: rotate(360deg); } }
    @media (prefers-reduced-motion: reduce) { .auth-loading-spinner { animation: none; border-right-color: var(--accent); } }
    @media (max-width: 600px) {
      #auth-loading .auth-header { padding: 20px 24px; min-height: 80px; }
      .auth-loading-center { padding-bottom: 80px; }
    }

    .auth-center { flex: 1; display: grid; place-items: center; padding: 30px 24px; }
    .auth-content { width: min(360px, 100%); }
    .auth-content h1 { margin: 0 0 8px; font-size: 32px; line-height: 1.3; font-weight: 450; letter-spacing: -1px; }
    #auth-intro { margin: 0 0 32px; color: var(--muted); font-size: 13px; }
    .auth-content label { display: block; margin: 18px 0 8px; font-size: 12px; }
    .auth-gate input { margin: 0; width: 100%; padding: 11px 12px; color: inherit; background: var(--field); border: 1px solid var(--line); border-radius: 5px; font-size: 13px; }
    .password-field { position: relative; }
    .password-field input { padding-right: 65px; }
    .auth-gate #toggle-password { position: absolute; right: 4px; top: 3px; bottom: 3px; padding: 5px 9px; background: transparent; color: var(--muted); font-size: 11px; font-weight: 400; }
    #password-hint { color: var(--muted); font-size: 11px; margin: 7px 0; }
    .auth-error { min-height: 20px; margin: 14px 0 8px; color: #efada5; font-size: 12px; }
    .auth-gate #account-submit { width: 100%; min-height: 44px; background: var(--accent); color: #1c281a; font-size: 13px; font-weight: 600; border-radius: 5px; }
    .auth-switch { margin: 24px 0 0; text-align: center; color: var(--muted); font-size: 12px; }
    .auth-gate #toggle-account-mode { padding: 4px; background: none; color: var(--accent); font-weight: 400; font-size: 12px; }

    @media (max-width: 700px) {
      .app { display: block; }
      .sidebar-resize { display: none; }
      .workspace { height: 100%; }
      .sidebar { display: none; position: absolute; inset: 0 auto 0 0; width: 268px; max-width: calc(100% - 56px); z-index: 20; }
      .app.sidebar-open .sidebar { display: flex; }
      .sidebar-toggle { display: block; min-width: 44px; min-height: 44px; font-size: 20px; }
      .app.sidebar-open .sidebar-backdrop { display: block; position: absolute; inset: 0; z-index: 19; width: 100%; border: 0; border-radius: 0; background: #0008; }
      .workspace-header { display: flex; min-height: 60px; padding: 8px 12px; }
      .messages { padding: 24px 21px; }
      .settings-panel { padding: 22px 18px; }
      .settings-card { padding: 18px; }
      .settings-button { flex-basis: 44px; height: 44px; }
      .settings-panel button, .settings-panel select, .connection-dialog button { min-height: 44px; }
      .composer-wrap { padding: 8px 14px 12px; }
      .session, .account-toggle { min-height: 44px; }
      .account-menu button, .account-menu select { min-height: 44px; }
      .auth-header { min-height: 75px; padding: 18px 25px; }
      .auth-center { padding: 20px 25px; }
    }
    @media (prefers-reduced-motion: reduce) { * { scroll-behavior: auto !important; } }
    .usage-subsection { border-top:1px solid var(--line); padding-top:20px; margin-top:16px; font-size:12px; overflow-wrap:anywhere; }
    .usage-heading { display:flex; align-items:center; justify-content:space-between; flex-wrap:wrap; gap:12px; }
    .usage-heading h3 { margin:0; font-size:14px; font-weight:500; }
    .usage-subsection p, .usage-help { color:var(--muted); font-size:11px; }
    .allowance-tools { display:flex; align-items:center; justify-content:flex-end; flex-wrap:wrap; gap:8px; margin-left:auto; }
    #usage-refresh { min-width:44px; padding:8px; border:0; background:transparent; }
    #usage-refresh svg { width:16px; height:16px; }
    #usage-badge::before { content:none; }
    .usage-footer, .usage-actions { display:flex; align-items:center; justify-content:space-between; flex-wrap:wrap; gap:12px; margin-top:14px; }
    #disconnect-chatgpt, .usage-subsection button, .usage-subsection a, .device-panel button, .device-panel a { min-height:44px; }
    .usage-footer .danger { background:transparent; }
    .usage-help { margin-top:12px; }
    .usage-help summary { cursor:pointer; padding:6px 0; }
    .quota-window { margin:14px 0; }
    .quota-summary { display:flex; justify-content:space-between; align-items:baseline; flex-wrap:wrap; gap:2px 8px; }
    .quota-label { display:flex; flex-wrap:wrap; align-items:baseline; gap:4px; min-width:0; }
    .quota-label strong { font-size:12px; font-weight:500; color:var(--accent); }
    .quota-track { height:6px; border-radius:3px; background:#39403b; margin:8px 0 5px; overflow:hidden; }
    .quota-fill { height:100%; background:var(--accent); }
    .quota-reset, #usage-updated { font-size:10px; color:var(--muted); }
    .quota-reset { text-align:right; flex-shrink:0; }
    .usage-stale .quota-fill { background:#7b877d; }
    .device-panel { margin:14px 0; padding:14px; border:1px solid var(--line); border-radius:5px; background:#202322; font-size:12px; overflow-wrap:anywhere; }
    .device-panel p { color:var(--muted); font-size:11px; }
    .device-code { display:flex; align-items:center; justify-content:space-between; flex-wrap:wrap; gap:8px; }
    .device-code code { font:18px/1.5 Consolas,monospace; letter-spacing:1px; user-select:all; }
    #usage-verification { display:inline-flex; align-items:center; }
    #usage-error, #usage-confirm-error { color:#efada5; }
    .usage-history-trigger { font-size:11px; color:var(--muted); white-space:nowrap; }
    .allowance-actions { display:flex; align-items:flex-start; flex-wrap:wrap; gap:4px 14px; margin-top:8px; }
    .allowance-actions .usage-help { margin-top:0; }
    .allowance-actions summary { min-height:44px; padding:13px 0; }
    .allowance-actions p { max-width:42ch; margin:0 0 5px; }
    #reset-panel { padding-top:14px; }
    #reset-panel .usage-heading { margin-bottom:9px; }
    #resets { display:flex; align-items:center; gap:7px; font-weight:600; }
    #resets svg { width:17px; height:17px; color:var(--accent); }
    #use-reset, #confirm-reset { margin:0; min-height:44px; }
    .reset-balance-card { border:1px solid #48564a; border-radius:6px; background:#202722; padding:11px 12px; }
    #reset-balance { margin:0; color:#dce8dc; font-size:13px; font-weight:600; }
    #reset-count { margin-right:3px; font-size:22px; line-height:1.1; color:var(--accent); font-variant-numeric:tabular-nums; }
    #reset-details-note { margin:6px 0 0; }
    #reset-expirations { margin:8px 0 0; padding:7px 0 0; border-top:1px solid #3b473d; list-style:none; }
    #reset-expirations li { display:flex; justify-content:space-between; align-items:baseline; flex-wrap:wrap; gap:2px 12px; padding:2px 0; }
    #reset-expirations time { color:#d5ded7; }
    #reset-history { margin-top:8px; }
    #reset-history summary { display:flex; align-items:center; justify-content:space-between; min-height:44px; padding:6px 2px; list-style:none; font-size:13px; font-weight:600; cursor:pointer; }
    #reset-history summary::-webkit-details-marker { display:none; }
    #reset-history summary:hover { color:var(--accent); }
    #reset-history summary svg { width:14px; height:14px; color:var(--muted); }
    #reset-history[open] summary svg { transform:rotate(180deg); }
    #reset-events { margin:0; padding:0; list-style:none; }
    #reset-events li { display:grid; grid-template-columns:minmax(0,1fr) max-content; align-items:center; gap:6px 12px; border-top:1px solid var(--line); padding:7px 2px; }
    #reset-events strong { display:block; font-weight:600; }
    #reset-events time { color:var(--muted); }
    .reset-event-tag { padding:2px 8px; border-radius:12px; border:1px solid #48564a; color:var(--accent); font-size:11px; }
    .reset-event-tag.expired { color:#e3c59a; border-color:#5a5041; }
    #reset-error { color:#efada5; }
    #reset-dialog { max-width:calc(100% - 24px); padding:20px; border-color:#48564a; border-radius:10px; }
    #reset-dialog h2 { font-size:18px; font-weight:600; }
    #reset-dialog #reset-warning { color:inherit; }
    #reset-dialog .dialog-actions { flex-wrap:wrap; }
    #cancel-reset { min-height:44px; }
    #usage-history-dialog { width:min(900px,calc(100% - 48px)); max-width:none; max-height:calc(100dvh - 48px); overflow:auto; padding:18px 20px; border:1px solid #394139; border-radius:10px; background:var(--field); color:#e1e6e2; box-shadow:0 24px 100px #0008; }
    #usage-history-dialog::backdrop { background:#0009; }
    #usage-history-dialog h2 { margin:0; font-size:18px; font-weight:500; }
    #usage-history-dialog p { margin:0; }
    #usage-history-scope { font-size:11px; color:var(--muted); }
    .history-top { gap:10px; align-items:center; flex-wrap:nowrap; }
    .history-top > div:first-child { min-width:0; }
    .history-popup-actions { display:flex; align-items:center; gap:10px; margin-left:auto; flex-shrink:0; }
    .history-popup-actions label { display:flex; align-items:center; gap:8px; color:var(--muted); white-space:nowrap; font-size:11px; }
    #usage-history-dialog button, #usage-history-dialog select { min-height:36px; padding:6px 11px; border:1px solid #394139; border-radius:5px; background:transparent; color:inherit; }
    #usage-history-dialog select option { background:var(--field); }
    #usage-history-dialog button:hover { background:color-mix(in srgb, var(--accent) 8%, transparent); }
    #usage-history-dialog button:focus-visible, #usage-history-dialog summary:focus-visible, #usage-history-dialog select:focus-visible, #usage-history-chart:focus-visible { outline:2px solid var(--accent); outline-offset:3px; }
    #usage-history-window-label { display:block; margin-top:10px; font-size:11px; color:var(--muted); }
    #usage-history-window-label[hidden] { display:none; }
    #usage-history-window { margin-left:8px; }
    .history-headline { display:flex; align-items:baseline; gap:10px; margin-top:10px; }
    .history-headline strong { font-size:26px; font-weight:500; font-variant-numeric:tabular-nums; }
    .history-headline > span { margin-left:auto; font-size:11px; color:#c6ad7d; text-align:right; }
    .history-outlook { margin-top:5px; }
    .history-budget { display:flex; flex-wrap:wrap; gap:2px 18px; margin-top:5px; color:var(--muted); font-size:11px; font-variant-numeric:tabular-nums; }
    #usage-history-comparison { color:var(--accent); }
    #usage-history-comparison.over-budget, #usage-history-estimate.over-budget { color:#c6ad7d; }
    #usage-history-message { font-size:11px; color:var(--muted); margin-top:8px!important; }
    #usage-history-message:empty { display:none; }
    #usage-history-chart-wrap { position:relative; margin-top:6px; touch-action:pan-y; }
    #usage-history-chart { display:block; width:100%; overflow:visible; cursor:crosshair; }
    #usage-history-tooltip { position:absolute; top:7px; z-index:2; width:260px; max-width:calc(100% - 8px); padding:10px 30px 10px 12px; border:1px solid #394139; border-radius:6px; background:var(--field); box-shadow:0 6px 22px #0003; pointer-events:none; font-size:11px; line-height:1.6; white-space:pre-line; }
    #usage-history-tooltip.pinned { border-color:var(--accent); }
    #usage-history-unpin { position:absolute; top:3px; right:3px; min-height:28px!important; padding:0 6px!important; border:0!important; pointer-events:auto; }
    .history-bottom { display:flex; justify-content:space-between; align-items:center; gap:10px; border-top:1px solid var(--line); padding-top:8px; margin-top:5px; }
    .history-forecast { position:relative; display:flex; align-items:center; gap:6px; min-width:0; }
    #usage-history-details summary { display:flex; align-items:center; justify-content:center; width:28px; height:28px; cursor:pointer; list-style:none; color:var(--muted); border:1px solid #566151; border-radius:50%; font-size:12px; }
    #usage-history-details summary::-webkit-details-marker { display:none; }
    #usage-history-details[open] summary { color:var(--accent); border-color:var(--accent); }
    .history-details-body { position:absolute; z-index:3; bottom:calc(100% + 8px); left:0; width:min(320px,calc(100vw - 72px)); max-height:min(280px,60dvh); overflow:auto; padding:14px; background:var(--field); border:1px solid #394139; border-radius:6px; box-shadow:0 6px 22px #0005; }
    #usage-history-dialog:has(#usage-history-plot:empty) .history-forecast:has(details[open]) { display:block; }
    #usage-history-dialog:has(#usage-history-plot:empty) .history-details-body { position:static; margin-top:8px; }
    #usage-history-estimate { color:var(--accent); font-size:14px; }
    #usage-history-basis, #usage-history-rate, #usage-history-hourly-rate, #usage-history-note, .history-assumptions { color:var(--muted); font-size:11px; line-height:1.6; }
    #usage-history-dialog .history-assumptions { margin-top:8px; }
    #usage-history-rate { margin-top:5px!important; }
    #usage-history-note { margin-top:8px!important; }
    .history-legend { display:flex; flex-wrap:wrap; align-items:center; gap:10px; color:var(--muted); font-size:11px; white-space:nowrap; }
    .history-legend span { display:inline-flex; align-items:center; gap:6px; }
    .history-legend i { width:20px; border-top:2px solid var(--accent); }
    .history-legend .projected { border-top-style:dashed; }
    @media(min-width:601px) and (max-height:700px) {
      #usage-history-dialog { padding:16px; max-height:calc(100dvh - 32px); }
    }
    @media(max-width:600px) {
      #usage-history-dialog { width:calc(100% - 20px); max-height:calc(100dvh - 20px); padding:14px 16px; }
      #usage-history-dialog h2 { font-size:16px; }
      .history-top { gap:6px; }
      .history-popup-actions { gap:6px; }
      .history-popup-actions label { gap:4px; font-size:10px; }
      .history-range-label { position:absolute; width:1px; height:1px; padding:0; margin:-1px; overflow:hidden; clip:rect(0,0,0,0); white-space:nowrap; }
      #usage-history-dialog button, #usage-history-dialog select { min-height:44px; padding:5px 8px; }
      #usage-history-range { width:auto; min-width:120px; max-width:none; font-size:11px; }
      #usage-history-close { width:44px; flex-shrink:0; }
      #usage-history-details summary { width:44px; height:44px; }
      .history-headline { flex-wrap:wrap; gap:7px; margin-top:8px; }
      .history-headline strong { font-size:24px; }
      .history-bottom { flex-direction:column; align-items:flex-start; gap:4px; }
      .history-forecast { width:100%; }
    }
  </style>
</head>
<body>
  <main class="auth-gate" id="auth-loading" aria-label="Loading Daemon" aria-busy="true">
    <header class="auth-header"><div class="brand"><span class="mark" aria-hidden="true"></span>Daemon</div></header>
    <div class="auth-loading-center"><div class="auth-loading-status" role="status"><span class="auth-loading-spinner" aria-hidden="true"></span><p>Loading Daemon…</p></div></div>
  </main>
  <main class="auth-gate" id="auth-gate" hidden>
    <header class="auth-header"><div class="brand"><span class="mark" aria-hidden="true"></span>Daemon</div></header>
    <div class="auth-center"><div class="auth-content">
    <h1 id="auth-title">Welcome back.</h1>
    <p id="auth-intro">Sign in to pick up the conversation.</p>
    <form id="account-form">
      <label for="username-input">Username</label>
      <input id="username-input" name="username" minlength="3" maxlength="64" autocomplete="username" required>
      <label for="password-input">Password</label>
      <div class="password-field"><input id="password-input" name="password" type="password" minlength="12" maxlength="72" autocomplete="current-password" aria-describedby="password-hint" required><button id="toggle-password" type="button" aria-label="Show password" aria-pressed="false">Show</button></div>
      <p id="password-hint" hidden>Use at least 12 characters.</p>
      <p class="auth-error" id="auth-error" role="alert"></p>
      <button id="account-submit" type="submit">Sign in</button>
    </form>
    <p class="auth-switch"><span id="account-mode-label">New to Daemon?</span> <button type="button" id="toggle-account-mode">Create an account</button></p>
    </div></div>

  </main>
  <main class="app" id="chat-app" hidden>
    <button id="sidebar-backdrop" class="sidebar-backdrop" type="button" aria-label="Close session navigation" tabindex="-1" hidden></button>
    <aside class="sidebar" id="session-sidebar" aria-label="Session navigation">
      <div class="sidebar-resize" id="sidebar-resize" role="separator" tabindex="0" aria-label="Resize sidebar" aria-orientation="vertical" aria-controls="session-sidebar" aria-valuemin="180" aria-valuemax="480" aria-valuenow="232"></div>
      <header>
        <div class="brand"><span class="mark" aria-hidden="true"></span>Daemon</div>
        <div class="sidebar-actions">
          <button class="sidebar-action new-chat" id="new-chat" type="button" aria-label="New conversation" title="New conversation">+</button>
          <button class="sidebar-action" id="conversation-search-toggle" type="button" aria-label="Search conversations" title="Search conversations" aria-controls="conversation-search-field" aria-expanded="false"><svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" aria-hidden="true"><circle cx="10.5" cy="10.5" r="6"/><path d="m15 15 4.5 4.5"/></svg></button>
        </div>
      </header>
      <label class="search-label" id="conversation-search-field" hidden><span class="visually-hidden">Search conversations</span><input type="search" id="conversation-search" placeholder="Search conversations" autocomplete="off"></label>
      <nav class="history" id="conversation-list" aria-label="Previous sessions"><p class="history-state">Loading conversations…</p></nav>
      <div class="account-area">
      <div class="account-row"><button class="account-toggle" id="account-menu-toggle" type="button" aria-expanded="false" aria-controls="account-menu"><span class="avatar" id="user-avatar" aria-hidden="true">?</span><span><strong id="current-username"></strong><small>Your account</small></span></button>
      <button class="settings-button" id="settings-button" type="button" aria-label="Settings" title="Settings" aria-controls="settings-panel" aria-pressed="false"><svg width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 3-.6 2.2-1.5.9-2.2-.6-3 5.2 1.6 1.6v1.8l-1.6 1.6 3 5.2 2.2-.6 1.5.9L9 23h6l.6-2.2 1.5-.9 2.2.6 3-5.2-1.6-1.6v-1.8l1.6-1.6-3-5.2-2.2.6-1.5-.9L15 3Z" transform="translate(1 0) scale(.92)"/><circle cx="12" cy="12" r="3.2"/></svg></button></div>
      <small class="app-version" id="app-version">Version {{APP_VERSION}}</small>
      <section class="account-menu" id="account-menu" aria-label="Account settings" hidden>
        <h2>Your account</h2>
        <button class="reset" id="manage-connections" type="button">Manage connections &amp; settings</button>
      </section></div>
    </aside>
    <div class="workspace">
    <header class="workspace-header"><button id="sidebar-toggle" class="sidebar-toggle" type="button" aria-label="Open session navigation" aria-controls="session-sidebar" aria-expanded="false">☰</button><h1 id="settings-title" hidden>Settings</h1></header>
    <section class="settings-panel" id="settings-panel" aria-labelledby="settings-title" hidden>
      <div class="settings-content">
        <button class="reset" id="back-to-chat" type="button">← Back to conversation</button>
        <p>Manage appearance, connections, account, and security.</p>
        <section class="settings-card" aria-labelledby="appearance-title">
          <h2 id="appearance-title">Appearance</h2>
          <fieldset id="daemon-themes" class="theme-options"><legend class="visually-hidden">Theme</legend></fieldset>
        </section>
        <section class="settings-card" aria-labelledby="current-version">
          <h2 id="current-version">Current version: {{APP_VERSION}}</h2>
        </section>
        <section class="settings-card" aria-labelledby="connection-title">
          <div class="connection-heading"><h2 id="connection-title">ChatGPT connection</h2><button class="connection-refresh" id="check-chatgpt" type="button" title="Refresh connection status" aria-label="Refresh ChatGPT connection status" aria-busy="true"><span class="connection-badge off" id="connection-badge">Checking…</span><svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M20 7v5h-5M4 17v-5h5"/><path d="M6.1 6.1A8 8 0 0 1 20 12M4 12a8 8 0 0 0 13.9 5.9"/></svg></button></div>
          <label class="visually-hidden" id="account-select-label" for="account-select" hidden>Active ChatGPT account</label>
          <select class="model-select" id="account-select" hidden disabled><option value="">Loading accounts…</option></select>
          <p class="connection-status" id="connection-status" role="status">Checking ChatGPT connection…</p>

          <div class="provider-actions" id="provider-actions">
            <button class="send" id="connect-chatgpt" type="button" hidden>Continue with ChatGPT ↗</button>
            <button class="reset" id="add-chatgpt-account" type="button" hidden>Add account ↗</button>

            <button class="reset danger" id="disconnect-chatgpt" type="button" hidden>Disconnect</button>
          </div>
          <p id="provider-error" class="menu-error" role="alert" hidden></p>
          <p id="provider-feedback" role="status" aria-live="polite" hidden></p>
          <div class="device-panel" id="usage-device" hidden aria-live="polite"><strong>Connect ChatGPT with Codex</strong><p>Open the OpenAI verification page, sign in to the intended ChatGPT account and workspace, and enter this code. Return here after approval. This connects both conversations and allowance.</p><div class="device-code"><code id="usage-code"></code><button class="reset" id="usage-copy" type="button">Copy code</button></div><div class="usage-actions"><a id="usage-verification" target="_blank" rel="noopener noreferrer" hidden>Open verification page ↗</a><button class="reset" id="usage-cancel" type="button">Cancel</button></div><p id="usage-expiry"></p><p id="device-feedback" role="status"></p></div>
          <section class="usage-subsection" id="usage-panel" aria-labelledby="usage-heading" hidden>
            <div class="usage-heading"><h3 id="usage-heading">Allowance</h3><div class="allowance-tools"><span id="usage-updated"></span><span class="connection-detail">All times ET</span><button id="usage-refresh" class="connection-refresh" type="button" aria-label="Refresh allowance" title="Refresh allowance"><span id="usage-badge" class="visually-hidden">Checking…</span><svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M20 7v5h-5M4 17v-5h5M6.1 6.1A8 8 0 0 1 20 12M4 12a8 8 0 0 0 13.9 5.9"/></svg></button></div></div>
            <p id="usage-message">Allowance for your ChatGPT connection.</p>

            <div id="usage-windows"></div>
            <p id="usage-error" role="alert" hidden></p><p id="usage-feedback" role="status"></p>
            <div class="allowance-actions"><button id="usage-history-open-chatgpt" class="reset usage-history-trigger" type="button" aria-haspopup="dialog" aria-controls="usage-history-dialog" disabled>View usage history</button>
            <details class="usage-help"><summary>About allowance</summary><p>Allowance renews on its own schedule. The expiration dates below are for available resets, not for allowance windows.</p></details></div>
            <section class="usage-subsection" id="reset-panel" aria-labelledby="resets">
              <div class="usage-heading"><h3 id="resets" tabindex="-1"><svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M3 11a9 9 0 1 1 2.2 6M3 5v6h6m3-4v5l3 2"/></svg>Resets</h3><button id="use-reset" class="send" type="button" aria-haspopup="dialog" aria-controls="reset-dialog" disabled>Use a reset</button></div>
              <div class="reset-balance-card"><p id="reset-balance" role="status" aria-atomic="true"><strong id="reset-count" hidden></strong> <span id="reset-count-label">Reset balance unavailable</span></p>
                <ul id="reset-expirations" aria-label="Upcoming reset expirations" hidden></ul><p id="reset-details-note" hidden></p>
              </div>
              <p id="reset-error" role="alert" hidden></p>
              <details id="reset-history"><summary>Reset history <svg aria-hidden="true" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5"><path d="m4 6 4 4 4-4"/></svg></summary>
                <p id="reset-history-note">Agent-recorded reset events</p><ol id="reset-events" aria-label="Agent-recorded reset events, newest first"></ol>
              </details>
            </section>
          </section>


        </section>
        <section class="settings-card" id="research-settings-card" aria-labelledby="research-settings-title">
          <div class="connection-heading"><h2 id="research-settings-title">Web research</h2><span class="connection-badge off" id="research-settings-badge" role="status">Not loaded</span></div>
          <p>Search public web sources with your own Brave Search key. Public-page retrieval and your ChatGPT connection work independently.</p>
          <p class="connection-detail">Provider: Brave Search · Saved for your Agent account only</p>
          <div id="research-key-saved" class="research-saved" hidden><strong id="research-key-suffix"></strong><p id="research-key-checked" class="connection-detail"></p><div class="research-settings-actions"><button class="reset" id="research-key-replace" type="button">Replace key</button><button class="reset" id="research-key-check" type="button">Test connection</button><button class="reset danger" id="research-key-remove" type="button">Remove key</button></div></div>
          <form id="research-key-form" hidden autocomplete="off">
            <label for="research-api-key">Brave Search API key</label>
            <div class="research-key-field"><input id="research-api-key" type="password" autocomplete="off" autocapitalize="off" spellcheck="false" aria-describedby="research-key-disclosure research-key-error"><button id="research-key-show" type="button" aria-pressed="false">Show</button></div>
            <p id="research-key-disclosure" class="research-settings-notice">Verify &amp; save sends one verification test query to Brave Search. This may count toward your Brave usage. Test connection also sends one test query.</p>
            <div class="research-settings-actions"><button class="send" id="research-key-verify" type="submit">Verify &amp; save</button><button class="reset" id="research-key-cancel" type="button">Cancel</button></div>
          </form>
          <p id="research-key-error" class="menu-error" role="alert"></p><p id="research-key-feedback" class="connection-detail" role="status" aria-live="polite"></p><button class="reset" id="research-settings-retry" type="button" hidden>Retry settings</button>
          <section id="research-usage-panel" class="research-usage" aria-labelledby="research-usage-title" hidden>
            <div class="research-usage-heading"><h3 id="research-usage-title">Brave Search usage</h3><button id="usage-history-open-brave" class="reset usage-history-trigger" type="button" aria-haspopup="dialog" aria-controls="usage-history-dialog">View usage history</button></div>
            <p id="research-budget-interval"></p>
            <div class="research-usage-number"><strong id="research-budget-used"></strong><span id="research-budget-denominator"></span></div>
            <div id="research-budget-progress" class="research-usage-track" role="progressbar" aria-label="Successful requests used toward Agent cap" aria-valuemin="0" hidden><div class="research-usage-fill"></div></div>
            <div class="research-usage-stats"><span id="research-budget-remaining"></span><span id="research-budget-percent"></span></div>
            <p id="research-budget-reserved" hidden></p><p id="research-budget-notice" role="status" hidden></p>
            <p id="research-budget-reset"></p><p id="research-budget-tracking"></p>
            <form id="research-budget-form">
              <div class="research-budget-toggle"><div><label for="research-budget-enabled">Limit search requests</label><p>Stop new searches when this cap is reached.</p></div><input id="research-budget-enabled" type="checkbox" role="switch"></div>
              <div class="research-budget-fields">
                <label for="research-budget-maximum">Maximum requests<input id="research-budget-maximum" type="number" min="1" max="10000000" step="1" required></label>
                <label for="research-budget-period">Calendar period<select id="research-budget-period"><option value="month">Calendar month</option><option value="day">Calendar day</option></select></label>
                <label for="research-budget-timezone">Reset timezone<input id="research-budget-timezone" type="text" list="research-budget-timezones" required spellcheck="false" autocomplete="off"><datalist id="research-budget-timezones"><option value="UTC"></option></datalist></label>
              </div>
              <p>Calendar boundaries use the saved timezone. Changing the period selects recorded usage for that interval; it does not clear your history.</p>
              <div class="research-settings-actions"><button id="research-budget-save" class="reset" type="submit" disabled>Save cap</button><p id="research-budget-feedback" role="status" aria-live="polite"></p></div>
            </form>
            <details class="connection-help"><summary>What counts toward Agent usage?</summary><p>Successful Brave Search requests made by your Agent account, including successful connection tests and retries, count toward usage. In-flight requests and uncertain outcomes reserve capacity against the cap and are shown separately, not as successful requests.</p><p>Tracking stays on with the cap off and survives key replacement or removal. Other apps and history before tracking began are not included. This is not Brave billing. Opening Settings sends no search query. Public-page retrieval is unaffected, and every research task still needs your permission.</p></details>
            <details class="connection-help" id="research-budget-provider" hidden><summary>Brave-reported quota snapshot</summary>
            <div id="research-usage-windows"></div>
            <p id="research-usage-observed"></p>
            <p>Not live. Other apps using this key may have used more since this snapshot. This is not a billing balance.</p>
            <div class="research-usage-footer"><span>Updates after searches.<br>No background test queries.</span><a id="research-usage-dashboard" class="reset" href="https://api-dashboard.search.brave.com/" target="_blank" rel="noopener noreferrer" referrerpolicy="no-referrer">Brave dashboard ↗</a></div>
            <p>This snapshot reflects Brave’s reported quota across apps, not only Agent. Limit windows and reset times come from Brave. Check your Brave dashboard for current availability, plan and billing details.</p>
            </details>
          </section>
          <p id="research-key-consent" class="connection-detail">Saving a key does not grant permission to search. Manage search permissions below.</p>
          <details class="connection-help"><summary>About your search key</summary><p>Get a Search API key from your Brave Search account. Agent stores it on this server for your user; it is never sent in model messages. Only its suffix is shown after saving.</p><p>Updating or removing your key stops your active research permissions; other users are unaffected.</p></details>
        </section>
        <dialog id="research-key-remove-dialog" class="connection-dialog" aria-labelledby="research-key-remove-title"><h2 id="research-key-remove-title">Remove your Brave Search key?</h2><p>This removes the key from your Agent account and stops your active research permissions. It does not revoke the key at Brave. Public-page retrieval and your ChatGPT connection are unaffected.</p><div class="dialog-actions"><button id="research-key-keep" class="reset" type="button">Keep key</button><button id="research-key-remove-confirm" class="reset danger" type="button">Remove Brave key</button></div></dialog>
        <section class="settings-card" id="permissions-card" aria-labelledby="permissions-title">
          <h2 id="permissions-title" tabindex="-1">Permissions</h2>
          <p>Manage permission to send queries to Brave Search. These grants do not allow Agent to open web pages or use other tools.</p>
          <p id="permissions-status" class="connection-detail" role="status"></p>
          <ul id="permissions-list" aria-label="Saved search permissions"></ul>
          <p id="permissions-error" class="menu-error" role="alert"></p>
          <button type="button" class="reset" id="permissions-retry" hidden>Refresh permissions</button>
        </section>
        <section class="settings-card" id="memory-card" aria-labelledby="memory-title">
          <h2 id="memory-title">Memory</h2>
          <p>Local storage: saved facts are stored on this Agent server for your account. When enabled, they are included in the model’s chat context. Brave Search receives only the query covered by your permission, not the full chat or memory. Only an explicit save or /remember command writes memory; the model cannot save facts autonomously.</p>
          <p>Deleting or disabling memory affects future requests only: old chats and traces retain earlier context copies. No retroactive recall of old conversations.</p>
          <label class="memory-toggle" for="memory-enabled"><input id="memory-enabled" type="checkbox" disabled> Include saved memory in new chats</label>
          <p id="memory-status" class="connection-detail" role="status" aria-live="polite">Not loaded</p>
          <p id="memory-error" class="menu-error" role="alert"></p>
          <div class="research-settings-actions"><button id="memory-retry" class="reset" type="button">Refresh memory</button><button id="memory-create" class="reset" type="button" disabled>Add memory</button><button id="memory-export" class="reset" type="button" disabled>Export JSON</button></div>
          <div id="memory-list" aria-label="Saved memories"></div>
          <form id="memory-form" hidden aria-labelledby="memory-form-title">
            <h3 id="memory-form-title">Save memory</h3>
            <p class="connection-detail">Review and edit the fact before saving. Saving does not enable memory automatically.</p>
            <label for="memory-category">Category</label><select id="memory-category"><option value="user">User</option><option value="project">Project</option></select>
            <label for="memory-content">Fact to remember</label><textarea id="memory-content" rows="4" required></textarea>
            <p id="memory-form-error" class="menu-error" role="alert"></p>
            <div class="research-settings-actions"><button id="memory-save" class="send" type="submit">Save memory</button><button id="memory-cancel" class="reset" type="button">Cancel</button></div>
          </form>
          <p class="connection-detail">Tip: use /remember [fact] in chat to explicitly save a user fact. Skills are not implemented.</p>
        </section>
        <section class="settings-card" aria-labelledby="password-title">
          <button class="security-toggle" id="security-toggle" type="button" aria-expanded="false" aria-controls="password-form"><h2 id="password-title">Reset password</h2><span id="security-chevron" aria-hidden="true">＋</span></button>
          <p class="security-copy">Change your Agent password, not your ChatGPT password.</p>
          <form id="password-form" hidden>
            <p class="connection-detail">Your other Agent sessions will be signed out.</p>
            <label for="current-password">Current password</label>
            <input id="current-password" name="current_password" type="password" autocomplete="current-password" maxlength="72" required>
            <label for="new-password">New password</label>
            <input id="new-password" name="new_password" type="password" autocomplete="new-password" aria-describedby="new-password-hint" required>
            <p id="new-password-hint" class="hint" style="text-align:left">Use at least 12 characters (up to 72 bytes).</p>
            <label for="confirm-password">Confirm new password</label>
            <input id="confirm-password" name="confirm_password" type="password" autocomplete="new-password" required>
            <button class="send" id="password-submit" type="submit">Update password</button>
            <p id="password-status" role="status" aria-live="polite"></p>
          </form>
        </section>
        <section class="settings-card" aria-labelledby="signout-title">
          <h2 id="signout-title">Sign out</h2>
          <p>Sign out of Agent on this browser. Your saved conversations will still be here when you return.</p>
          <button class="reset" id="logout-button" type="button">Sign out</button>
          <p id="logout-error" class="menu-error" role="alert" hidden></p>
        </section>
      </div>
    </section>
    <div class="chat-layout" id="chat-layout">
    <div class="chat-thread" id="chat-thread">
    <section class="messages" id="messages" aria-live="polite" aria-relevant="additions text" aria-label="Conversation">
      <div class="welcome" id="welcome">
        <h1>What can I help with?</h1>
        <p>Ask a question to start a conversation.</p>
      </div>
    </section>
    <div class="composer-wrap">
      <p class="notice" id="notice" role="status">Messages and replies are saved to your account after each successful request.</p>
      <section id="research-scope" aria-label="Response controls" hidden>
        <div class="research-actions"><button type="button" class="reset" id="research-stop">Stop</button></div>
        <p id="research-control-feedback" role="status" aria-live="polite"></p>
      </section>
      <section class="research-card" id="research-consent" aria-labelledby="research-consent-title" hidden>
        <h2 id="research-consent-title" tabindex="-1">Search the public web?</h2>
        <dl><dt>Query to send to Brave Search</dt><dd><code id="research-query"></code></dd></dl>
        <div class="research-actions">
          <div class="research-split" id="research-split">
            <button type="button" id="research-approve" disabled>Allow once</button>
            <button type="button" id="research-scope-toggle" aria-label="Choose approval duration" aria-expanded="false" aria-controls="research-scope-options"><svg width="14" height="14" viewBox="0 0 16 16" fill="none" aria-hidden="true"><path d="m4 6 4 4 4-4" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg></button>
            <div id="research-scope-options" class="research-scope-options" role="group" aria-label="Approval duration" hidden>
              <button type="button" data-scope="once" aria-pressed="true">Allow once</button>
              <button type="button" data-scope="session" aria-pressed="false">Allow session</button>
              <button type="button" data-scope="always" aria-pressed="false">Allow always</button>
            </div>
          </div>
          <button type="button" class="reset" id="research-cancel">Cancel</button>
        </div>
        <p id="research-feedback" role="status"></p>
      </section>
      <form class="composer" id="chat-form" autocomplete="off">
        <label class="visually-hidden" for="message-input">Message</label>
        <textarea id="message-input" name="message" rows="1" maxlength="8192" placeholder="Message Daemon" required></textarea>
        <button class="composer-resize" id="composer-resize" type="button" aria-label="Resize message box" title="Drag upward to expand; use Up and Down arrow keys" aria-controls="message-input"><svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" aria-hidden="true"><path d="M3.5 3.5l9 9M7.5 3.5l5 5M11.5 3.5l1 1"/></svg></button>
        <label class="visually-hidden" for="model-select">Model</label>
        <select class="model-select" id="model-select" disabled><option value="">Loading models…</option></select>
        <button class="send" id="send-button" type="submit">Send</button>
      </form>
      <p class="hint">Enter to send · Shift+Enter for a new line</p>
    </div>
    </div>
    <aside class="run-inspector" id="run-inspector" aria-labelledby="run-title" hidden>
      <div class="run-heading"><div><h2 id="run-title">Run Inspector</h2><span class="run-state" id="run-state" role="status">Loading</span></div><button type="button" class="run-close" id="run-close" aria-label="Close Run Inspector">×</button></div>
      <div class="run-meta" id="run-meta">Read-only</div>
      <nav class="run-tabs" role="tablist" aria-label="Run details">
        <button type="button" role="tab" id="run-tab-timeline" aria-controls="run-view-timeline" aria-selected="true" data-run-tab="timeline">Timeline</button>
        <button type="button" role="tab" id="run-tab-context" aria-controls="run-view-context" aria-selected="false" tabindex="-1" data-run-tab="context">Context</button>
        <button type="button" role="tab" id="run-tab-model" aria-controls="run-view-model" aria-selected="false" tabindex="-1" data-run-tab="model">Model call</button>
      </nav>
      <div class="run-scroll" id="run-scroll">
        <div class="run-feedback" id="run-feedback" hidden><p id="run-feedback-text"></p><button type="button" class="reset" id="run-retry">Retry</button></div>
        <p class="run-caption" id="run-truncation" hidden></p>
        <section role="tabpanel" id="run-view-timeline" aria-labelledby="run-tab-timeline" tabindex="0">
          <div class="run-panel-heading"><p class="run-caption">Execution events, not the model’s private reasoning.</p><button type="button" id="run-copy-timeline" class="run-panel-copy" aria-label="Copy timeline" title="Copy timeline" disabled><svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><g class="run-copy-glyph"><rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/></g><path class="run-copy-check" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="m5 12 4 4L19 6"/></svg></button></div>
          <p id="run-copy-timeline-status" class="run-panel-copy-status visually-hidden" role="status"></p>
          <div id="run-timings" hidden><h3>Server timings</h3><p class="run-caption">Measured from server run start. Steps can overlap and do not include time in the client.</p><dl id="run-timing-values"></dl></div>
          <p class="run-caption" id="run-timings-unavailable" hidden>Detailed timings were not recorded for this run.</p>
          <div id="run-events"></div><p class="run-caption" id="run-tools"></p>
        </section>
        <section role="tabpanel" id="run-view-context" aria-labelledby="run-tab-context" tabindex="0" hidden>
          <div class="run-panel-heading"><p class="run-caption">Server-supplied context for this turn. Dates use the server timezone.</p><button type="button" id="run-copy-context" class="run-panel-copy" aria-label="Copy context" title="Copy context" disabled><svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><g class="run-copy-glyph"><rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/></g><path class="run-copy-check" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="m5 12 4 4L19 6"/></svg></button></div>
          <p id="run-copy-context-status" class="run-panel-copy-status visually-hidden" role="status"></p><dl id="run-context-values"></dl><h3>Baseline instructions</h3><div class="run-block" id="run-instructions"></div><h3>Memory</h3><div id="run-memory" class="run-block"></div><h3>Messages included in the model context</h3><div id="run-messages"></div>
        </section>
        <section role="tabpanel" id="run-view-model" aria-labelledby="run-tab-model" tabindex="0" hidden>
          <div class="run-panel-heading"><p class="run-caption">Captured provider payloads exclude authorization headers. Private reasoning is not recorded.</p><button type="button" id="run-copy-model" class="run-panel-copy" aria-label="Copy model call" title="Copy model call" disabled><svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><g class="run-copy-glyph"><rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/></g><path class="run-copy-check" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="m5 12 4 4L19 6"/></svg></button></div>
          <p id="run-copy-model-status" class="run-panel-copy-status visually-hidden" role="status"></p><dl id="run-model-values"></dl><div class="run-block" id="run-error" hidden></div><details id="run-request"><summary>Sanitized request</summary><pre></pre></details><details id="run-response"><summary>Sanitized response</summary><pre></pre></details>
        </section>
      </div>
      <footer class="run-footer">Private to your Agent account. Traces contain chat text; retained for up to 7 days, latest 50 runs. Older chats may have no trace.</footer>
    </aside>
    </div>
    </div>
  </main>
  <dialog id="memory-suggestion-dialog" aria-labelledby="memory-suggestion-title" aria-describedby="memory-suggestion-disclosure">
    <h2 id="memory-suggestion-title">Suggest memories</h2>
    <p id="memory-suggestion-disclosure">Uses your selected model to analyze this message. Nothing is saved until you confirm.</p>
    <p class="connection-detail">Review and edit suggestions, then select what to save. Saving does not enable memory automatically.</p>
    <p id="memory-suggestion-status" role="status" aria-live="polite"></p>
    <div id="memory-suggestion-list"></div>
    <label for="memory-suggestion-custom">Something else?</label>
    <textarea id="memory-suggestion-custom" rows="3" placeholder="Optional fact to remember"></textarea>
    <p id="memory-suggestion-error" class="menu-error" role="alert"></p>
    <div class="memory-suggestion-actions"><button id="memory-suggestion-retry" class="reset" type="button" hidden>Retry analysis</button><button id="memory-suggestion-cancel" class="reset" type="button">Cancel</button><button id="memory-suggestion-save" class="send" type="button">Save selected</button></div>
  </dialog>
  <dialog class="connection-dialog" id="disconnect-dialog" aria-labelledby="disconnect-title" aria-describedby="disconnect-description">
    <form id="connection-confirm-form">
    <h2 id="disconnect-title">Disconnect ChatGPT?</h2>
    <p id="disconnect-account"></p>
    <p id="disconnect-description">Your saved conversations and subscription are kept.</p>
    <label for="connection-password">Agent password</label>
    <input id="connection-password" name="password" type="password" autocomplete="current-password" maxlength="72" required aria-describedby="connection-confirm-error">
    <p id="connection-confirm-error" class="menu-error" role="alert" hidden></p>
    <div class="dialog-actions"><button class="reset" id="cancel-disconnect" type="button" autofocus>Cancel</button><button class="reset danger" id="confirm-disconnect" type="submit">Disconnect account</button></div>
    </form>
  </dialog>

  <dialog class="connection-dialog" id="reset-dialog" aria-labelledby="reset-dialog-title" aria-describedby="reset-warning">
    <h2 id="reset-dialog-title">Use 1 reset?</h2>
    <p id="reset-warning"></p>
    <p id="reset-progress" role="status" tabindex="-1" hidden>Using reset…</p>
    <div class="dialog-actions"><button class="reset" id="cancel-reset" type="button" autofocus>Cancel</button><button class="send" id="confirm-reset" type="button">Use reset</button></div>
  </dialog>
  <dialog id="usage-history-dialog" aria-labelledby="usage-history-title">
    <header class="history-top"><div><h2 id="usage-history-title">Usage history</h2></div><div class="history-popup-actions"><label><span class="history-range-label">History</span><select id="usage-history-range"><option value="24h">24 hours</option><option value="week">1 week</option><option value="period">Entire period</option></select></label><button id="usage-history-close" type="button" aria-label="Close usage history">×</button></div></header>
    <div class="history-headline"><strong id="usage-history-value">Unavailable</strong><span id="usage-history-reset"></span></div>
    <div class="history-outlook"><p id="usage-history-estimate"></p><div class="history-budget"><span id="usage-history-budget"></span><span id="usage-history-average"></span><span id="usage-history-comparison"></span></div></div>
    <p id="usage-history-message" role="status"></p>
    <div id="usage-history-chart-wrap"><div id="usage-history-plot"></div><div id="usage-history-tooltip" role="status" hidden><span id="usage-history-tip-text"></span><button id="usage-history-unpin" type="button" aria-label="Unpin selected point" hidden>×</button></div></div>
    <p id="usage-history-instructions" class="visually-hidden">Hover to inspect. Click or tap to pin. Drag to explore. Use arrow keys, Home and End to select points; Enter or Space to pin; Escape to clear selection.</p>
    <div class="history-bottom"><div class="history-forecast"><p id="usage-history-basis"></p><details id="usage-history-details"><summary id="usage-history-details-toggle" aria-label="Forecast details">i</summary><div class="history-details-body"><p id="usage-history-scope" hidden></p><label id="usage-history-window-label" hidden>Allowance window <select id="usage-history-window"></select></label><p id="usage-history-rate"></p><p id="usage-history-hourly-rate"></p><p id="usage-history-note">Estimates only.</p><p class="history-assumptions">The forecast combines consumption measured separately within covered portions of the past 24 hours, including observed idle time. Resets do not erase earlier comparable history; replenishment is not consumption. Missing intervals are excluded, never counted as idle time. Short or partial history may be unrepresentative. Daily budget divides remaining allowance by days until reset; % / day refers to the total allowance, not the remaining balance. Current session estimates activity from allowance decreases separated by 30 minutes without an observed decrease; gaps and resets split sessions. They are not individual chats, and usage outside Agent can contribute. Smoothing changes only the drawing, not the readings or forecast.</p></div></details></div><div class="history-legend"><span><i></i>Recorded</span><span><i class="projected"></i>Recent average</span></div></div>
    <div id="usage-history-selection" class="visually-hidden" aria-live="polite"></div>
  </dialog>
  <script>
    (function () {
      const form = document.getElementById('chat-form');
      const input = document.getElementById('message-input');
      const sendButton = document.getElementById('send-button');
      const messageList = document.getElementById('messages');
      const notice = document.getElementById('notice');
      const connectionStatus = document.getElementById('connection-status');
      const modelSelect = document.getElementById('model-select');
      const accountSelect = document.getElementById('account-select');
      const connectButton = document.getElementById('connect-chatgpt');
      const addAccountButton = document.getElementById('add-chatgpt-account');
      const disconnectButton = document.getElementById('disconnect-chatgpt');
      const checkConnectionButton = document.getElementById('check-chatgpt');
      const connectionBadge = document.getElementById('connection-badge');

      const providerError = document.getElementById('provider-error');
      const providerFeedback = document.getElementById('provider-feedback');
      const disconnectDialog = document.getElementById('disconnect-dialog');
      let connectionBusy = false;
      let connectionRefresh = null;
      let connectionStateLabel = 'Checking…';
      let activeProfileID = '';
      let selectedProfile = null;
      let connectionChange = null;
      let connectionSubmitting = false;
      const connectionPassword = document.getElementById('connection-password');
      const connectionConfirmForm = document.getElementById('connection-confirm-form');
      const connectionConfirmError = document.getElementById('connection-confirm-error');
      let profileCount = 0;
      let connectionAvailable = false;
      let pendingProfiles = [];

      const conversation = [];
      let busy = false;
      let researchFlow = false;
      let modelsAvailable = false;
      let loadingConversation = false;
      let conversationVersion = 0;
      let savedConversations = [];
      let historyError = '';
      let historyRequest = 0;
      let conversationId = '';
      let omittedConversationMessages = 0;
      let modelStorageKey = 'everyoneagent.model';

      const authGate = document.getElementById('auth-gate');
      const authLoading = document.getElementById('auth-loading');
      const chatApp = document.getElementById('chat-app');
      const accountForm = document.getElementById('account-form');
      const authError = document.getElementById('auth-error');
      const accountSubmit = document.getElementById('account-submit');
      const accountModeButton = document.getElementById('toggle-account-mode');
      let registering = false;
      let authBusy = false;
      const usernameInput = document.getElementById('username-input');
      const passwordInput = document.getElementById('password-input');
      const passwordToggle = document.getElementById('toggle-password');
      const conversationList = document.getElementById('conversation-list');
      const conversationSearch = document.getElementById('conversation-search');
      const conversationSearchField = document.getElementById('conversation-search-field');
      const conversationSearchToggle = document.getElementById('conversation-search-toggle');
      const sidebar = document.getElementById('session-sidebar');
      const sidebarToggle = document.getElementById('sidebar-toggle');
      const backdrop = document.getElementById('sidebar-backdrop');
      const accountMenu = document.getElementById('account-menu');
      const accountToggle = document.getElementById('account-menu-toggle');
      const mobile = window.matchMedia('(max-width: 700px)');
      const settingsPanel = document.getElementById('settings-panel');
      const settingsButton = document.getElementById('settings-button');
      const passwordForm = document.getElementById('password-form');
      const passwordStatus = document.getElementById('password-status');
      const currentPassword = document.getElementById('current-password');
      const newPassword = document.getElementById('new-password');
      const confirmPassword = document.getElementById('confirm-password');
      let passwordBusy = false;

      const runPanel = document.getElementById('run-inspector');
      const runOverlay = window.matchMedia('(max-width: 1000px)');
      const pendingRuns = new Set();
      let inspectedRun = '', runEpoch = 0, runTimer = null, runController = null;
      let runOrigin = null, runTab = 'timeline', runSnapshot = null, runPolls = 0;
      function runElement(id) { return document.getElementById('run-' + id); }
      function runNode(tag, text, className) {
        const node = document.createElement(tag);
        if (text !== undefined) node.textContent = text;
        if (className) node.className = className;
        return node;
      }
      function runDuration(milliseconds) {
        return typeof milliseconds === 'number' && Number.isFinite(milliseconds) && milliseconds >= 0
          ? (milliseconds / 1000).toFixed(1) + ' s' : 'Not available';
      }
      function runValues(target, values) {
        target.replaceChildren();
        for (const [label, value] of values) {
          const row = document.createElement('div');
          row.append(runNode('dt', label), runNode('dd', value));
          target.append(row);
        }
      }
      const runCopyLabels = {timeline:'Timeline', context:'Context', model:'Model call'};
      const runCopyAttempts = new Map();
      function clearRunCopy(tab) {
        clearTimeout(runCopyAttempts.get(tab)?.timer);
        runCopyAttempts.delete(tab);
        runElement('copy-' + tab).removeAttribute('data-copied');
      }
      function runCopyStatus(tab, message = '', warning = false) {
        const status = runElement('copy-' + tab + '-status');
        status.classList.toggle('visually-hidden', !warning);
        status.textContent = message;
      }
      function runCopyEnabled(enabled) {
        for (const tab of Object.keys(runCopyLabels)) {
          runElement('copy-' + tab).disabled = !enabled;
          if (!enabled) {
            clearRunCopy(tab);
            runCopyStatus(tab);
          }
        }
      }
      function runCopyText(tab) {
        const values = id => Array.from(runElement(id).children, row => row.firstChild.textContent + ': ' + row.lastChild.textContent).join('\n');
        const lines = id => Array.from(runElement(id).children, node => node.textContent).join('\n');
        const sections = ['Run Inspector — ' + runCopyLabels[tab]];
        if (tab === 'timeline') {
          sections.push(runElement('meta').textContent, 'Status: ' + runElement('state').textContent);
          if (!runElement('timings').hidden) sections.push('Server timings\n' + runElement('timings').querySelector('.run-caption').textContent + '\n' + values('timing-values'));
          else if (!runElement('timings-unavailable').hidden) sections.push(runElement('timings-unavailable').textContent);
          for (const event of runElement('events').children) {
            sections.push(Array.from(event.querySelectorAll('.run-event-title, .run-event-detail, .run-event-time'), node => node.textContent).filter(Boolean).join('\n'));
          }
          sections.push(runElement('tools').textContent);
        } else if (tab === 'context') {
          sections.push(values('context-values'));
          if (runSnapshot.context?.truncated) sections.push('Some context was omitted from the captured trace.');
          sections.push('Baseline instructions\n' + runElement('instructions').textContent,
            'Memory\n' + lines('memory'), 'Messages included in the model context\n' + lines('messages'));
        } else {
          sections.push(values('model-values'));
          if (!runElement('truncation').hidden) sections.push(runElement('truncation').textContent);
          if (!runElement('error').hidden) sections.push('Error: ' + runElement('error').textContent);
          for (const field of ['request', 'response']) {
            const detail = runElement(field);
            sections.push(detail.querySelector('summary').textContent + '\n' + detail.querySelector('pre').textContent);
          }
        }
        return sections.filter(Boolean).join('\n\n');
      }
      for (const [tab, label] of Object.entries(runCopyLabels)) {
        const button = runElement('copy-' + tab);
        button.addEventListener('click', async () => {
          if (!runSnapshot || runTab !== tab || runPanel.hidden || button.disabled) return;
          const text = runCopyText(tab), attempt = {};
          clearRunCopy(tab);
          runCopyAttempts.set(tab, attempt);
          runCopyStatus(tab);
          try {
            await navigator.clipboard.writeText(text);
            if (runCopyAttempts.get(tab) !== attempt) return;
            runCopyStatus(tab, label + ' copied.');
            button.setAttribute('data-copied', '');
            attempt.timer = setTimeout(() => clearRunCopy(tab), 1000);
          } catch (_) {
            if (runCopyAttempts.get(tab) !== attempt) return;
            clearRunCopy(tab);
            runCopyStatus(tab, 'Could not copy ' + label.toLowerCase() + '. You can select and copy it manually.', true);
          }
        });
      }
      function runSetTab(tab, focus = false) {
        runTab = tab;
        for (const name of ['timeline', 'context', 'model']) {
          const active = name === tab, button = runElement('tab-' + name);
          button.setAttribute('aria-selected', String(active));
          button.tabIndex = active ? 0 : -1;
          runElement('view-' + name).hidden = !active;
        }
        runElement('scroll').scrollTop = 0;
        if (focus) runElement('tab-' + tab).focus();
      }
      function updateSidebarInert() {
        sidebar.inert = (!runPanel.hidden && runOverlay.matches) || (mobile.matches && !chatApp.classList.contains('sidebar-open'));
      }
      function runOverlayState() {
        const overlay = !runPanel.hidden && runOverlay.matches;
        runPanel.setAttribute('role', overlay ? 'dialog' : 'complementary');
        if (overlay) runPanel.setAttribute('aria-modal', 'true');
        else runPanel.removeAttribute('aria-modal');
        document.getElementById('chat-thread').inert = overlay;
        document.querySelector('.workspace-header').inert = overlay;
        updateSidebarInert();
        if (overlay && !runPanel.contains(document.activeElement)) runElement('close').focus({preventScroll:true});
      }
      function stopRunPolling() {
        ++runEpoch;
        clearTimeout(runTimer); runTimer = null;
        if (runController) runController.abort();
        runController = null;
      }
      function closeRunInspector(restoreFocus = true) {
        stopRunPolling();
        inspectedRun = ''; runSnapshot = null; runPanel.hidden = true;
        runCopyEnabled(false);
        runOverlayState();
        runElement('events').replaceChildren(); runElement('messages').replaceChildren();
        runElement('timing-values').replaceChildren();
        runElement('timings').hidden = runElement('timings-unavailable').hidden = true;
        for (const name of ['context-values','model-values','instructions','memory']) runElement(name).replaceChildren();
        runElement('request').querySelector('pre').textContent = '';
        runElement('response').querySelector('pre').textContent = '';
        runElement('error').textContent = '';
        if (restoreFocus && runOrigin?.isConnected) runOrigin.focus({preventScroll:true});
        runOrigin = null;
      }
      function runFeedback(message, retry = true) {
        runElement('feedback').hidden = !message;
        runElement('feedback-text').textContent = message;
        runElement('retry').hidden = !retry;
      }
      function renderRunMemory(run) {
        const target = runElement('memory'); target.replaceChildren();
        const memory = run.context?.memory;
        if (run.research && run.research.history_policy !== 'chat_context_for_model_query_only_for_search') {
          target.append(runNode('p', 'Excluded from public-web research. Saved memory was not sent.')); return;
        }
        if (!memory) { target.append(runNode('p', 'None recorded. Older runs may not capture memory.')); return; }
        if (!memory.enabled) { target.append(runNode('p', 'Disabled. No saved memory sent.')); return; }
        const entries = Array.isArray(memory.entries) ? memory.entries : [];
        target.append(runNode('p', entries.length ? 'Exact saved memory sent for this run (snapshot, not current settings):' : 'Enabled · No saved memory sent.'));
        for (const entry of entries) {
          target.append(runNode('h3', entry.category === 'project' ? 'Project' : 'User'), runNode('div', entry.content, 'memory-fact'));
        }
      }
      function renderRunTimings(run) {
        const stages = {
          context_setup:'Context and run setup', codex_connection:'Codex startup and account check',
          codex_models:'Codex model listing', codex_turn_setup:'Codex setup through turn-start acknowledgment',
          model_step:'Waiting for model output', codex_model_wait:'Waiting for Codex turn events', search_permission:'Waiting for search approval',
          web_search:'Web search tool', web_fetch:'Public page retrieval tool',
          brave_headers:'Brave request to response headers', tool_result:'Staging tool result for the next request',
          codex_tool_result:'Codex tool result handoff to local queue',
          codex_tool_write:'Tool result queue to local Codex pipe write',
          codex_first_answer:'Local write to first observed answer text',
          codex_answer_completion:'First observed answer text to turn completion',
          codex_after_tool_wait:'Waiting for next Codex tool call or turn outcome',
          conversation_save:'Saving the conversation',
        };
        const validMS = value => Number.isSafeInteger(value) && value >= 0;
        const format = value => value < 1000 ? value + ' ms' : (value / 1000).toFixed(2) + ' s';
        const timings = (Array.isArray(run.timings) ? run.timings : []).filter(entry => entry &&
          Object.hasOwn(stages, entry.stage) && validMS(entry.offset_ms) && validMS(entry.duration_ms));
        timings.sort((a, b) => a.offset_ms - b.offset_ms);
        runValues(runElement('timing-values'), timings.map(entry => [stages[entry.stage],
          format(entry.duration_ms) + ' · +' + format(entry.offset_ms) + (entry.state === 'failed' ? ' · Failed' : entry.state === 'cancelled' ? ' · Cancelled' :
            entry.stage === 'codex_tool_result' && entry.state === 'completed' ? ' · Queue accepted' : '')]));
        runElement('timings').hidden = timings.length === 0;
        runElement('timings-unavailable').hidden = timings.length > 0 || run.state === 'running';
      }
      function renderRun(run) {
        const focusedEvent = document.activeElement.closest('#run-events .run-event');
        const focusedEventKey = focusedEvent?.dataset.eventKey;
        runSnapshot = run;
        runCopyEnabled(true);
        const labels = {running:'Running',completed:'Completed',failed:'Failed',interrupted:'Interrupted',cancelled:'Cancelled'};
        const state = labels[run.state] ? run.state : '';
        runElement('state').textContent = labels[state] || 'Unknown';
        runElement('state').className = 'run-state ' + state;
        runElement('meta').textContent = [run.id, run.model || 'Model not selected', runDuration(run.duration_ms), 'Read-only'].join(' · ');
        renderRunTimings(run);
        const events = runElement('events'); events.replaceChildren();
        for (const event of Array.isArray(run.events) ? run.events : []) {
          const consentTitle = run.research?.history_policy === 'chat_context_for_model_query_only_for_search' ? 'Optional search available' : 'Research permission approved';
          const titles = {context:'Run started',consent:consentTitle,tool:'Public-web tool call',provider:'Model request prepared',completed:'Run completed',failed:'Request failed',interrupted:'Run interrupted',cancelled:'Research cancelled'};
          const title = Object.hasOwn(titles, event.name) ? titles[event.name] : event.name;
          const kind = ['cancelled','rejected','interrupted'].includes(event.state) ? 'failed' : ['completed','running','failed'].includes(event.state) ? event.state : '';
          const row = runNode('div', undefined, 'run-event ' + kind);
          row.dataset.eventKey = String(event.name) + '|' + String(event.at);
          const mark = runNode('span', kind === 'failed' ? '!' : kind === 'running' ? '…' : '✓', 'run-event-mark');
          const content = document.createElement('div');
          content.append(runNode('div', title, 'run-event-title'), runNode('div', event.detail, 'run-event-detail'));
          const timestamp = new Date(event.at), start = new Date(run.started_at);
          const elapsed = timestamp - start;
          if (Number.isFinite(elapsed) && elapsed >= 0) content.append(runNode('div', runDuration(elapsed) + ' from start', 'run-event-time'));
          const action = runNode('button', /context/i.test(event.name) ? 'View context →' : 'View model call →');
          action.type = 'button';
          action.addEventListener('click', () => runSetTab(/context/i.test(event.name) ? 'context' : 'model', true));
          content.append(action); row.append(mark, content); events.append(row);
        }
        const context = run.context || {};
        const toolCount = Array.isArray(context.tools) ? context.tools.length : 0;
        const toolNames = toolCount ? context.tools.map(tool => typeof tool === 'string' ? tool : tool?.function?.name || tool?.name || 'Unnamed tool') : [];
        runElement('tools').textContent = toolCount === 0 ? '0 tools available · No web search performed' : toolCount + ' tools available';
        runValues(runElement('context-values'), [
          ['Current date', context.current_date || 'Not recorded'],
          ['Timezone', [context.timezone, context.utc_offset].filter(Boolean).join(' · ') || 'Not recorded'],
          ['Context source', 'Server clock'], ['Instructions', context.instructions_version || 'Not recorded'],
          ['Tools', toolCount === 0 ? 'None available' : toolNames.join(', ')], ['Skills', 'Not implemented'],
          ['Excluded before inference', typeof context.omitted_messages === 'number' ? String(context.omitted_messages) : 'Not recorded'],
          ['Excluded from capture', typeof context.capture_omitted_messages === 'number' ? String(context.capture_omitted_messages) : 'Not recorded'],
        ]);
        runElement('instructions').textContent = context.instructions || 'Not recorded';
        renderRunMemory(run);
        const messages = runElement('messages'); messages.replaceChildren();
        for (const message of Array.isArray(context.messages) ? context.messages : []) {
          messages.append(runNode('h3', String(message.role || 'message').toUpperCase()), runNode('div', message.content, 'run-block'));
        }
        const usage = run.usage;
        runValues(runElement('model-values'), [
          ['Provider', run.provider || 'Not selected'], ['Model', run.model || 'Not selected'],
          ['Started', run.started_at || 'Not recorded'], ['Finished', run.finished_at || (state === 'running' ? 'In progress' : 'Not recorded')],
          ['Duration', runDuration(run.duration_ms)], ['HTTP status', run.http_status ? String(run.http_status) : 'Not received'],
          ['Retries', typeof run.retries === 'number' ? String(run.retries) : 'Not recorded'],
          ['Token usage', usage ? [typeof usage.input_tokens === 'number' ? usage.input_tokens + ' input' : '', typeof usage.output_tokens === 'number' ? usage.output_tokens + ' output' : '', typeof usage.total_tokens === 'number' ? usage.total_tokens + ' total' : ''].filter(Boolean).join(' · ') || 'Not reported' : 'Not reported'],
          ['Cost', 'Not available'],
        ]);
        runElement('error').hidden = !run.error;
        runElement('error').textContent = run.error || '';
        const modelCalls = Array.isArray(run.model_calls) ? run.model_calls : [];
        const toolCalls = Array.isArray(run.tool_calls) ? run.tool_calls : [];
        const truncated = run.request_truncated || run.response_truncated || context.truncated || run.capture_omitted_fields > 0 || modelCalls.some(call => call.request_truncated || call.response_truncated) || toolCalls.some(call => call.truncated);
        runElement('truncation').hidden = !truncated;
        runElement('truncation').textContent = 'Capture size limit reached. Some trace content was omitted; this is not a complete payload.';
        const researchPayloads = run.research ? {
          request: {permission:run.research,model_calls:modelCalls.map(call => ({index:call.index,provider:call.provider,model:call.model,state:call.state,http_status:call.http_status,request:call.request,request_truncated:call.request_truncated})),tool_calls:toolCalls.map(call => ({id:call.id,name:call.name,state:call.state,consent_basis:call.consent_basis,arguments:call.arguments,truncated:call.truncated}))},
          response: {response:run.response,model_calls:modelCalls.map(call => ({index:call.index,state:call.state,response:call.response,response_truncated:call.response_truncated,usage:call.usage})),tool_calls:toolCalls.map(call => ({id:call.id,name:call.name,state:call.state,result:call.result,truncated:call.truncated}))},
        } : null;
        for (const field of ['request','response']) {
          const details = runElement(field), data = researchPayloads ? researchPayloads[field] : run[field];
          details.querySelector('pre').textContent = data === undefined || data === null
            ? (state === 'running' ? 'Not captured yet.' : 'Not captured.')
            : typeof data === 'string' ? data : JSON.stringify(data, null, 2);
        }
        if (focusedEvent) {
          const replacement = Array.from(events.querySelectorAll('.run-event')).find(row => row.dataset.eventKey === focusedEventKey)?.querySelector('button');
          (replacement || runElement('tab-' + runTab)).focus({preventScroll:true});
        }
      }
      async function readRun() {
        if (!inspectedRun || runPanel.hidden || document.hidden || runController) return;
        clearTimeout(runTimer);
        const id = inspectedRun, epoch = runEpoch, controller = new AbortController();
        runController = controller;
        const timeout = setTimeout(() => controller.abort(), 10000);
        let poll = false;
        try {
          const response = await fetch('/api/runs/' + encodeURIComponent(id), {cache:'no-store',signal:controller.signal});
          if (epoch !== runEpoch) return;
          if (response.status === 404) {
            runCopyEnabled(false);
            runFeedback(pendingRuns.has(id) ? 'Waiting for the server to record this run…' : 'This trace is no longer available, or was not recorded. Older chats and expired traces cannot be inspected.', !pendingRuns.has(id));
            runElement('state').textContent = 'Unavailable';
            runElement('state').className = 'run-state';
            poll = pendingRuns.has(id);
          } else {
            if (!response.ok) throw new Error('read');
            const data = await response.json();
            if (epoch !== runEpoch) return;
            if (!data.run || data.run.id !== id) throw new Error('invalid');
            runFeedback(''); renderRun(data.run);
            poll = data.run.state === 'running';
          }
        } catch (_) {
          if (epoch === runEpoch) runFeedback('Run details could not be loaded. ' + (runSnapshot ? 'Showing the last received snapshot; it may be out of date.' : 'Your conversation is unchanged.'));
        } finally {
          clearTimeout(timeout);
          if (epoch === runEpoch) {
            runController = null;
            if (poll && ++runPolls < 180) runTimer = setTimeout(() => { void readRun(); }, 1000);
            else if (poll) runFeedback('Live monitoring paused after three minutes. Refresh to check this run again.');
          }
        }
      }
      function openRunInspector(id, origin) {
        closeRunInspector(false);
        inspectedRun = id; runOrigin = origin; runPolls = 0;
        runPanel.hidden = false;
        runElement('state').textContent = 'Loading'; runElement('state').className = 'run-state';
        runElement('meta').textContent = id + ' · Read-only';
        runElement('tools').textContent = '';
        runElement('error').hidden = true; runElement('truncation').hidden = true;
        runElement('request').open = false; runElement('response').open = false;
        runFeedback(''); runSetTab('timeline'); runOverlayState();
        runElement('close').focus({preventScroll:true});
        void readRun();
      }
      function attachRun(bubble, id) {
        if (!id || typeof id !== 'string') return;
        const button = replyAction('inspect-run', 'Inspect run', '<path d="M6 7.75v8.5m0-4.25h9.25"/><circle cx="6" cy="5" r="2.75"/><circle cx="6" cy="19" r="2.75"/><circle cx="18" cy="12" r="2.75"/>');
        button.dataset.runId = id;
        button.setAttribute('aria-controls', 'run-inspector');
        bubble.querySelector('.sender').append(button);
        button.addEventListener('click', () => {
          if (id === inspectedRun) closeRunInspector();
          else openRunInspector(id, button);
        });
        if (id === inspectedRun) runOrigin = button;
      }
      function newRunID() {
        if (typeof crypto.randomUUID === 'function') return crypto.randomUUID();
        const bytes = crypto.getRandomValues(new Uint8Array(16));
        bytes[6] = (bytes[6] & 15) | 64; bytes[8] = (bytes[8] & 63) | 128;
        const hex = Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('');
        return [hex.slice(0,8),hex.slice(8,12),hex.slice(12,16),hex.slice(16,20),hex.slice(20)].join('-');
      }
      runElement('close').addEventListener('click', () => closeRunInspector());
      runElement('retry').addEventListener('click', () => { runPolls = 0; void readRun(); });
      document.querySelectorAll('[data-run-tab]').forEach(button => button.addEventListener('click', () => runSetTab(button.dataset.runTab)));
      runElement('inspector').addEventListener('keydown', event => {
        if (event.key === 'Escape') { event.preventDefault(); event.stopPropagation(); closeRunInspector(); }
        if (event.target.matches('[data-run-tab]') && ['ArrowLeft','ArrowRight','Home','End'].includes(event.key)) {
          event.preventDefault();
          const names = ['timeline','context','model']; let index = names.indexOf(runTab);
          if (event.key === 'Home') index = 0;
          if (event.key === 'End') index = 2;
          if (event.key === 'ArrowLeft') index = (index + 2) % 3;
          if (event.key === 'ArrowRight') index = (index + 1) % 3;
          runSetTab(names[index], true);
        }
        if (event.key === 'Tab' && runOverlay.matches) {
          const controls = Array.from(runPanel.querySelectorAll('button:not([disabled]), summary, [tabindex="0"]')).filter(node => node.getClientRects().length && node.tabIndex >= 0);
          const first = controls[0], last = controls[controls.length - 1];
          if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last?.focus(); }
          else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first?.focus(); }
        }
      });
      document.addEventListener('keydown', event => {
        if (event.key === 'Escape' && !messageMenu && !runPanel.hidden && !document.querySelector('dialog[open]')) closeRunInspector();
      });
      runOverlay.addEventListener('change', runOverlayState);
      document.addEventListener('visibilitychange', () => {
        if (document.hidden) stopRunPolling();
        else if (inspectedRun && !runPanel.hidden) void readRun();
      });

      // BEGIN usage history model
      // Only recorded observations are history. Codex gaps and resets are boundaries;
      // a Brave ledger is complete between events. Display smoothing is separate
      // from exact observations, ledger balances and forecast evidence.
      function usageHistoryModel(data, range, now) {
        const valid = v => typeof v === 'number' && Number.isFinite(v) && v >= 0 && v <= 100;
        const timestamp = v => typeof v === 'number' && Number.isFinite(v) && v > 0 ? v : 0;
        const ledger = data.provider === 'brave', gap = data.gap_seconds > 0 ? data.gap_seconds : 180;
        const start = range === 'period' ? Math.min(now,timestamp(data.period_start) || timestamp(data.tracking_started_at) || now) : now - (range === 'week' ? 604800 : 86400);
        function groupPoints(points, maxGap = gap) {
          const all = (Array.isArray(points) ? points : []).filter(p => p && Number.isFinite(p.at) && p.at > 0 && p.at <= now && valid(p.remaining_percent)).sort((a,b) => a.at-b.at).filter((p,i,a) => i === a.length-1 || p.at !== a[i+1].at);
          const groups = [];
          for (const p of all) {
            const group = groups[groups.length-1], prev = group?.[group.length-1];
            if (!prev || (!ledger && p.at-prev.at > maxGap) || (prev.reset_at && p.at >= prev.reset_at) || (p.reset_at && prev.reset_at && p.reset_at !== prev.reset_at) || (p.window_minutes && prev.window_minutes && p.window_minutes !== prev.window_minutes) || p.remaining_percent > prev.remaining_percent) groups.push([p]);
            else group.push(p);
          }
          return groups;
        }
        const groups = groupPoints(data.points);
        // Reset annotations use recorded provider timestamps, not inferred
        // replenishment values or synthetic observations across missing data.
        const resets = [...new Set(groups.flat().filter(p => timestamp(p.reset_at) >= start && p.reset_at <= now && p.reset_at >= p.at).map(p => p.reset_at))].sort((a,b)=>a-b);
        const segments = groups.map(g => g.filter(p => p.at >= start)).filter(g=>g.length);
        // Display continuity is deliberately looser than forecast coverage.
        const displaySegments = groupPoints(data.points,3599).map(g => g.filter(p => p.at >= start)).filter(g=>g.length);
        const gapConnectors = [];
        for (let i=1; i<displaySegments.length; i++) {
          const a=displaySegments[i-1].at(-1), b=displaySegments[i][0];
          if (!ledger && b.at-a.at >= 3600 && groupPoints([a,b],Infinity).length === 1) gapConnectors.push([a,b]);
        }
        const milestones = [];
        for (const g of segments) for (let i=1; i<g.length; i++) {
          const a=g[i-1], b=g[i];
          for (const level of [90,75,50,25,10]) if (a.remaining_percent > level && b.remaining_percent <= level) milestones.push({at:ledger ? b.at : a.at+(a.remaining_percent-level)/(a.remaining_percent-b.remaining_percent)*(b.at-a.at),remaining_percent:level,kind:'milestone'});
        }
        const forecastGroups = Array.isArray(data.forecast_points) ? groupPoints(data.forecast_points) : groups;
        const g = forecastGroups[forecastGroups.length-1] || [], last = g[g.length-1];
        const observed = data.observed_at;
        const fresh = Number.isFinite(observed) && observed <= now+5 && now-observed <= (ledger ? 90 : gap);
        function project(window, kind, available = false) {
          if (data.stale || !fresh || !last || (!ledger && now-last.at > gap)) return {forecast:null,reason:'Latest allowance reading is out of date.'};
          if (!valid(data.remaining_percent) || !(data.reset_at > now) || (last.reset_at && last.reset_at !== data.reset_at) || last.remaining_percent !== data.remaining_percent) return {forecast:null,reason:'Current allowance or reset time is unavailable or has changed.'};
          // A delayed provider poll is not evidence of idle time. Measure its
          // pace through the last actual observation, not through wall time.
          const measuredAt = ledger ? now : last.at;
          let seconds=0, consumed=0, depletedSeconds=0, resetCount=0, previousCoveredReset=null, firstComparableAt=measuredAt;
          const cutoff=measuredAt-window, evidence=available?forecastGroups:[g];
          for (let index=0; index<evidence.length; index++) {
            const group=evidence[index], tail=group.at(-1);
            if (last.window_minutes && tail.window_minutes && last.window_minutes!==tail.window_minutes) continue;
            if(tail.at>=cutoff)firstComparableAt=Math.min(firstComparableAt,group[0].at);
            const before=seconds;
            for (let i=1; i<group.length; i++) {
              const a=group[i-1], b=group[i], from=Math.max(cutoff,a.at), to=Math.min(measuredAt,b.at);
              if (!(to>from)) continue;
              const duration=to-from;
              seconds+=duration;
              consumed+=(a.remaining_percent-b.remaining_percent)*(ledger?1:duration/(b.at-a.at));
              if(a.remaining_percent===0 && b.remaining_percent===0) depletedSeconds+=duration;
            }
            if(seconds>before){if(available && previousCoveredReset!==null && previousCoveredReset!==group[0].reset_at)resetCount++;previousCoveredReset=tail.reset_at;}
          }
          // The local ledger observes idle time through Now, unlike a sampled provider.
          if(ledger && last.at<measuredAt){const duration=measuredAt-Math.max(cutoff,last.at);if(duration>0){firstComparableAt=Math.min(firstComparableAt,last.at);seconds+=duration;if(last.remaining_percent===0)depletedSeconds+=duration;}}
          if (!(seconds > 0)) return {forecast:null,reason:'A second timestamped allowance reading is needed to measure a pace.'};
          if (!available && seconds<window) return {forecast:null,reason:'Needs a complete hour of recent history.'};
          const rate = consumed/seconds;
          if (rate < 0) return {forecast:null,reason:'Remaining allowance increased during the projection window.'};
          const endAt = data.remaining_percent === 0 ? now : rate > 0 ? Math.min(data.reset_at,now+data.remaining_percent/rate) : data.reset_at;
          const end = {at:endAt,remaining_percent:Math.max(0,data.remaining_percent-rate*(endAt-now)),kind};
          if (available) for (const level of [90,75,50,25,10]) if (rate > 0 && data.remaining_percent > level && end.remaining_percent <= level) milestones.push({at:now+(data.remaining_percent-level)/rate,remaining_percent:level,kind:kind+' milestone'});
          return {forecast:{rate,seconds,consumed,depletedSeconds,resetCount,lookback:Math.min(window,measuredAt-firstComparableAt),start:{at:now,remaining_percent:data.remaining_percent,kind},end},reason:''};
        }
        const average = project(86400,'forecast',true), hourly = project(3600,'forecast hourly');
        const dailyBudget = !data.stale && fresh && valid(data.remaining_percent) && data.reset_at > now ? data.remaining_percent*86400/(data.reset_at-now) : null;
        const sessions = !ledger && Array.isArray(data.sessions) ? data.sessions.filter(s=>s && Number.isFinite(s.start_at) && Number.isFinite(s.end_at) && s.start_at>0 && s.end_at>s.start_at && s.end_at<=now && s.end_at>=start && valid(s.used_percent) && s.used_percent>0 && s.estimated===true).map(s=>({...s,current:s.current===true && fresh && !data.stale})) : [];
        return {start,now,resets,segments,displaySegments,gapConnectors,milestones,forecast:average.forecast,forecastHourly:hourly.forecast,forecastReason:average.reason,hourlyReason:hourly.reason,dailyBudget,ledger,sessions};
      }
      function usageHistoryTrend(segment, ledger = false) {
        if (segment.length < 2) return segment.slice();
        // Display only: time-weight sampled observations, or step-held ledger
        // balances, so event/poll density cannot bias the moving average.
        // Never mix gap/reset segments or alter the raw forecast evidence.
        const first=segment[0], last=segment[segment.length-1], area=[0];
        const window=Math.max(900,(last.at-first.at)/80), step=window/3;
        for (let i=1; i<segment.length; i++) area.push(area[i-1]+(segment[i].at-segment[i-1].at)*(ledger ? segment[i-1].remaining_percent : (segment[i].remaining_percent+segment[i-1].remaining_percent)/2));
        const integral = at => {
          if (at <= first.at) return (at-first.at)*first.remaining_percent;
          if (at >= last.at) return area[area.length-1]+(at-last.at)*last.remaining_percent;
          let lo=0, hi=segment.length-1;
          while (hi-lo>1) { const mid=Math.floor((lo+hi)/2); if (segment[mid].at<=at) lo=mid; else hi=mid; }
          const a=segment[lo], b=segment[hi], dt=at-a.at;
          return area[lo]+a.remaining_percent*dt+(ledger ? 0 : (b.remaining_percent-a.remaining_percent)*dt*dt/(2*(b.at-a.at)));
        };
        const trend=[first];
        for (let at=first.at+step; at<last.at; at+=step) {
          const mean=(integral(at+window/2)-integral(at-window/2))/window;
          trend.push({at,remaining_percent:Math.max(last.remaining_percent,Math.min(trend[trend.length-1].remaining_percent,mean))});
        }
        trend.push(last);
        return trend;
      }
      function usageHistoryPath(segment, x, y) {
        if (!segment.length) return '';
        let path = 'M '+x(segment[0].at)+' '+y(segment[0].remaining_percent);
        const knots=[segment[0]];
        for (let i=1; i<segment.length; i++) {
          const a=segment[i-1], b=segment[i];
          for (const level of [90,75,50,25,10]) if (a.remaining_percent > level && b.remaining_percent < level) knots.push({at:a.at+(a.remaining_percent-level)/(a.remaining_percent-b.remaining_percent)*(b.at-a.at),remaining_percent:level});
          knots.push(b);
        }
        const slopes=knots.slice(1).map((p,i)=>(p.remaining_percent-knots[i].remaining_percent)/(p.at-knots[i].at));
        // Shared, slope-limited tangents avoid easing to a stop at every knot.
        // Controls stay inside each pair of balances, including flat intervals.
        const tangents=knots.map((p,i)=>i===0 ? slopes[0] : i===knots.length-1 ? slopes[i-1] : slopes[i-1]*slopes[i]>0 ? Math.sign(slopes[i])*Math.min(Math.abs(slopes[i-1]),Math.abs(slopes[i])) : 0);
        for (let i=1; i<knots.length; i++) {
          const p=knots[i-1], q=knots[i], dt=(q.at-p.at)/3;
          path += ' C '+x(p.at+dt)+' '+y(p.remaining_percent+tangents[i-1]*dt)+' '+x(q.at-dt)+' '+y(q.remaining_percent-tangents[i]*dt)+' '+x(q.at)+' '+y(q.remaining_percent);
        }
        return path;
      }
      // END usage history model

      // BEGIN usage history controller
      const historyEl = id => document.getElementById('usage-history-' + id);
      const historyDialog = historyEl('dialog');
      let historyProvider = '', historyProfile = '', historyWindow = '', historyData = null;
      let historyEpoch = 0, historyController = null, historyOrigin = null, historyView = null;
      let historyPinned = false, historyDragging = false, historyIndex = 0, historySelection = null;
      const historyPercent = value => Number(value.toFixed(1)).toLocaleString();
      function historyDuration(seconds) {
        const n = Math.abs(seconds);
        if (n < 60) return Math.round(n) + ' sec';
        if (n < 3600) return Math.round(n/60) + ' min';
        const value = Number((n/(n < 86400 ? 3600 : 86400)).toFixed(1));
        return historyPercent(value) + (n < 86400 ? ' hour' : ' day') + (value === 1 ? '' : 's');
      }
      function historyCoverage(seconds) {
        const minutes=Math.floor(seconds/60), hours=Math.floor(minutes/60), rest=minutes%60;
        return hours>0 ? hours+' hour'+(hours===1?'':'s')+(rest?' '+rest+' min':'') : historyDuration(seconds);
      }
      function historyClearSelection() {
        historyPinned = false; historyDragging = false; historySelection = null;
        historyEl('tooltip').hidden = true; historyEl('unpin').hidden = true;
        historyEl('cursor')?.setAttribute('visibility','hidden');
      }
      function historyInspect(point, announce = false) {
        if (!point || !historyView) return;
        historySelection = point;
        const projected = point.kind?.startsWith('forecast'), milestone = point.kind?.includes('milestone');
        const text = historyPercent(point.remaining_percent) + '% remaining · ' + new Date(point.at*1000).toLocaleString() + ' · ' + (projected ? 'Projected · Recent average' : milestone ? (historyData.provider === 'brave' ? 'Recorded threshold crossing' : 'Approximate threshold crossing') : 'Recorded') + (historyPinned ? ' · pinned' : '');
        historyEl('tip-text').textContent = text;
        const tip = historyEl('tooltip'); tip.hidden = false; tip.classList.toggle('pinned',historyPinned);
        historyEl('unpin').hidden = !historyPinned;
        const tipWidth=tip.offsetWidth||260, tipHeight=tip.offsetHeight||100;
        const bounds=historyEl('chart').getBoundingClientRect();
        tip.style.left = Math.max(4,Math.min(bounds.width-tipWidth-4,historyView.x(point.at)*bounds.width/historyView.width-tipWidth/2)) + 'px';
        tip.style.top = Math.max(4,Math.min(bounds.height-tipHeight-4,(historyView.y(point.remaining_percent)-historyView.viewTop)*bounds.height/historyView.height-tipHeight-12)) + 'px';
        historyEl('cursor')?.setAttribute('visibility','visible');
        for (const key of ['x1','x2']) historyEl('cursor-line')?.setAttribute(key,historyView.x(point.at));
        historyEl('cursor-point')?.setAttribute('cx',historyView.x(point.at));
        historyEl('cursor-point')?.setAttribute('cy',historyView.y(point.remaining_percent));
        if (announce) historyEl('selection').textContent = text;
      }
      function renderUsageHistory() {
        if (!historyDialog.open || !historyData) return;
        const data = historyData, now = Math.floor(Date.now()/1000), model = usageHistoryModel(data,historyEl('range').value,now);
        const current = typeof data.remaining_percent === 'number' && Number.isFinite(data.remaining_percent) && data.remaining_percent >= 0 && data.remaining_percent <= 100;

        historyEl('value').textContent = current ? (data.provider === 'brave' && typeof data.remaining_count === 'number' ? data.remaining_count.toLocaleString() + ' searches left' : historyPercent(data.remaining_percent) + '% left') : 'Unavailable';
        historyEl('reset').textContent = data.reset_at > now ? 'Resets in ' + historyDuration(data.reset_at-now) : 'Reset time unavailable';
        const readingAge = Number.isFinite(data.observed_at) && data.observed_at > 0 ? Math.max(0,now-data.observed_at) : null;
        const outdated = data.stale || (readingAge !== null && readingAge > (model.ledger ? 90 : data.gap_seconds > 0 ? data.gap_seconds : 180));
        historyEl('message').textContent = data.warning || (outdated ? (readingAge !== null ? 'Allowance last checked ' + historyDuration(readingAge) + ' ago; current allowance may have changed.' : 'Last-known observations; current allowance may have changed.') : readingAge > 60 ? 'Allowance last checked ' + historyDuration(readingAge) + ' ago; updates are delayed.' : '');
        const availableWindows = data.provider === 'chatgpt' && Array.isArray(data.windows) ? data.windows.filter(w=>typeof w.id==='string' && typeof w.label==='string') : [];
        historyEl('scope').textContent = (data.provider === 'chatgpt' ? 'ChatGPT · ' + (availableWindows.find(w=>w.id===historyWindow)?.label || 'Codex-reported allowance') : data.scope) + (data.stale ? ' · last known' : '');
        historyEl('window-label').hidden = availableWindows.length < 2;
        const select = historyEl('window'); select.replaceChildren();
        for (const w of availableWindows) { const option = document.createElement('option'); option.value = w.id; option.textContent = w.label; select.append(option); }
        select.value = historyWindow;
        const forecast = model.forecast, overBudget = !!forecast && forecast.end.at < data.reset_at;
        historyEl('estimate').textContent = forecast ? data.remaining_percent === 0 ? 'Allowance depleted' : forecast.rate === 0 ? 'No usage recorded in the observed history' : overBudget ? 'May run out in about ' + historyDuration(forecast.end.at-now) : 'About ' + historyPercent(forecast.end.remaining_percent) + '% projected at reset' : 'Forecast unavailable';
        historyEl('estimate').classList.toggle('over-budget',overBudget);
        const shortHistory=forecast && forecast.lookback<86400, partialHistory=forecast && forecast.lookback-forecast.seconds>1;
        historyEl('basis').textContent = forecast ? 'Forecast: '+(shortHistory?'recent '+historyCoverage(forecast.lookback):'past 24 hours')+' · '+historyCoverage(forecast.seconds)+' covered'+(forecast.resetCount?' · spans a reset':'') : model.forecastReason;
        historyEl('budget').textContent = model.dailyBudget !== null ? 'Daily budget: ' + historyPercent(model.dailyBudget) + '% / day' : 'Daily budget unavailable';
        historyEl('average').textContent = forecast ? (shortHistory?'Short-term pace: ':partialHistory?'Covered-history pace: ':'Past 24 hours: ') + historyPercent(forecast.rate*86400) + '% / day' : '';
        historyEl('comparison').textContent = forecast && model.dailyBudget !== null ? (overBudget ? 'Above budget' : 'Within budget')+(partialHistory?' · partial coverage':'') : '';
        historyEl('comparison').classList.toggle('over-budget',overBudget);
        historyEl('rate').textContent = forecast ? historyPercent(forecast.consumed)+'% consumed, including observed idle time across '+historyDuration(forecast.seconds)+' of covered history. Pace: '+historyPercent(forecast.rate*86400)+'% / day.'+(forecast.depletedSeconds?' Allowance was depleted for '+historyCoverage(forecast.depletedSeconds)+'; consumption excludes demand blocked by the limit.':'') : model.forecastReason;
        historyEl('hourly-rate').textContent = model.forecastHourly ? model.forecastHourly.rate === 0 ? 'Last hour: no usage recorded.' : 'Last hour: ' + historyPercent(model.forecastHourly.rate*3600) + '% used. If that pace continues: ' + (model.forecastHourly.end.at === data.reset_at ? 'resets before running out.' : 'about ' + historyDuration(model.forecastHourly.end.at-now) + ' left.') : 'Last hour: ' + model.hourlyReason;
        const earlier = data.tracking_started_at > model.start || (!model.ledger && model.segments[0]?.[0]?.at > model.start);
        historyEl('note').textContent = (data.provider === 'brave' ? 'Agent cap · ' : '') + 'Recorded line is a time-smoothed trend (15-minute minimum window); inspection shows exact readings. ' + (model.ledger ? '' : 'Dotted connectors bridge gaps of an hour or more; shorter gaps are connected solidly. Connectors are not additional readings or forecast evidence. ') + 'Threshold markers use raw readings. ' + (earlier ? 'Earlier history unavailable · ' : '') + 'Estimates only.';
        const currentSession=model.sessions.find(s=>s.current);
        if(currentSession){const duration=currentSession.end_at-currentSession.start_at, pace=currentSession.used_percent/duration;historyEl('hourly-rate').textContent+='\nCurrent session · estimated: '+historyPercent(currentSession.used_percent)+'% used over '+historyDuration(duration)+'. If sustained continuously: '+historyDuration(data.remaining_percent/pace)+' until depletion, or reset if sooner. This is not the daily forecast.';}
        if(data.sessions_truncated)historyEl('note').textContent+=' Session coverage is bounded; earlier sessions or session beginnings may be incomplete.';
        const plot = historyEl('plot');
        if (!model.segments.length || (data.provider === 'brave' && !current)) {
          plot.innerHTML = ''; historyView = null; historyClearSelection();
          if (!historyEl('message').textContent) historyEl('message').textContent = data.provider === 'brave' && !current ? 'Agent cap is disabled. Search tracking continues, but remaining allowance has no percentage until a cap is enabled.' : 'No recorded history for this window yet. Missing data does not mean no allowance remains.';
          return;
        }
        // Crop unused margins while retaining the original data-axis geometry.
        const width = Math.max(290,plot.clientWidth || 800), height = width < 500 ? 310 : 330, viewTop=20, viewHeight=height-24;
        const left=40,right=width-14,top=61,bottom=height-37,lookback=Math.max(60,now-model.start);
        const future = historyEl('range').value === 'period' && data.reset_at > now ? data.reset_at-now : lookback*2/3;
        const end = now+Math.max(60,future), x = at => left+(at-model.start)/(end-model.start)*(right-left), y = value => bottom-value/100*(bottom-top);
        const options = [...model.segments.flat().map(p=>({...p,kind:'sample'})),...model.milestones.filter(p=>p.at<=end)];
        if (forecast) options.push({...forecast.end,at:Math.min(end,forecast.end.at),remaining_percent:Math.max(0,data.remaining_percent-forecast.rate*(Math.min(end,forecast.end.at)-now))});
        options.sort((a,b)=>a.at-b.at);
        const focused = document.activeElement?.id === 'usage-history-chart';
        const selectedIndex=focused && historySelection ? options.findIndex(p=>p.kind===historySelection.kind && (p.kind==='forecast' || (p.remaining_percent===historySelection.remaining_percent && (p.kind.startsWith('forecast') || p.at===historySelection.at)))) : -1;
        historyView = {x,y,width,height:viewHeight,viewTop,options,segments:model.displaySegments,top,bottom}; historyIndex = selectedIndex>=0?selectedIndex:Math.max(0,options.findLastIndex(p=>p.at<=now));
        const text = (px,py,label,anchor='start',color='var(--muted)') => '<text x="'+px+'" y="'+py+'" text-anchor="'+anchor+'" fill="'+color+'" font-size="10">'+label+'</text>';
        const line = (at,kind,dash,color) => '<line id="usage-history-'+kind+'" x1="'+x(at)+'" x2="'+x(at)+'" y1="'+(top-4)+'" y2="'+bottom+'" stroke="'+color+'"'+(dash?' stroke-dasharray="'+dash+'"':'')+'/>';
        let svg = '';
        for (const value of [100,50,0]) svg += '<line x1="'+left+'" x2="'+right+'" y1="'+y(value)+'" y2="'+y(value)+'" stroke="var(--line)"/>'+text(left-7,y(value)+4,value+'%','end');
        const markers = [[model.start,historyEl('range').value==='period'?'Period start':historyEl('range').value==='week'?'1 week ago':'24 hours ago'],[now-86400,'24 hours ago'],[now-3600,'1 hour ago']];
        let previous = -Infinity;
        for (const [at,label] of markers) if (at>=model.start && x(at)-previous>85 && x(now)-x(at)>5) { previous=x(at); svg += line(at,'marker-'+at,'3 5','var(--muted)')+text(x(at),top-17,label,at===model.start?'start':'end'); }
        svg += line(now,'now','','#dce4dc')+text(x(now),bottom+23,'Now','middle','#dce4dc');
        for (const segment of model.displaySegments) {
          const path = usageHistoryPath(usageHistoryTrend(segment,model.ledger),x,y);
          svg += '<path class="usage-history-recorded" d="'+path+'" fill="none" stroke="var(--accent)" stroke-width="2.5" stroke-linejoin="round"/>';
        }
        for (const [a,b] of model.gapConnectors) svg += '<path class="usage-history-gap" d="M '+x(a.at)+' '+y(a.remaining_percent)+' L '+x(b.at)+' '+y(b.remaining_percent)+'" fill="none" stroke="var(--accent)" stroke-width="2" stroke-dasharray="1 5" stroke-linecap="round"/>';
        if (model.forecast) { const at=Math.min(end,model.forecast.end.at), remaining=Math.max(0,data.remaining_percent-model.forecast.rate*(at-now)); svg += '<path id="usage-history-forecast" d="M '+x(now)+' '+y(data.remaining_percent)+' L '+x(at)+' '+y(remaining)+'" fill="none" stroke="var(--accent)" stroke-width="2" stroke-dasharray="5 6"/>'; }
        for (const [i,p] of options.entries()) if (p.kind.includes('milestone')) svg += '<circle class="usage-history-milestone" data-index="'+i+'" cx="'+x(p.at)+'" cy="'+y(p.remaining_percent)+'" r="4" fill="var(--field)" stroke="var(--accent)" stroke-width="1.7" tabindex="0" role="button" aria-label="'+p.remaining_percent+'% remaining threshold'+(p.kind.startsWith('forecast')?' · Recent average':'')+'. Press Enter to pin."/>';
        if (data.reset_at > now && data.reset_at <= end) svg += line(data.reset_at,'reset-marker','6 4','#c6ad7d')+text(x(data.reset_at),top-17,'Reset','end','#c6ad7d');
        else if (data.reset_at > end) historyEl('reset').textContent += ' · beyond chart';
        for (const at of model.resets) svg += line(at,'past-reset-'+at,'6 4','#c6ad7d')+text(x(at),top-32,'Reset',x(at)-left<40?'start':'end','#c6ad7d');
        svg += '<g id="usage-history-cursor" visibility="hidden" pointer-events="none"><line id="usage-history-cursor-line" y1="'+top+'" y2="'+bottom+'" stroke="#dce4dc" stroke-dasharray="2 3"/><circle id="usage-history-cursor-point" r="5" fill="var(--accent)" stroke="var(--field)" stroke-width="2"/></g>';
        plot.innerHTML = '<svg id="usage-history-chart" viewBox="0 '+viewTop+' '+width+' '+viewHeight+'" tabindex="0" role="group" aria-label="Remaining allowance. Recorded history is solid; gaps of an hour or more are dotted; the recent-average projection is dashed green." aria-describedby="usage-history-instructions">'+svg+'</svg>';
        bindUsageHistoryChart();
        if (historyPinned && historySelection) {
          if(historySelection.kind?.startsWith('forecast')){
            const selected=options.find(p=>p.kind===historySelection.kind && (p.kind==='forecast' || p.remaining_percent===historySelection.remaining_percent));
            if(!selected)historyClearSelection();else historyInspect(selected);
          }else historyInspect(historySelection);
        }
        else if(focused && selectedIndex>=0)historyInspect(options[historyIndex]);
        else historyClearSelection();
        if (focused) historyEl('chart')?.focus({preventScroll:true});
      }
      function bindUsageHistoryChart() {
        const svg = historyEl('chart'); if (!svg || !historyView) return;
        const nearest = event => {
          const r=svg.getBoundingClientRect(), px=(event.clientX-r.left)/r.width*historyView.width, py=historyView.viewTop+(event.clientY-r.top)/r.height*historyView.height;
          const distance=p=>Math.hypot((historyView.x(p.at)-px)*r.width/historyView.width,(historyView.y(p.remaining_percent)-py)*r.height/historyView.height);
          const closest=points=>points.reduce((a,b)=>!a||distance(b)<distance(a)?b:a,null);
          // Exact observations and threshold dots win near their true positions.
          const close=historyView.options.filter(p=>distance(p)<=12);
          if(close.length)return closest(close);
          // The smoothed drawing may differ from raw readings. Hit the actual
          // visible curve, then inspect a real reading from that same segment;
          // never fabricate a balance or activate a blank full-height region.
          for(const [index,path] of [...svg.querySelectorAll('.usage-history-recorded, #usage-history-forecast')].entries()){
            // Search by Euclidean distance, not X: a sideways offset beside a
            // steep curve can otherwise clamp to a far-away endpoint. Bound
            // work per pointer event, then refine the best length interval.
            const length=path.getTotalLength(),step=length/64;
            const pathDistance=at=>{const p=path.getPointAtLength(at);return Math.hypot((p.x-px)*r.width/historyView.width,(p.y-py)*r.height/historyView.height);};
            let best=0,bestDistance=pathDistance(0);
            for(let i=1;i<=64;i++){const at=i*step,d=pathDistance(at);if(d<bestDistance){best=at;bestDistance=d;}}
            let lo=Math.max(0,best-step),hi=Math.min(length,best+step);
            for(let i=0;i<16;i++){const a=lo+(hi-lo)/3,b=hi-(hi-lo)/3,da=pathDistance(a),db=pathDistance(b);bestDistance=Math.min(bestDistance,da,db);if(da<db)hi=b;else lo=a;}
            if(bestDistance>12)continue;
            const segment=historyView.segments[index];
            return closest(historyView.options.filter(p=>path.id==='usage-history-forecast'?p.kind.startsWith('forecast'):!p.kind.startsWith('forecast') && p.at>=segment[0].at && p.at<=segment.at(-1).at));
          }
          return null;
        };
        svg.onpointermove = event => { if (!historyPinned || historyDragging) {const point=nearest(event);if(point)historyInspect(point);else if(!historyDragging)historyClearSelection();} };
        svg.onpointerleave = () => { if (!historyPinned && !historyDragging) historyClearSelection(); };
        svg.onpointerdown = event => { if (event.button !== 0) return; const point=nearest(event);if(!point){historyClearSelection();return;} historyDragging=true; historyPinned=false; svg.setPointerCapture?.(event.pointerId); historyInspect(point); };
        svg.onpointerup = event => { if (!historyDragging) return; historyDragging=false;const point=nearest(event);if(point){historyPinned=true;historyInspect(point,true);}else historyClearSelection(); if (svg.hasPointerCapture?.(event.pointerId)) svg.releasePointerCapture(event.pointerId); };
        svg.onpointercancel = historyClearSelection;
        svg.onkeydown = event => {
          if (event.target !== svg) return;
          if (['ArrowLeft','ArrowRight','Home','End'].includes(event.key)) {
            event.preventDefault(); historyPinned=false;
            historyIndex=event.key==='Home'?0:event.key==='End'?historyView.options.length-1:Math.max(0,Math.min(historyView.options.length-1,historyIndex+(event.key==='ArrowRight'?1:-1)));
            historyInspect(historyView.options[historyIndex],true);
          } else if (['Enter',' '].includes(event.key)) { event.preventDefault(); historyPinned=!historyPinned; historyInspect(historyView.options[historyIndex],true); }
          else if (event.key==='Escape') { event.preventDefault(); event.stopPropagation(); if(historySelection)historyClearSelection();else usageHistoryClose(); }
        };
        for (const dot of svg.querySelectorAll('.usage-history-milestone')) {
          const point=historyView.options[Number(dot.dataset.index)];
          dot.onfocus=()=>{if(!historyPinned)historyInspect(point,true);};
          dot.onclick=event=>{event.stopPropagation();historyPinned=true;historyInspect(point,true);};
          dot.onkeydown=event=>{if(['Enter',' '].includes(event.key)){event.preventDefault();event.stopPropagation();historyPinned=true;historyInspect(point,true);}else if(event.key==='Escape'){event.preventDefault();event.stopPropagation();if(historySelection)historyClearSelection();else usageHistoryClose();}};
        }
      }
      function abortUsageHistory() { ++historyEpoch; historyController?.abort(); historyController=null; }
      function usageHistoryClose(restore = true) {
        abortUsageHistory(); historyClearSelection(); historyData=null; historyView=null; historyProvider='';
        historyEl('details').open=false;
        if (historyDialog.open) historyDialog.close();
        const origin=historyOrigin; historyOrigin=null;
        if (restore && origin) origin.focus({preventScroll:true});
      }
      async function usageHistoryRead() {
        if (!historyDialog.open || !historyProvider || chatApp.hidden || document.hidden) return;
        abortUsageHistory();
        const epoch=historyEpoch, provider=historyProvider, profile=historyProfile, controller=new AbortController(); historyController=controller;
        const params=new URLSearchParams();
        if (provider==='chatgpt') params.set('profile_id',profile);
        params.set('range',historyEl('range').value);
        if (provider==='chatgpt' && historyWindow) params.set('window_id',historyWindow);
        const timer=setTimeout(()=>controller.abort(),12000);
        try {
          const response=await fetch((provider==='chatgpt'?'/api/usage/history?':'/api/research/history?')+params,{cache:'no-store',signal:controller.signal});
          const result=await response.json();
          if (epoch!==historyEpoch || !historyDialog.open || (provider==='chatgpt' && profile!==activeProfileID)) return;
          if (!response.ok || result.provider!==provider || typeof result.scope!=='string' || !Array.isArray(result.points)) throw new Error('Invalid history');
          historyData=result; historyWindow=provider==='chatgpt' && typeof result.window_id==='string'?result.window_id:'';
          renderUsageHistory();
        } catch (_) {
          if (epoch!==historyEpoch || !historyDialog.open) return;
          if (historyData) { historyData={...historyData,stale:true}; renderUsageHistory(); }
          historyEl('message').textContent='Usage history could not be loaded. '+(historyData?'Showing last-known observations. ':'')+'Try another range or reopen to retry.';
        } finally { clearTimeout(timer); if(epoch===historyEpoch)historyController=null; }
      }
      async function usageHistoryOpen(provider,origin) {
        usageHistoryClose(false); historyProvider=provider; historyProfile=activeProfileID; historyOrigin=origin; historyWindow='';
        historyEl('range').value='24h'; historyEl('title').textContent=provider==='chatgpt'?'ChatGPT usage':'Brave Search usage';
        historyEl('scope').textContent=provider==='chatgpt'?'Codex-reported allowance':'Brave Search · Agent cap, not provider billing';
        historyEl('window-label').hidden=true; historyEl('value').textContent='Unavailable'; historyEl('reset').textContent=''; historyEl('plot').innerHTML='';
        historyEl('message').textContent='Loading recorded history…';
        for (const id of ['estimate','basis','budget','average','comparison','rate','hourly-rate']) historyEl(id).textContent='';
        historyDialog.showModal(); historyEl('close').focus({preventScroll:true});
        await usageHistoryRead();
      }
      for (const provider of ['chatgpt','brave']) historyEl('open-'+provider)?.addEventListener('click',()=>{void usageHistoryOpen(provider,historyEl('open-'+provider));});
      historyEl('close')?.addEventListener('click',()=>usageHistoryClose());
      historyEl('unpin')?.addEventListener('click',historyClearSelection);
      document.addEventListener('pointerdown',event=>{
        if(!historyDialog.open)return;
        if(historyEl('details').open && !historyEl('details').contains(event.target))historyEl('details').open=false;
        if(!historyEl('chart-wrap').contains(event.target))historyClearSelection();
      });
      historyEl('details')?.addEventListener('keydown',event=>{if(event.key==='Escape' && historyEl('details').open){event.preventDefault();event.stopPropagation();historyEl('details').open=false;historyEl('details-toggle').focus({preventScroll:true});}});
      historyEl('range')?.addEventListener('change',()=>{historyClearSelection();historyData=null;historyEl('plot').innerHTML='';return usageHistoryRead();});
      historyEl('window')?.addEventListener('change',()=>{historyWindow=historyEl('window').value;historyClearSelection();historyData=null;historyEl('plot').innerHTML='';return usageHistoryRead();});
      historyDialog?.addEventListener('cancel',event=>{event.preventDefault();if(historyEl('details').open){historyEl('details').open=false;historyEl('details-toggle').focus({preventScroll:true});}else if(historySelection)historyClearSelection();else usageHistoryClose();});
      historyDialog?.addEventListener('close',()=>{if(!historyDialog.open && historyProvider)usageHistoryClose();});
      historyDialog?.addEventListener('click',event=>{if(event.target===historyDialog){const r=historyDialog.getBoundingClientRect();if(event.clientX<r.left||event.clientX>r.right||event.clientY<r.top||event.clientY>r.bottom)usageHistoryClose();}});
      if (typeof ResizeObserver !== 'undefined' && historyEl('chart-wrap')) new ResizeObserver(()=>{if(historyDialog.open)renderUsageHistory();}).observe(historyEl('chart-wrap'));
      // END usage history controller

      // BEGIN usage history refresh
      let usageMonitorTimer = null, usageMonitorEpoch = 0, searchMetadataController = null;
      function usageMonitorVisible() { return !chatApp.hidden && !document.hidden && (!settingsPanel.hidden || historyDialog.open); }
      function stopUsageMonitor() {
        ++usageMonitorEpoch; clearTimeout(usageMonitorTimer); usageMonitorTimer=null;
        searchMetadataController?.abort(); searchMetadataController=null;
      }
      async function refreshSearchMetadata() {
        if (!usageMonitorVisible() || searchBusy || !searchData || searchMetadataController) return;
        const epoch=usageMonitorEpoch, searchVersion=searchEpoch, previous=searchData, controller=new AbortController(); searchMetadataController=controller;
        const timer=setTimeout(()=>controller.abort(),12000);
        try {
          const response=await fetch('/api/research/settings',{cache:'no-store',signal:controller.signal});
          const result=await response.json();
          if (!response.ok || epoch!==usageMonitorEpoch || searchVersion!==searchEpoch || searchBusy || searchData!==previous || !usageMonitorVisible()) return;
          // acceptSearchSettings preserves cap drafts and their conflict revision.
          // This path never sets searchBusy or clears a credential draft.
          acceptSearchSettings(result.settings); renderSearchSettings();
        } catch (_) { /* Retain cached metadata and editable drafts on a poll failure. */ }
        finally { clearTimeout(timer); if(searchMetadataController===controller)searchMetadataController=null; }
      }
      function startUsageMonitor() {
        clearTimeout(usageMonitorTimer); usageMonitorTimer=null;
        if (!usageMonitorVisible()) return;
        usageMonitorTimer=setTimeout(()=>{
          usageMonitorTimer=null;
          if (!usageMonitorVisible()) return;
          void refreshSearchMetadata();
          if (historyDialog.open && !historyController) void usageHistoryRead();
          startUsageMonitor();
        },60000);
      }
      document.addEventListener('visibilitychange',()=>{
        if(document.hidden){stopUsageMonitor();abortUsageHistory();}
        else if(usageMonitorVisible()){void refreshSearchMetadata();if(historyDialog.open)void usageHistoryRead();startUsageMonitor();}
      });
      window.addEventListener('focus',()=>{
        if(!usageMonitorVisible())return;
        void refreshSearchMetadata();if(historyDialog.open&&!historyController)void usageHistoryRead();
        if(usageVisible()&&!usageBusy)void usageRequest('status',undefined,true);
        startUsageMonitor();
      });
      window.addEventListener('pagehide',()=>{stopUsageMonitor();abortUsageHistory();});
      // END usage history refresh

      // Allowance shares the selected Codex connection with conversations.
      const usageElement = id => document.getElementById('usage-' + id);
      const usagePanel = usageElement('panel');
      let usageProfile = '', usageData = null, usageEpoch = 0, usageTimer = null;
      let usageBusy = false, usageController = null;
      let deviceLogin = null, deviceEpoch = 0, deviceTimer = null, deviceController = null, deviceBusy = false, authorizationController = null;
      const resetEl = id => document.getElementById(id);
      const resetDialog = resetEl('reset-dialog'), resetLauncher = resetEl('use-reset');
      let resetTarget = null, resetOperation = null;

      function stopUsage(preserve = false) {
        ++usageEpoch;
        usageController?.abort(); usageController=null;
        stopUsageMonitor();
        if (!preserve && historyDialog.open) usageHistoryClose(false);
        clearTimeout(usageTimer);
        usageTimer = null;
        usageBusy = false;
        if (preserve) return;
        historyEl('open-chatgpt').disabled=true;
        usageProfile = '';
        usageData = null;
        usagePanel.hidden = true;
        closeResetConfirmation(false);
        resetEl('reset-history').open = false;
        resetFeedback('');
        renderResets();
      }
      function usageVisible() { return !settingsPanel.hidden && !chatApp.hidden && !document.hidden && Boolean(activeProfileID); }
      function syncUsage() {
        if (deviceLogin && !document.hidden && !settingsPanel.hidden && !chatApp.hidden && !deviceBusy) { clearTimeout(deviceTimer); deviceTimer = setTimeout(() => { void deviceRequest('status'); }, 2000); }
        startUsageMonitor();
        if (!usageVisible()) { stopUsage(true); usagePanel.hidden=true; startUsageMonitor(); return; }
        usagePanel.hidden = false;
        if (usageProfile === activeProfileID) { void usageRequest('status',undefined,true); return; }
        usageProfile = activeProfileID;
        usageData = null;
        void usageRequest('status');
      }
      function usagePoll() {
        clearTimeout(usageTimer);
        if (usageVisible()) {
          usageTimer = setTimeout(() => { void usageRequest('status',undefined,true); }, ['pending','checking'].includes(usageData?.state) ? 2000 : 60000);
        }
      }
      function usageDate(value) {
        if (typeof value !== 'number' || !Number.isFinite(value) || value <= 0) return '';
        const date = new Date(value * 1000);
        return Number.isFinite(date.getTime()) ? date.toLocaleString() : '';
      }
      function renderUsage() {
        historyEl('open-chatgpt').disabled=!activeProfileID || Boolean(connectionRefresh) || connectionBusy;
        if (!usageData) {
          usageElement('badge').textContent = 'Checking…';

          usageElement('windows').replaceChildren();
          usageElement('message').textContent = 'Checking usage availability…';
          usageElement('updated').textContent = '';
        }
        const data = usageData || {}, state = data.state;

        const stale = Boolean(data.snapshot?.stale);
        const badge = usageElement('badge');
        badge.textContent = usageBusy ? (usageData ? 'Refreshing…' : 'Checking…') : stale ? 'Last known' : ({connected:'Connected',disconnected:'Not connected',pending:'Awaiting approval',checking:'Checking…',expired:'Sign-in expired',unavailable:'Unavailable'}[state] || 'Unavailable');
        badge.className = state === 'connected' && !stale ? 'visually-hidden' : 'connection-badge warning';
        usageElement('refresh').disabled = usageBusy || Boolean(resetOperation) || !usageData || !['connected','unavailable'].includes(state) || connectionBusy || Boolean(connectionRefresh) || Boolean(deviceLogin);
        usageElement('refresh').setAttribute('aria-busy', String(usageBusy));
        usageElement('refresh').setAttribute('aria-label', badge.textContent + '. Refresh allowance');
        usageElement('message').textContent = data.available === false ? 'The Codex dependency is unavailable. ChatGPT conversations and allowance require Codex.' : stale ? 'Showing last-known allowance; these values may no longer be current.' : state === 'expired' ? 'Reconnect ChatGPT above to restore conversations and allowance.' : state === 'connected' ? 'Codex-reported allowance for your ChatGPT connection.' : state === 'checking' ? 'Checking your ChatGPT connection…' : state === 'pending' ? 'Waiting for OpenAI approval.' : 'Connect ChatGPT above to use conversations and allowance.';
        usageElement('message').hidden = state === 'connected' && !stale && data.available !== false;
        usageElement('error').textContent = data.error || '';
        usageElement('error').hidden = !data.error;

        const windows = usageElement('windows'); windows.replaceChildren();
        windows.classList.toggle('usage-stale', stale);
        if (state === 'connected' || (state === 'unavailable' && stale)) {
          for (const window of Array.isArray(data.snapshot?.windows) ? data.snapshot.windows : []) {
            const row = document.createElement('div'); row.className = 'quota-window';
            const label = document.createElement('div'); label.className = 'quota-label';
            const name = document.createElement('span'); name.textContent = window.window_minutes === 300 ? '5-hour window' : window.window_minutes === 10080 ? 'Weekly window' : window.label || 'Allowance window';
            const amount = document.createElement('strong');
            const valid = typeof window.used_percent === 'number' && Number.isFinite(window.used_percent) && window.used_percent >= 0 && window.used_percent <= 100;
            const remaining = valid ? Math.round((100 - window.used_percent) * 10) / 10 : null;
            amount.textContent = valid ? remaining + '% remaining' : 'Unavailable';
            label.append(amount, document.createTextNode(' · '), name);
            const reset = document.createElement('span'); reset.className = 'quota-reset';
            const renewal = settingsEasternTime(window.reset_at, false);
            reset.textContent = renewal && window.reset_at > Date.now() / 1000 ? 'Renews ' + renewal : 'Renewal time unavailable';
            reset.title = (renewal ? 'Renews ' + settingsEasternTime(window.reset_at) : 'Renewal time unavailable') + (typeof window.window_minutes === 'number' && Number.isFinite(window.window_minutes) && window.window_minutes > 0 ? ' · ' + window.window_minutes + '-minute window' : '');
            const summary = document.createElement('div'); summary.className = 'quota-summary'; summary.append(label, reset); row.append(summary);
            if (valid) {
              const track = document.createElement('div'); track.className = 'quota-track'; track.setAttribute('role', 'meter'); track.setAttribute('aria-label', name.textContent + ' remaining' + (stale ? ' (last known)' : '')); track.setAttribute('aria-valuemin', '0'); track.setAttribute('aria-valuemax', '100'); track.setAttribute('aria-valuenow', String(remaining));
              const fill = document.createElement('div'); fill.className = 'quota-fill'; fill.style.width = remaining + '%'; track.append(fill); row.append(track);
            }
            windows.append(row);
          }
          if (!windows.childElementCount) { const unavailable = document.createElement('p'); unavailable.textContent = 'Allowance windows are unavailable. Refresh to try again.'; windows.append(unavailable); }
        }
        const fetchedAt = data.snapshot?.fetched_at, age = Math.floor(Date.now() / 1000) - fetchedAt;
        usageElement('updated').textContent = data.snapshot ? (typeof fetchedAt === 'number' && Number.isFinite(fetchedAt) && usageDate(fetchedAt) ? age < 60 ? 'Updated just now' : 'Updated ' + historyDuration(age) + ' ago' : 'Update time unavailable') + (stale ? ' · stale' : '') : '';
        const updated = settingsEasternTime(fetchedAt);
        usageElement('updated').title = data.snapshot && updated ? 'Updated ' + updated : '';
        renderResets();
      }
      async function usageRequest(action, _unused, quiet = false) {
        if (!usageVisible() || usageBusy || resetOperation || !usageProfile) return false;
        const priorState = usageData?.state;
        let firstFetch = false;
        const profile = usageProfile, epoch = ++usageEpoch;
        const payload = {profile_id:profile,connection_id:usageData?.connection_id || ''};
        clearTimeout(usageTimer);
        usageBusy = true;
        const controller = new AbortController(); usageController=controller;
        const timeout = setTimeout(()=>controller.abort(),12000);
        if (!quiet) { usageElement('feedback').textContent = ''; renderUsage(); }
        else { // Revalidate the captured credit after this read, before accepting confirmation.
          resetLauncher.disabled = true;
          resetEl('confirm-reset').disabled = true;
        }
        try {
          const response = await fetch('/api/usage/' + action + (action === 'status' ? '?profile_id=' + encodeURIComponent(profile) : ''), action === 'status' ? {cache:'no-store',signal:controller.signal} : {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload),signal:controller.signal});
          const result = await response.json();
          if (epoch !== usageEpoch || profile !== activeProfileID || profile !== usageProfile || !usageVisible()) return false;
          if (!response.ok) throw new Error(result.error || 'Usage request failed. Please try again.');
          if (result.profile_id !== profile) throw new Error('Usage account changed. Refresh Settings to retry.');
          firstFetch = action === 'status' && ['pending','checking'].includes(priorState) && result.state === 'connected' && !result.snapshot;
          usageData = result;
          if (!deviceLogin && result.login && ['pending','checking'].includes(result.state)) beginDeviceLogin({...result.login,profile_id:profile,connection_id:result.connection_id});
          return true;
        } catch (error) {
          if (epoch !== usageEpoch || profile !== usageProfile || !usageVisible()) return false;
          if (usageData?.snapshot) usageData = {...usageData,snapshot:{...usageData.snapshot,stale:true},error:error.message};
          else usageData = {...(usageData || {profile_id:profile,available:false,state:'unavailable',connection_id:'',identity_match:'unverified'}),error:error.message};

          // A failed mutation may already have saved a new connection record.
          // Reload its precondition before allowing retry, never retarget a dialog.
          if (action !== 'status') {
            try {
              const recovery = await fetch('/api/usage/status?profile_id=' + encodeURIComponent(profile), {cache:'no-store'});
              const current = await recovery.json();
              if (epoch === usageEpoch && profile === usageProfile && profile === activeProfileID && usageVisible() && recovery.ok && current.profile_id === profile) {
                usageData = {...current,error:error.message};
                if (action === 'refresh' && current.snapshot) usageData.snapshot = {...current.snapshot,stale:true};
              }
            } catch (_) {} // Keep the original actionable failure and last-known data.
          }
          return false;
        } finally {
          clearTimeout(timeout); if (usageController===controller) usageController=null;
          if (epoch === usageEpoch) { usageBusy = false; renderUsage(); if (firstFetch) void usageRequest('refresh'); else usagePoll(); }
        }
      }
      usageElement('refresh').addEventListener('click', () => { void usageRequest(usageData?.state === 'unavailable' ? 'status' : 'refresh'); });

      function settingsEasternTime(at, full = true) {
        if (typeof at !== 'number' || !Number.isFinite(at) || at <= 0) return '';
        const date = new Date(at * 1000);
        if (!Number.isFinite(date.getTime())) return '';
        const timeZone = 'America/New_York';
        return date.toLocaleDateString('en-US', {timeZone, month:'short', day:'numeric', year:full ? 'numeric' : undefined})
          + (full ? ' at ' : ', ') + date.toLocaleTimeString('en-US', {timeZone, hour:'numeric', minute:'2-digit'}) + (full ? ' ET' : '');
      }
      function resetTime(at) {
        const time = document.createElement('time');
        time.textContent = settingsEasternTime(at);
        time.dateTime = new Date(at * 1000).toISOString();
        return time;
      }
      function currentResetBalance() {
        const data = usageData;
        const resets = data?.resets;
        if (data?.profile_id !== activeProfileID || data?.state !== 'connected' || data.available === false || data.error || data.snapshot?.stale) return null;
        return Number.isSafeInteger(resets?.available_count) && resets.available_count >= 0 ? resets : null;
      }
      function currentResetTarget() {
        const resets = currentResetBalance(), next = resets?.next;
        const profile = selectedProfile, connection = usageData?.connection_id;
        const pendingAttempt = next?.pending_attempt_id;
        if (!usageVisible() || connectionBusy || connectionRefresh || deviceLogin || profile?.id !== activeProfileID || !connection ||
            !resets?.available_count || resets.details_complete !== true || resets.history_unavailable || typeof next?.credit_id !== 'string' || !next.credit_id ||
            (pendingAttempt !== undefined && (typeof pendingAttempt !== 'string' || !/^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/.test(pendingAttempt) || pendingAttempt === '00000000-0000-0000-0000-000000000000')) ||
            (next.expires_at !== null && (!settingsEasternTime(next.expires_at) || next.expires_at * 1000 <= Date.now()))) return null;
        return {profile:profile.id, connection, credit:next.credit_id, expiration:next.expires_at, count:resets.available_count, pendingAttempt,
          account:profile.email || usageData.identity?.email || profile.label || 'ChatGPT account'};
      }
      function sameResetTarget(a, b) {
        return a && b && a.profile === b.profile && a.connection === b.connection && a.credit === b.credit &&
          a.expiration === b.expiration && a.count === b.count && a.account === b.account && a.pendingAttempt === b.pendingAttempt;
      }
      function resetFeedback(message) {
        const error = resetEl('reset-error');
        error.hidden = !message;
        error.textContent = message;
      }
      function closeResetConfirmation(restoreFocus = true) {
        resetTarget = null;
        if (resetDialog.open) resetDialog.close();
        resetEl('reset-warning').replaceChildren();
        if (restoreFocus) (resetLauncher.disabled ? resetEl('resets') : resetLauncher).focus();
      }
      function renderResets() {
        const balance = currentResetBalance(), count = balance?.available_count;
        const countNode = resetEl('reset-count'), countLabel = resetEl('reset-count-label');
        const countText = count === undefined ? '' : String(count);
        const label = count === undefined ? 'Reset balance unavailable' : count === 1 ? 'reset available' : 'resets available';
        countNode.hidden = count === undefined;
        if (countNode.textContent !== countText) countNode.textContent = countText;
        if (countLabel.textContent !== label) countLabel.textContent = label;
        const expiryRows = resetEl('reset-expirations');
        const expirations = count > 0 && Array.isArray(balance.expirations) ? balance.expirations : [];
        expiryRows.replaceChildren();
        for (const item of expirations.slice().sort((a,b) => (a?.expires_at ?? Infinity) - (b?.expires_at ?? Infinity))) {
          if (!Number.isSafeInteger(item?.count) || item.count <= 0) continue;
          if (item.expires_at !== null && (!settingsEasternTime(item.expires_at) || item.expires_at * 1000 <= Date.now())) continue;
          const row = document.createElement('li'), title = document.createElement('span');
          title.textContent = item.count + (item.count === 1 ? ' reset' : ' resets');
          if (item.expires_at !== null) title.textContent += item.count === 1 ? ' expires' : ' expire';
          const when = item.expires_at === null ? document.createElement('span') : resetTime(item.expires_at);
          if (item.expires_at === null) when.textContent = 'Expiration unavailable';
          row.append(title, when);
          expiryRows.append(row);
        }
        expiryRows.hidden = !expiryRows.childElementCount;
        const note = resetEl('reset-details-note');
        note.textContent = !(count > 0) ? '' : balance.history_unavailable ? 'Resets can’t be used while reset history is unavailable.' :
          balance.details_complete !== true ? 'Some reset details are unavailable. Refresh allowance to check again.' : '';
        note.hidden = !note.textContent;

        const evidence = usageData?.profile_id === activeProfileID ? usageData?.resets : null;
        const events = Array.isArray(evidence?.history) ? evidence.history.filter(event => ['used','expired'].includes(event?.kind) && settingsEasternTime(event.at)) : [];
        const eventList = resetEl('reset-events');
        eventList.replaceChildren();
        for (const event of events.sort((a,b) => b.at - a.at)) {
          const row = document.createElement('li'), details = document.createElement('div');
          const title = document.createElement('strong'), tag = document.createElement('span');
          title.textContent = '1 reset ' + event.kind;
          tag.className = 'reset-event-tag ' + event.kind;
          tag.textContent = event.kind === 'used' ? 'Used' : 'Expired';
          tag.setAttribute('aria-hidden','true');
          details.append(title, resetTime(event.at)); row.append(details,tag); eventList.append(row);
        }
        resetEl('reset-history-note').textContent = !Array.isArray(evidence?.history) || evidence.history_unavailable ? 'Agent-recorded reset history is unavailable.' :
          events.length ? 'Agent-recorded reset events' : 'No reset events recorded by Agent yet.';

        const current = currentResetTarget();
        resetLauncher.disabled = usageBusy || Boolean(resetOperation) || !current;
        resetEl('confirm-reset').disabled = resetLauncher.disabled;
        resetEl('cancel-reset').disabled = Boolean(resetOperation);
        resetEl('reset-progress').hidden = !resetOperation;
        if (resetTarget && !resetOperation && !sameResetTarget(resetTarget,current)) {
          closeResetConfirmation();
          resetFeedback('The confirmed reset is no longer current. Review the reset balance before trying again.');
        }
      }
      resetLauncher.addEventListener('click', () => {
        const target = currentResetTarget();
        if (!target || usageBusy || resetOperation || document.querySelector('dialog[open]')) { renderResets(); return; }
        resetFeedback('');
        resetTarget = target;
        const warning = resetEl('reset-warning'), account = document.createElement('strong');
        account.textContent = target.account;
        if (target.expiration === null) warning.replaceChildren('This will use 1 reset for ', account, '. Its expiration is unavailable.');
        else {
          const expiration = document.createElement('strong');
          expiration.append(resetTime(target.expiration));
          warning.replaceChildren('This will use the reset that expires ', expiration, ' for ', account, '.');
        }
        const remaining = target.count - 1;
        warning.append(' You’ll have ' + remaining + (remaining === 1 ? ' reset' : ' resets') + ' left. This can’t be undone.');
        if (target.pendingAttempt) warning.append(' Agent couldn’t confirm the previous attempt. Confirm to retry that same attempt.');
        resetDialog.showModal();
        resetEl('cancel-reset').focus();
      });
      resetEl('cancel-reset').addEventListener('click', () => { if (!resetOperation) closeResetConfirmation(); });
      resetDialog.addEventListener('cancel', event => {
        event.preventDefault();
        if (!resetOperation) closeResetConfirmation();
      });
      resetEl('confirm-reset').addEventListener('click', async () => {
        const target = resetTarget;
        if (!resetDialog.open || resetOperation || usageBusy) return;
        if (!sameResetTarget(target,currentResetTarget())) { renderResets(); return; }
        // Only a fresh server read can identify the durable pending reservation.
        let attempt;
        try { attempt = target.pendingAttempt ?? crypto.randomUUID(); }
        catch (_) { closeResetConfirmation(); resetFeedback('Using a reset requires a secure connection to Agent.'); return; }
        const epoch = usageEpoch;
        resetOperation = true;
        renderUsage();
        resetEl('reset-progress').focus();
        const controller = new AbortController();
        const timeout = setTimeout(() => controller.abort(), 25000);
        let status, message = '';
        try {
          const response = await fetch('/api/usage/resets/consume', {method:'POST', redirect:'error', headers:{'Content-Type':'application/json'},
            body:JSON.stringify({profile_id:target.profile,connection_id:target.connection,credit_id:target.credit,attempt_id:attempt,
              confirmed_count:target.count,confirmed_expires_at:target.expiration}), signal:controller.signal});
          const result = await response.json();
          if (!response.ok) {
            throw new Error(typeof result.error === 'string' ? result.error : 'Agent couldn’t confirm the reset.');
          }
          if (!['reset','alreadyRedeemed','nothingToReset','noCredit'].includes(result.outcome) ||
              result.status?.profile_id !== target.profile || result.status?.connection_id !== target.connection) throw new Error('Agent couldn’t verify the reset result.');
          status = result.status;
          if (result.outcome === 'nothingToReset') message = 'ChatGPT reported there was no allowance to reset.';
          if (result.outcome === 'noCredit') message = 'ChatGPT reported that this reset is no longer available.';
        } catch (error) {
          message = error.name === 'AbortError' || error instanceof TypeError || error instanceof SyntaxError ?
            'Agent couldn’t confirm the reset. Check the refreshed balance before trying again.' : error.message;
        } finally {
          clearTimeout(timeout);
          resetOperation = null;
          const current = epoch === usageEpoch && usageVisible() && usageProfile === target.profile && activeProfileID === target.profile && usageData?.connection_id === target.connection;
          if (current) {
            // Keep the last allowance display while withholding the reset balance until readback.
            usageData = status || {...usageData, resets:undefined};
            resetTarget = null;
            renderUsage();
            closeResetConfirmation();
            resetFeedback(message);
            if (status) usagePoll();
            else void usageRequest('status',undefined,true);
          } else {
            closeResetConfirmation(false);
            if (usageVisible() && usageProfile === activeProfileID) void usageRequest('status',undefined,true);
          }
        }
      });
      // Device login targets its own pending profile, which may not yet be active.
      function stopDeviceLogin() {
        ++deviceEpoch; clearTimeout(deviceTimer); deviceTimer = null;
        deviceController?.abort(); deviceController = null;
        deviceLogin = null; deviceBusy = false;
        usageElement('device').hidden = true; usageElement('code').textContent = '';
        usageElement('verification').hidden = true; usageElement('verification').removeAttribute('href');
        document.getElementById('device-feedback').textContent = '';
        updateConnectionControls();
      }
      function renderDeviceLogin() {
        const login = deviceLogin;
        usageElement('device').hidden = !login;
        usageElement('code').textContent = login?.user_code || '';
        usageElement('expiry').textContent = usageDate(login?.expires_at) ? 'Code expires ' + usageDate(login.expires_at) + ' · local time' : 'Code expiry unavailable.';
        const link = usageElement('verification'); link.hidden = true; link.removeAttribute('href');
        try {
          const url = new URL(login?.verification_url);
          if (url.protocol === 'https:' && url.hostname === 'auth.openai.com' && !url.port && !url.username && !url.password && url.pathname === '/codex/device' && !url.search && !url.hash) { link.href = url.href; link.hidden = false; }
        } catch (_) {}
        usageElement('cancel').disabled = deviceBusy;
      }
      function beginDeviceLogin(login) {
        if (!login || typeof login.profile_id !== 'string' || !login.profile_id || typeof login.login_id !== 'string' || !login.login_id || typeof login.user_code !== 'string' || !login.user_code) throw new Error('Codex did not return a valid device code. Please try again.');
        stopDeviceLogin(); deviceLogin = Object.freeze({...login});
        renderDeviceLogin(); updateConnectionControls();
        connectionFeedback('Waiting for OpenAI approval…');
        deviceTimer = setTimeout(() => { void deviceRequest('status'); }, 2000);
      }
      async function deviceRequest(action) {
        if (!deviceLogin || deviceBusy || chatApp.hidden || document.hidden || settingsPanel.hidden) return;
        const login = deviceLogin, epoch = deviceEpoch;
        clearTimeout(deviceTimer); deviceBusy = true;
        const controller = new AbortController(); deviceController = controller;
        const timeout = setTimeout(() => controller.abort(), 12000);
        renderDeviceLogin();
        try {
          const response = await fetch('/api/usage/' + action + (action === 'status' ? '?profile_id=' + encodeURIComponent(login.profile_id) + '&connection_id=' + encodeURIComponent(login.connection_id || '') : ''), action === 'status' ? {cache:'no-store',signal:controller.signal} : {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({profile_id:login.profile_id,connection_id:login.connection_id || '',login_id:login.login_id}),signal:controller.signal});
          const result = await response.json();
          if (epoch !== deviceEpoch || deviceLogin !== login || chatApp.hidden) return;
          if (!response.ok) {
            if ([401,403,404,409,410].includes(response.status)) {
              stopDeviceLogin();
              await refreshConnectionState();
              connectionFeedback(result.error || 'The ChatGPT connection changed. Review Settings before starting sign-in again.', true);
              if (!settingsPanel.hidden) (connectButton.hidden ? checkConnectionButton : connectButton).focus();
              return;
            }
            throw new Error(result.error || 'Codex connection check failed. Please try again.');
          }
          if (result.profile_id !== login.profile_id) throw new Error('ChatGPT account changed. Cancel and retry sign-in.');
          if (action !== 'cancel' && result.login && result.login.login_id !== login.login_id) throw new Error('This device code was replaced. Cancel and retry sign-in.');
          if (action === 'cancel' || !['pending','checking'].includes(result.state)) {
            stopDeviceLogin();
            await refreshConnectionState();
            connectionFeedback(action === 'cancel' ? 'Sign-in canceled.' : result.state === 'connected' ? 'Connected to ChatGPT with Codex.' : result.error || 'Sign-in expired or ended. Please try again.', result.state !== 'connected' && action !== 'cancel');
            if (!settingsPanel.hidden) (connectButton.hidden ? checkConnectionButton : connectButton).focus();
          } else {
            document.getElementById('device-feedback').textContent = result.state === 'checking' ? 'Checking your ChatGPT account…' : 'Waiting for OpenAI approval…';
          }
        } catch (error) {
          if (epoch === deviceEpoch && deviceLogin === login) document.getElementById('device-feedback').textContent = error.name === 'AbortError' ? 'Connection check timed out. Retrying; you can cancel sign-in.' : error.message;
        } finally {
          clearTimeout(timeout);
          if (epoch === deviceEpoch && deviceLogin === login) {
            deviceBusy = false; deviceController = null; renderDeviceLogin();
            if (!chatApp.hidden && !document.hidden && !settingsPanel.hidden) deviceTimer = setTimeout(() => { void deviceRequest('status'); }, 2000);
          }
        }
      }
      usageElement('cancel').addEventListener('click', () => { void deviceRequest('cancel'); });
      usageElement('copy').addEventListener('click', async () => {
        const code = usageElement('code').textContent;
        try { await navigator.clipboard.writeText(code); document.getElementById('device-feedback').textContent = 'Code copied.'; }
        catch (_) { document.getElementById('device-feedback').textContent = 'Copy unavailable. Select and copy the code manually.'; }
      });
      document.addEventListener('visibilitychange', () => { if (document.hidden) stopUsage(true); else syncUsage(); });

      // Search credentials never leave this input except in the explicit verify POST.
      const searchEl = id => document.getElementById(id);
      const searchKey = searchEl('research-api-key'), searchDialog = searchEl('research-key-remove-dialog');
      let searchData = null, searchBusy = false, searchEpoch = 0, searchEditing = false;
      let searchExpectedRevision = '', searchRemoveRevision = '', searchUnknown = false;
      let searchBudgetDraft = null, searchBudgetBase = null, searchBudgetMessage = '', searchBudgetRevision = '';
      const searchBudgetFields = ['enabled', 'maximum', 'period', 'timezone'];
      function searchBudgetValues(budget) {
        return {enabled:budget.enabled,maximum:String(budget.maximum),period:budget.period,timezone:budget.timezone};
      }
      function searchBudgetDirty() {
        return Boolean(searchBudgetDraft && searchBudgetBase && searchBudgetFields.some(key => searchBudgetDraft[key] !== searchBudgetBase[key]));
      }
      function searchBudgetTime(value, timezone) {
        if (!Number.isFinite(Date.parse(value))) return 'unavailable';
        try { return new Date(value).toLocaleString(undefined, {timeZone:timezone,year:'numeric',month:'short',day:'numeric',hour:'numeric',minute:'2-digit',timeZoneName:'short'}); }
        catch (_) { return 'unavailable'; }
      }
      function renderSearchBudget(known) {
        const budget = known && searchData.budget;
        searchEl('research-usage-panel').hidden = !known;
        if (!budget) return;
        const dirty = searchBudgetDirty();
        if (!dirty) { searchBudgetBase = searchBudgetValues(budget); searchBudgetDraft = {...searchBudgetBase}; searchBudgetRevision = budget.revision; }
        for (const key of searchBudgetFields) {
          const field = searchEl('research-budget-' + key);
          if (!dirty) {
            if (key === 'enabled') field.checked = searchBudgetDraft.enabled;
            else field.value = searchBudgetDraft[key];
          }
          field.disabled = searchBusy;
        }
        searchEl('research-budget-save').disabled = searchBusy || !searchBudgetDirty();
        searchEl('research-budget-feedback').textContent = searchBusy ? 'Saving / refreshing…' : searchBudgetMessage || (searchBudgetDirty() ? 'Unsaved changes' : budget.enabled ? 'Cap enabled' : 'No Agent cap');
        searchEl('research-budget-used').textContent = budget.used.toLocaleString();
        searchEl('research-budget-denominator').textContent = budget.enabled ? 'of ' + budget.maximum.toLocaleString() + ' successful requests used' : 'successful requests used · No Agent cap';
        const ratio = budget.used / budget.maximum, capacity = budget.used + budget.reserved;
        const progress = searchEl('research-budget-progress');
        progress.hidden = !budget.enabled;
        progress.setAttribute('aria-valuemax', String(budget.maximum));
        progress.setAttribute('aria-valuenow', String(Math.min(budget.used, budget.maximum)));
        progress.setAttribute('aria-valuetext', budget.used.toLocaleString() + ' successful requests used of ' + budget.maximum.toLocaleString() + ', plus ' + budget.reserved.toLocaleString() + ' reserved');
        progress.firstElementChild.style.width = Math.min(100, ratio * 100) + '%';
        progress.firstElementChild.style.background = capacity >= budget.maximum * 0.9 ? '#dfc38e' : '';
        searchEl('research-budget-remaining').textContent = budget.enabled ? Math.max(0, budget.maximum - capacity).toLocaleString() + ' requests available after reservations' : 'Tracking stays on when the cap is off';
        searchEl('research-budget-percent').textContent = budget.enabled ? (ratio * 100).toLocaleString(undefined, {maximumFractionDigits:1}) + '% used' : '';
        searchEl('research-budget-reserved').hidden = budget.reserved === 0;
        searchEl('research-budget-reserved').textContent = budget.reserved.toLocaleString() + ' reserved · In-flight or uncertain outcomes count against the cap, not successful usage.';
        const notice = searchEl('research-budget-notice');
        notice.hidden = !budget.enabled || capacity < budget.maximum * 0.9;
        notice.textContent = notice.hidden ? '' : capacity >= budget.maximum ? 'Limit reached. New Brave searches are paused. Wait for reset, raise the cap, or turn it off and save. Public-page retrieval is unaffected.' : 'You’re close to your cap. New Brave searches stop when it is reached.';
        searchEl('research-budget-interval').textContent = (budget.period === 'day' ? 'Calendar day' : 'Calendar month') + ' · ' + searchBudgetTime(budget.start_at, budget.timezone) + ' – ' + searchBudgetTime(budget.reset_at, budget.timezone) + ' (exclusive) · ' + budget.timezone;
        searchEl('research-budget-reset').textContent = 'Next calendar reset: ' + searchBudgetTime(budget.reset_at, budget.timezone) + ' · ' + budget.timezone;
        searchEl('research-budget-tracking').textContent = 'Tracking started ' + searchBudgetTime(budget.tracking_started_at, budget.timezone) + '. Earlier usage and other apps are not included.';
      }
      function clearSearchDraft() {
        searchKey.value = ''; searchKey.type = 'password';
        searchEl('research-key-show').textContent = 'Show';
        searchEl('research-key-show').setAttribute('aria-pressed', 'false');
        searchEditing = false;
      }
      function searchUsageNode(tag, text, className) {
        const node = document.createElement(tag);
        if (text !== undefined) node.textContent = text;
        if (className) node.className = className;
        return node;
      }
      function searchUsageWindowLabel(seconds) {
        if (seconds % 86400 === 0) return (seconds / 86400).toLocaleString() + '-day quota';
        if (seconds % 3600 === 0) return (seconds / 3600).toLocaleString() + '-hour quota';
        if (seconds % 60 === 0) return (seconds / 60).toLocaleString() + '-minute quota';
        return seconds.toLocaleString() + '-second rate limit';
      }
      function searchUsageTime(value) {
        return new Date(value).toLocaleString(undefined, {year:'numeric',month:'short',day:'numeric',hour:'numeric',minute:'2-digit',second:'2-digit',timeZoneName:'short'});
      }
      function renderSearchUsage(known) {
        const container = searchEl('research-usage-windows');
        const observed = searchEl('research-usage-observed');
        renderSearchBudget(known);
        const provider = searchEl('research-budget-provider');
        provider.hidden = !known || !searchData.configured;
        container.replaceChildren(); observed.textContent = '';
        if (provider.hidden) { provider.open = false; return; }
        const usage = searchData.usage;
        const valid = usage && typeof usage.observed_at === 'string' && Number.isFinite(Date.parse(usage.observed_at)) && Array.isArray(usage.windows) && usage.windows.length > 0 && usage.windows.length <= 16 && usage.windows.every(w => w && Number.isSafeInteger(w.limit) && w.limit >= 0 && Number.isSafeInteger(w.remaining) && w.remaining >= 0 && (w.limit === 0 || w.remaining <= w.limit) && Number.isSafeInteger(w.window_seconds) && w.window_seconds > 0 && typeof w.reset_at === 'string' && Number.isFinite(Date.parse(w.reset_at)));
        if (!valid) {
          container.append(searchUsageNode('p', 'No usage snapshot yet'));
          container.append(searchUsageNode('p', 'Usage will appear after a search returns quota information. Missing data does not mean you have no requests left.'));
          return;
        }
        const windows = [...usage.windows].sort((a, b) => b.window_seconds - a.window_seconds);
        const primary = windows.find(w => w.window_seconds > 1);
        if (primary) {
          const block = searchUsageNode('div', undefined, 'research-usage-window');
          block.append(searchUsageNode('h4', searchUsageWindowLabel(primary.window_seconds)));
          const number = searchUsageNode('div', undefined, 'research-usage-number');
          number.append(searchUsageNode('strong', primary.limit === 0 ? 'No request-count cap' : primary.remaining.toLocaleString()));
          if (primary.limit !== 0) number.append(searchUsageNode('span', 'requests remaining'));
          block.append(number);
          if (primary.limit === 0) block.append(searchUsageNode('p', 'Brave reports no request cap for this window. Other rate limits may still apply.'));
          else {
            const percentage = primary.remaining / primary.limit * 100;
            const track = searchUsageNode('div', undefined, 'research-usage-track');
            track.setAttribute('role', 'progressbar'); track.setAttribute('aria-label', 'Requests remaining in ' + searchUsageWindowLabel(primary.window_seconds));
            track.setAttribute('aria-valuemin', '0'); track.setAttribute('aria-valuemax', String(primary.limit)); track.setAttribute('aria-valuenow', String(primary.remaining));
            track.setAttribute('aria-valuetext', primary.remaining.toLocaleString() + ' of ' + primary.limit.toLocaleString() + ' requests remaining in this snapshot');
            const fill = searchUsageNode('div', undefined, 'research-usage-fill'); fill.style.width = percentage + '%'; track.append(fill); block.append(track);
            const stats = searchUsageNode('div', undefined, 'research-usage-stats');
            stats.append(searchUsageNode('span', (primary.limit - primary.remaining).toLocaleString() + ' of ' + primary.limit.toLocaleString() + ' used'), searchUsageNode('span', percentage.toLocaleString(undefined, {maximumFractionDigits:1}) + '% left'));
            block.append(stats);
          }
          block.append(searchUsageNode('p', 'Quota resets ' + searchUsageTime(primary.reset_at)));
          const expired = Date.parse(primary.reset_at) <= Date.now();
          if (expired) block.append(searchUsageNode('p', 'Reset time has passed. Search again to get a new snapshot; remaining requests have not been estimated.'));
          else if (primary.limit > 0 && primary.remaining / primary.limit <= 0.1) {
            block.classList.add('warning');
            block.append(searchUsageNode('p', primary.remaining === 0 ? 'No requests remaining in this quota snapshot. Check Brave for current availability.' : 'Your search quota is running low in this snapshot. Check your plan in Brave before starting a large research task.', 'research-usage-notice'));
          }
          container.append(block);
        } else container.append(searchUsageNode('p', 'No quota snapshot yet. Brave has reported only a short-term rate limit.'));
        const others = windows.filter(w => w !== primary);
        if (others.length) {
          const details = searchUsageNode('details', undefined, 'connection-help');
          details.append(searchUsageNode('summary', 'Other rate limits (' + others.length + ')'));
          for (const window of others) details.append(searchUsageNode('p', searchUsageWindowLabel(window.window_seconds) + ' · ' + (window.limit === 0 ? 'No request-count cap' : window.remaining.toLocaleString() + ' of ' + window.limit.toLocaleString() + ' remaining') + ' in snapshot · Reset ' + searchUsageTime(window.reset_at)));
          container.append(details);
        }
        observed.textContent = 'Snapshot from last response · ' + searchUsageTime(usage.observed_at);
      }
      function renderSearchSettings() {
        const known = Boolean(searchData) && !searchUnknown;
        const badge = searchEl('research-settings-badge');
        badge.textContent = searchBusy ? 'Checking…' : !known ? 'Status unknown' : !searchData.configured ? 'Not configured' : ({connected:'Last test passed',invalid:'Last test: invalid key',unavailable:'Last test unavailable'}[searchData.status] || 'Not verified');
        badge.className = 'connection-badge ' + (known && searchData.status === 'connected' ? '' : 'off');
        searchEl('research-key-saved').hidden = !known || !searchData.configured;
        searchEl('research-key-form').hidden = !known || (searchData.configured && !searchEditing);
        searchEl('research-key-suffix').textContent = known && searchData.configured ? '•••• ' + searchData.key_suffix : '';
        searchEl('research-key-checked').textContent = known && searchData.configured ? 'Last verification: ' + (searchData.last_checked_at || searchData.verified_at || 'not recorded') + '. This is not a live availability guarantee.' : '';
        searchEl('research-settings-retry').hidden = known || searchBusy;
        searchEl('research-settings-card').setAttribute('aria-busy', String(searchBusy));
        for (const node of searchEl('research-settings-card').querySelectorAll('button, input, select')) node.disabled = searchBusy || (!known && node.id !== 'research-settings-retry');
        searchEl('research-key-remove-confirm').disabled = searchBusy;
        searchEl('research-key-keep').disabled = searchBusy;
        renderSearchUsage(known);
      }
      async function searchFetch(action, expectedRevision, budgetPayload) {
        const controller = new AbortController();
        const timeout = setTimeout(() => controller.abort(), 12000);
        try {
          const response = await fetch('/api/research/settings' + (action ? '/' + action : ''), {
            method: action ? 'POST' : 'GET', cache:'no-store', signal:controller.signal,
            ...(action ? {headers:{'Content-Type':'application/json'}, body:JSON.stringify(action === 'budget' ? budgetPayload : action === 'verify' ? {api_key:searchKey.value,expected_revision:expectedRevision} : {expected_revision:expectedRevision})} : {})
          });
          const result = await response.json();
          return {response,result};
        } finally { clearTimeout(timeout); }
      }
      function acceptSearchSettings(data) {
        if (!data || typeof data.configured !== 'boolean' || typeof data.revision !== 'string' || typeof data.key_suffix !== 'string') throw new Error('Invalid metadata');
        const budget = data.budget;
        if (!budget || typeof budget.enabled !== 'boolean' || typeof budget.revision !== 'string' || !Number.isSafeInteger(budget.maximum) || budget.maximum < 1 || budget.maximum > 10000000 || !['day','month'].includes(budget.period) || typeof budget.timezone !== 'string' || !Number.isSafeInteger(budget.used) || budget.used < 0 || !Number.isSafeInteger(budget.reserved) || budget.reserved < 0 || !['tracking_started_at','start_at','reset_at'].every(key => typeof budget[key] === 'string' && Number.isFinite(Date.parse(budget[key])))) throw new Error('Invalid budget metadata');
        new Intl.DateTimeFormat(undefined, {timeZone:budget.timezone});
        const keepDraft = searchBudgetDirty();
        searchBudgetBase = searchBudgetValues(budget);
        if (!keepDraft) { searchBudgetDraft = {...searchBudgetBase}; searchBudgetRevision = budget.revision; }
        searchData = data; searchUnknown = false;
      }
      async function readSearchSettings() {
        if (searchBusy || settingsPanel.hidden) return;
        const epoch = ++searchEpoch;
        searchBusy = true; searchUnknown = true; searchEl('research-key-error').textContent = ''; renderSearchSettings();
        try {
          const {response,result} = await searchFetch('');
          if (epoch !== searchEpoch) return;
          if (!response.ok) throw new Error('Read failed');
          acceptSearchSettings(result.settings);
          if (searchBudgetMessage.startsWith('Outcome unknown:')) searchBudgetMessage = 'Saved cap settings refreshed. Review them before making another change.';
          if (!searchEditing) searchExpectedRevision = searchData.revision;
        } catch (_) {
          if (epoch === searchEpoch) { searchUnknown = true; searchEl('research-key-error').textContent = 'Could not load your search settings. Retry to review the current saved key.'; }
        } finally {
          searchBusy = false;
          if (epoch === searchEpoch) renderSearchSettings();
          else if (!settingsPanel.hidden) void readSearchSettings();
        }
      }
      async function mutateSearchSettings(action, expectedRevision) {
        if (searchBusy || searchUnknown || !searchData) return;
        if (action === 'verify' && !searchKey.value.trim()) { searchEl('research-key-error').textContent = 'Enter a Brave Search API key.'; searchKey.focus(); return; }
        const epoch = searchEpoch;
        const changesKey = action === 'verify' || action === 'remove';
        if (changesKey) {
          permissionKeyChanging = true;
          clearPermissions();
          permissionEl('status').textContent = 'Updating search permissions…';
        }
        searchBusy = true; searchEl('research-key-error').textContent = ''; searchEl('research-key-feedback').textContent = ''; renderSearchSettings();
        let message = '', success = false;
        try {
          const {response,result} = await searchFetch(action, expectedRevision);
          if (response.ok) {
            acceptSearchSettings(result.settings); success = true;
            if (action !== 'check') clearSearchDraft();
          } else if (response.status === 409) {
            clearSearchDraft();
            const current = await searchFetch('');
            if (!current.response.ok) throw new Error('Reconcile failed');
            acceptSearchSettings(current.result.settings);
            message = 'Your saved key changed elsewhere. Review the current key, then choose your action again.';
          } else if (response.status === 422 || result.code === 'invalid_key' || response.status === 429 || response.status === 503) {
            if (!result.settings) throw new Error('Mutation outcome was not acknowledged');
            acceptSearchSettings(result.settings);
            message = result.code === 'budget_exhausted' ? 'Your Agent search cap is reached, including reserved requests. Wait for reset, raise the cap, or turn it off and save below. Your key is unchanged; public-page retrieval is unaffected.' : result.code === 'invalid_key' || response.status === 422 ? 'Brave rejected this key. Check it and try again. Your previously saved key has not been replaced.' : response.status === 429 ? 'Brave rate limit reached. Wait before trying again. Your saved key has not been replaced.' : 'Brave is unavailable. Try again later. Your saved key has not been replaced.';
          } else throw new Error('Ambiguous mutation');
        } catch (_) {
          // Aborting a fetch does not roll back a committed server mutation. Never replay it.
          clearSearchDraft(); searchUnknown = true;
          try {
            const current = await searchFetch('');
            if (!current.response.ok) throw new Error('Reconcile failed');
            acceptSearchSettings(current.result.settings);
            message = 'The operation was not acknowledged. Current saved settings have been refreshed; review them before trying again.';
          } catch (_) { message = 'Outcome unknown: the server may have saved this change. Retry settings to review it before making another change.'; }
        } finally {
          searchBusy = false;
          if (changesKey) {
            permissionKeyChanging = false;
            if (!settingsPanel.hidden) void readSearchPermissions();
          }
          if (searchDialog.open) searchDialog.close();
          if (epoch === searchEpoch && !settingsPanel.hidden) {
            if (!searchEditing && searchData) searchExpectedRevision = searchData.revision;
            searchEl('research-key-error').textContent = message;
            searchEl('research-key-feedback').textContent = success ? (action === 'verify' ? 'Brave key verified and saved. Saving the key does not grant search permission.' : action === 'remove' ? 'Brave key removed here, not revoked at Brave.' : 'One connection test completed. See the last verification status above.') : '';
            renderSearchSettings();
            if (success && action === 'verify') searchEl('research-key-replace').focus();
            if (success && action === 'remove') searchKey.focus();
          } else if (!settingsPanel.hidden) void readSearchSettings();
        }
      }
      for (const key of searchBudgetFields) searchEl('research-budget-' + key).addEventListener('input', () => {
        if (searchBusy || searchUnknown || !searchBudgetDraft) return;
        const field = searchEl('research-budget-' + key);
        searchBudgetDraft[key] = key === 'enabled' ? field.checked : field.value;
        searchBudgetMessage = '';
        // Only update save feedback while typing; do not overwrite focused form controls.
        searchEl('research-budget-save').disabled = !searchBudgetDirty();
        searchEl('research-budget-feedback').textContent = searchBudgetDirty() ? 'Unsaved changes' : searchData.budget.enabled ? 'Cap enabled' : 'No Agent cap';
      });
      try {
        const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
        if (timezone && timezone !== 'UTC') { const option = document.createElement('option'); option.value = timezone; searchEl('research-budget-timezones').append(option); }
      } catch (_) {}
      searchEl('research-budget-form').addEventListener('submit', async event => {
        event.preventDefault();
        if (searchBusy || searchUnknown || !searchBudgetDirty()) return;
        const maximum = Number(searchBudgetDraft.maximum), timezone = searchBudgetDraft.timezone;
        try {
          if (!Number.isSafeInteger(maximum) || maximum < 1 || maximum > 10000000 || !timezone) throw new Error('Invalid cap');
          new Intl.DateTimeFormat(undefined, {timeZone:timezone});
        } catch (_) { searchBudgetMessage = 'Enter a whole-number maximum from 1 to 10,000,000 and a valid IANA timezone (for example UTC).'; renderSearchSettings(); return; }
        const payload = {expected_revision:searchData.revision,expected_budget_revision:searchBudgetRevision,enabled:searchBudgetDraft.enabled,maximum,period:searchBudgetDraft.period,timezone};
        const epoch = searchEpoch;
        searchBusy = true; searchBudgetMessage = ''; renderSearchSettings();
        try {
          const {response,result} = await searchFetch('budget', payload.expected_revision, payload);
          if (response.ok) {
            acceptSearchSettings(result.settings);
            searchBudgetDraft = null; searchBudgetBase = null; searchBudgetMessage = 'Cap saved. Research still needs task permission.';
          } else if (response.status === 409) {
            const current = await searchFetch('');
            if (!current.response.ok) throw new Error('Reconcile failed');
            acceptSearchSettings(current.result.settings); searchBudgetRevision = searchData.budget.revision;
            searchBudgetMessage = 'Saved settings changed elsewhere. Your edits are kept; review the current usage and cap before choosing Save again.';
          } else if (result.settings) {
            acceptSearchSettings(result.settings);
            searchBudgetMessage = 'Could not save the cap. Check the maximum and timezone, then try again. Your edits are kept.';
          } else throw new Error('Unacknowledged');
        } catch (_) {
          searchUnknown = true;
          try {
            const current = await searchFetch('');
            if (!current.response.ok) throw new Error('Reconcile failed');
            acceptSearchSettings(current.result.settings);
            const saved = searchBudgetValues(searchData.budget);
            if (searchBudgetFields.every(key => saved[key] === searchBudgetDraft[key])) { searchBudgetDraft = null; searchBudgetBase = null; }
            searchBudgetRevision = searchData.budget.revision;
            searchBudgetMessage = 'The save was not acknowledged. Saved settings have been refreshed; review them before trying again. Your request was not replayed.';
          } catch (_) {
            searchBudgetMessage = 'Outcome unknown: the server may have saved this cap. Retry settings before making another change. Your edits are kept.';
            searchEl('research-key-error').textContent = searchBudgetMessage;
          }
        } finally {
          searchBusy = false;
          if (epoch === searchEpoch && !settingsPanel.hidden) renderSearchSettings();
          else if (!settingsPanel.hidden) void readSearchSettings();
        }
      });
      searchEl('research-key-form').addEventListener('submit', event => { event.preventDefault(); void mutateSearchSettings('verify', searchExpectedRevision); });
      searchEl('research-key-show').addEventListener('click', () => {
        const show = searchKey.type === 'password'; searchKey.type = show ? 'text' : 'password';
        searchEl('research-key-show').textContent = show ? 'Hide' : 'Show';
        searchEl('research-key-show').setAttribute('aria-pressed', String(show));
      });
      searchEl('research-key-replace').addEventListener('click', () => {
        if (searchBusy || searchUnknown) return;
        clearSearchDraft(); searchEditing = true; searchExpectedRevision = searchData.revision;
        searchEl('research-key-error').textContent = ''; searchEl('research-key-feedback').textContent = '';
        renderSearchSettings(); searchKey.focus();
      });
      searchEl('research-key-cancel').addEventListener('click', () => {
        if (searchBusy) return;
        clearSearchDraft(); searchEl('research-key-error').textContent = ''; renderSearchSettings();
        if (searchData?.configured) searchEl('research-key-replace').focus(); else searchKey.focus();
      });
      searchEl('research-key-check').addEventListener('click', () => { void mutateSearchSettings('check', searchData?.revision); });
      searchEl('research-settings-retry').addEventListener('click', () => { void readSearchSettings(); });
      searchEl('research-key-remove').addEventListener('click', () => {
        if (searchBusy || searchUnknown) return;
        searchRemoveRevision = searchData.revision; searchDialog.showModal(); searchEl('research-key-keep').focus();
      });
      searchEl('research-key-keep').addEventListener('click', () => { if (!searchBusy) searchDialog.close(); });
      searchDialog.addEventListener('cancel', event => { if (searchBusy) event.preventDefault(); });
      searchDialog.addEventListener('close', () => { if (!settingsPanel.hidden) searchEl('research-key-remove').focus(); });
      searchEl('research-key-remove-confirm').addEventListener('click', () => { void mutateSearchSettings('remove', searchRemoveRevision); });
      function leaveSearchSettings() {
        ++searchEpoch; clearSearchDraft(); searchUnknown = true;
        if (searchDialog.open) searchDialog.close();
        searchEl('research-key-feedback').textContent = ''; renderSearchSettings();
      }
      window.addEventListener('pagehide', clearSearchDraft);

      // Account-scoped, explicit memory actions only. Never persist drafts in browser storage.
      const suggestionEl = id => document.getElementById('memory-suggestion-' + id);
      let memorySuggestionState = null, memorySuggestionBusy = false, memorySuggestionEpoch = 0;
      // An interrupted write still requires a fresh read after dismiss/reopen.
      let memorySuggestionNeedsRefresh = false;
      let memorySuggestionController = null, messageMenu = null, messageMenuOrigin = null, messageMenuSequence = 0;
      function closeMessageMenu(restore = false) {
        if (messageMenu) messageMenu.hidden = true;
        if (messageMenuOrigin) { messageMenuOrigin.setAttribute('aria-expanded', 'false'); if (restore && messageMenuOrigin.isConnected) messageMenuOrigin.focus(); }
        messageMenu = null; messageMenuOrigin = null;
      }
      function addMessageMenu(sender, items, beforeOpen) {
        const toggle = runNode('button', '⋯', 'message-actions-toggle'); toggle.type = 'button';
        toggle.setAttribute('aria-label', 'Message actions'); toggle.setAttribute('aria-haspopup', 'menu'); toggle.setAttribute('aria-expanded', 'false');
        const menu = runNode('div', undefined, 'message-action-menu'); menu.hidden = true; menu.setAttribute('role', 'menu');
        menu.id = 'message-actions-' + (++messageMenuSequence); toggle.setAttribute('aria-controls', menu.id);
        for (const item of items) { item.setAttribute('role', 'menuitem'); item.tabIndex = -1; }
        toggle.addEventListener('click', () => {
          if (messageMenu === menu) { closeMessageMenu(true); return; }
          closeMessageMenu(); beforeOpen?.();
          messageMenu = menu; messageMenuOrigin = toggle; menu.hidden = false;
          toggle.setAttribute('aria-expanded', 'true'); items[0].focus();
        });
        toggle.addEventListener('keydown', event => { if (event.key === 'ArrowDown') { event.preventDefault(); event.stopPropagation(); if (menu.hidden) toggle.click(); else items[0].focus(); } });
        menu.append(...items); sender.append(toggle, menu);
        return toggle;
      }
      document.addEventListener('click', event => {
        if (messageMenu && !messageMenu.contains(event.target) && event.target !== messageMenuOrigin) closeMessageMenu();
      });
      document.addEventListener('keydown', event => {
        if (!messageMenu) return;
        if (event.key === 'Escape') { event.preventDefault(); closeMessageMenu(true); }
        else if (['ArrowDown','ArrowUp','Home','End'].includes(event.key)) {
          event.preventDefault(); const items = Array.from(messageMenu.querySelectorAll('button:not(:disabled)'));
          const index = items.indexOf(document.activeElement);
          const next = event.key === 'Home' ? 0 : event.key === 'End' ? items.length - 1 : (index + (event.key === 'ArrowUp' ? -1 : 1) + items.length) % items.length;
          items[next]?.focus();
        } else if (event.key === 'Tab') closeMessageMenu(true);
      });
      function closeMemorySuggestions(restore = true) {
        const origin = memorySuggestionState?.origin;
        ++memorySuggestionEpoch; memorySuggestionController?.abort(); memorySuggestionController = null;
        memorySuggestionState = null; memorySuggestionBusy = false;
        if (suggestionEl('dialog').open) suggestionEl('dialog').close();
        suggestionEl('list').replaceChildren(); suggestionEl('custom').value = '';
        suggestionEl('error').textContent = ''; suggestionEl('status').textContent = '';
        closeMessageMenu();
        if (restore) (origin?.isConnected && origin.getClientRects().length ? origin : input).focus();
      }
      function suggestionControls() {
        const state = memorySuggestionState;
        suggestionEl('dialog').setAttribute('aria-busy', String(memorySuggestionBusy));
        suggestionEl('save').disabled = memorySuggestionBusy || !state || state.refreshRequired || !selectedMemoryEntries().some(entry => entry.content !== state.existingCustom);
        suggestionEl('retry').disabled = memorySuggestionBusy;
        if (state?.refreshRequired) { suggestionEl('retry').hidden = false; suggestionEl('retry').textContent = 'Refresh saved memory'; }
        if (state?.refreshRequired && !memorySuggestionBusy) suggestionEl('status').textContent = 'A previous save has an unknown outcome. Refresh saved memory before saving again.';
        for (const row of state?.rows || []) { row.select.disabled = memorySuggestionBusy || row.saved; row.text.disabled = memorySuggestionBusy || row.saved; }
        // The optional custom draft stays editable even during analysis and retry.
        suggestionEl('custom').disabled = Boolean(memorySuggestionBusy && state?.writing);
      }
      function renderMemorySuggestions(suggestions) {
        const state = memorySuggestionState; if (!state) return;
        state.rows = []; suggestionEl('list').replaceChildren();
        for (const [index, item] of suggestions.entries()) {
          const row = runNode('div', undefined, 'memory-suggestion-row');
          const choice = runNode('label', undefined, 'memory-suggestion-choice');
          const select = document.createElement('input'); select.type = 'checkbox'; select.className = 'memory-suggestion-select'; select.checked = false;
          select.setAttribute('aria-label', 'Save suggestion ' + (index + 1));
          const text = document.createElement('textarea'); text.className = 'memory-suggestion-text'; text.value = item.content; text.rows = 3;
          text.setAttribute('aria-label', 'Suggested memory ' + (index + 1));
          const label = runNode('small', item.already_saved ? 'Already saved' : 'Edit, then select to save');
          select.addEventListener('change', suggestionControls);
          text.addEventListener('input', suggestionControls);
          choice.append(select); row.append(choice, text, label); suggestionEl('list').append(row);
          state.rows.push({select, text, label, saved:item.already_saved});
        }
        suggestionControls();
      }
      async function analyzeMemorySuggestions() {
        const state = memorySuggestionState; if (!state || memorySuggestionBusy || researchFlow) return;
        const epoch = memorySuggestionEpoch, controller = new AbortController(); memorySuggestionController = controller;
        memorySuggestionBusy = true; state.writing = false;
        suggestionEl('status').textContent = 'Analyzing this message…'; suggestionEl('error').textContent = ''; suggestionEl('retry').hidden = true; suggestionControls();
        const timer = setTimeout(() => controller.abort(), 60000);
        try {
          // Only the clicked message and the model selected when opened leave the UI.
          const result = await memoryRequest('/api/memory-suggestions', 'POST', {message:state.message,model:state.model}, controller.signal);
          if (epoch !== memorySuggestionEpoch) return;
          if (!Array.isArray(result.suggestions) || result.suggestions.some(item => typeof item.content !== 'string' || !item.content.trim() || typeof item.already_saved !== 'boolean')) throw new Error('Invalid suggestions.');
          renderMemorySuggestions(result.suggestions);
          suggestionEl('status').textContent = result.suggestions.length ? 'Select any facts you want to save. Nothing is selected yet.' : 'No lasting facts found in this message. You can add your own below.';
        } catch (_) {
          if (epoch !== memorySuggestionEpoch) return;
          suggestionEl('status').textContent = 'Analysis unavailable. You can still add your own fact.';
          suggestionEl('error').textContent = 'Could not analyze this message. Your custom draft is kept. Retry analysis or enter a fact yourself.';
          suggestionEl('retry').textContent = 'Retry analysis'; suggestionEl('retry').hidden = false;
        } finally {
          clearTimeout(timer);
          if (epoch === memorySuggestionEpoch) { memorySuggestionBusy = false; memorySuggestionController = null; suggestionControls(); }
        }
      }
      function openMemorySuggestions(message, origin, bubble) {
        if (researchFlow || !settingsPanel.hidden || chatApp.hidden || memorySuggestionBusy) return;
        closeMemorySuggestions(false);
        memorySuggestionState = {message, model:modelSelect.value, origin, bubble, rows:[], refreshRequired:memorySuggestionNeedsRefresh, writing:false};
        suggestionEl('retry').hidden = true; suggestionControls();
        suggestionEl('dialog').showModal(); suggestionEl('cancel').focus();
        if (!modelSelect.value) { suggestionEl('status').textContent = 'Select a model to analyze messages. You can still add a custom fact.'; return; }
        void analyzeMemorySuggestions();
      }
      function selectedMemoryEntries() {
        const contents = (memorySuggestionState?.rows || []).filter(row => !row.saved && row.select.checked).map(row => row.text.value.trim());
        const custom = suggestionEl('custom').value.trim(); if (custom) contents.push(custom);
        return Array.from(new Set(contents.filter(Boolean))).map(content => ({category:'user',content}));
      }
      function suggestedMemoryKey(content) { return content.trim().replace(/\s+/g, ' ').toLowerCase(); }
      async function refreshMemorySuggestionOutcome() {
        const state = memorySuggestionState; if (!state || memorySuggestionBusy) return;
        const epoch = memorySuggestionEpoch, controller = new AbortController(); memorySuggestionController = controller;
        memorySuggestionBusy = true; suggestionControls();
        const timer = setTimeout(() => controller.abort(), 15000);
        try {
          const data = await memoryRequest('/api/memories', 'GET', undefined, controller.signal);
          if (epoch !== memorySuggestionEpoch) return;
          if (!validMemoryData(data)) throw new Error('Invalid memory.');
          for (const row of state.rows) {
            if (data.entries.some(entry => suggestedMemoryKey(entry.content) === suggestedMemoryKey(row.text.value))) { row.saved = true; row.select.checked = false; row.label.textContent = 'Already saved'; }
          }
          const custom = suggestionEl('custom').value.trim();
          if (custom && data.entries.some(entry => suggestedMemoryKey(entry.content) === suggestedMemoryKey(custom))) {
            // Keep the draft visible, but exclude the verified existing fact on subsequent saves.
            state.existingCustom = custom;
          } else state.existingCustom = '';
          state.refreshRequired = false; memorySuggestionNeedsRefresh = false; suggestionEl('retry').hidden = true;
          suggestionEl('error').textContent = '';
          suggestionEl('status').textContent = 'Saved memory refreshed. Existing facts are excluded. Review before saving again; the previous request was not replayed. Undo is unavailable for an unverified save.';
        } catch (_) { if (epoch === memorySuggestionEpoch) suggestionEl('error').textContent = 'Could not refresh saved memory. Refresh is required before another save.'; }
        finally { clearTimeout(timer); if (epoch === memorySuggestionEpoch) { memorySuggestionBusy = false; memorySuggestionController = null; suggestionControls(); } }
      }
      async function saveMemorySuggestions() {
        const state = memorySuggestionState; if (!state || memorySuggestionBusy || state.refreshRequired || researchFlow) return;
        const entries = selectedMemoryEntries().filter(entry => entry.content !== state.existingCustom);
        if (!entries.length) { suggestionEl('error').textContent = 'Select a suggestion or enter a new fact in Something else?'; return; }
        const epoch = memorySuggestionEpoch, controller = new AbortController(); memorySuggestionController = controller;
        memorySuggestionBusy = true; state.writing = true; suggestionEl('error').textContent = ''; suggestionEl('status').textContent = 'Saving and verifying…'; suggestionControls();
        memorySuggestionNeedsRefresh = true;
        const timer = setTimeout(() => controller.abort(), 15000);
        try {
          const result = await memoryRequest('/api/memories/batch', 'POST', {entries}, controller.signal);
          if (epoch !== memorySuggestionEpoch) return;
          if (!Array.isArray(result.entries) || !Array.isArray(result.created_ids) || result.created_ids.some(id => typeof id !== 'string')) throw new Error('Invalid save response.');
          const data = await memoryRequest('/api/memories', 'GET', undefined, controller.signal);
          if (epoch !== memorySuggestionEpoch) return;
          if (!validMemoryData(data) || entries.some(target => !result.entries.some(saved => suggestedMemoryKey(saved.content) === suggestedMemoryKey(target.content) && data.entries.some(current => current.id === saved.id && current.category === saved.category && current.content === saved.content))) || result.created_ids.some(id => !result.entries.some(entry => entry.id === id && entries.some(target => target.category === entry.category && target.content === entry.content)))) throw new Error('Save could not be verified.');
          const bubble = state.bubble, origin = state.origin;
          const created = result.entries.filter(entry => result.created_ids.includes(entry.id));
          memorySuggestionNeedsRefresh = false;
          closeMemorySuggestions(false);
          showMemorySavedConfirmation(bubble, created, result.entries.length);
          if (origin.isConnected) origin.focus();
        } catch (_) {
          if (epoch !== memorySuggestionEpoch) return;
          state.refreshRequired = true;
          suggestionEl('status').textContent = 'Refresh required';
          suggestionEl('error').textContent = 'The save failed or its outcome could not be verified. Your draft is kept. Refresh saved memory before saving again; this request will not be replayed.';
          suggestionEl('retry').textContent = 'Refresh saved memory'; suggestionEl('retry').hidden = false;
        } finally { clearTimeout(timer); if (epoch === memorySuggestionEpoch) { memorySuggestionBusy = false; state.writing = false; memorySuggestionController = null; suggestionControls(); } }
      }
      function showMemorySavedConfirmation(bubble, created, count) {
        if (!bubble.isConnected) return;
        const row = runNode('div', undefined, 'memory-saved-confirmation'); row.setAttribute('role', 'status');
        const alreadySaved = count - created.length;
        const status = runNode('span', created.length ? created.length + (created.length === 1 ? ' memory saved. ' : ' memories saved. ') + (alreadySaved ? alreadySaved + ' already remembered. ' : '') : 'Already remembered. No new memories saved. '); row.append(status);
        if (created.length) {
          const undo = runNode('button', 'Undo', 'reset'); undo.type = 'button'; undo.dataset.memoryUndo = '';
          let refreshRequired = false;
          undo.addEventListener('click', async () => {
            if (memorySuggestionBusy || researchFlow || !settingsPanel.hidden) return;
            const epoch = memorySuggestionEpoch, controller = new AbortController(); memorySuggestionController = controller;
            memorySuggestionBusy = true; undo.disabled = true;
            const timer = setTimeout(() => controller.abort(), 15000);
            try {
              // Check exact original targets first: never remove a subsequently edited fact.
              let data = await memoryRequest('/api/memories', 'GET', undefined, controller.signal);
              if (epoch !== memorySuggestionEpoch) return;
              if (!validMemoryData(data)) throw new Error('Invalid memory.');
              if (refreshRequired) {
                refreshRequired = false; status.textContent = 'Memory refreshed. Review before undoing remaining created facts. '; undo.textContent = 'Undo';
                if (created.every(target => !data.entries.some(entry => entry.id === target.id))) { status.textContent = 'Save undone.'; undo.remove(); }
                return;
              }
              for (const target of created) {
                const current = data.entries.find(entry => entry.id === target.id);
                if (!current) continue;
                if (!target.updated_at || current.updated_at !== target.updated_at || current.category !== target.category || current.content !== target.content) throw new Error('Memory changed.');
                await memoryRequest('/api/memories/' + encodeURIComponent(target.id), 'DELETE', undefined, controller.signal, {'If-Match':JSON.stringify(target.updated_at)});
                if (epoch !== memorySuggestionEpoch) return;
              }
              data = await memoryRequest('/api/memories', 'GET', undefined, controller.signal);
              if (epoch !== memorySuggestionEpoch) return;
              if (!validMemoryData(data) || created.some(target => data.entries.some(entry => entry.id === target.id))) throw new Error('Undo not verified.');
              status.textContent = 'Save undone. Previously saved facts were kept.'; undo.remove();
            } catch (_) {
              if (epoch !== memorySuggestionEpoch) return;
              refreshRequired = true; status.textContent = 'Undo outcome unknown or a fact changed. Refresh before trying again. '; undo.textContent = 'Refresh memory';
            } finally { clearTimeout(timer); if (epoch === memorySuggestionEpoch) { memorySuggestionBusy = false; memorySuggestionController = null; undo.disabled = false; } }
          }); row.append(undo);
        }
        bubble.append(row);
      }
      suggestionEl('custom').addEventListener('input', suggestionControls);
      suggestionEl('save').addEventListener('click', () => { void saveMemorySuggestions(); });
      suggestionEl('retry').addEventListener('click', () => { if (memorySuggestionState?.refreshRequired) void refreshMemorySuggestionOutcome(); else void analyzeMemorySuggestions(); });
      suggestionEl('cancel').addEventListener('click', () => closeMemorySuggestions());
      suggestionEl('dialog').addEventListener('cancel', event => { event.preventDefault(); closeMemorySuggestions(); });
      suggestionEl('dialog').addEventListener('keydown', event => {
        if (event.key !== 'Tab') return;
        const controls = Array.from(suggestionEl('dialog').querySelectorAll('button:not(:disabled), textarea:not(:disabled), input:not(:disabled)')).filter(node => node.getClientRects().length);
        const first = controls[0], last = controls[controls.length - 1];
        if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last?.focus(); }
        else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first?.focus(); }
      });
      const memoryEl = id => document.getElementById('memory-' + id);
      let memoryEpoch = 0, memoryBusy = false, memoryData = null, memoryEditID = '', memoryOrigin = null;
      let memoryController = null;
      function memoryControls() {
        memoryEl('card').setAttribute('aria-busy', String(memoryBusy));
        for (const control of memoryEl('card').querySelectorAll('button, input, select, textarea')) {
          control.disabled = memoryBusy || (!memoryData && !['memory-retry','memory-content','memory-category','memory-cancel'].includes(control.id));
        }
      }
      function closeMemoryForm(restoreFocus = true) {
        memoryEl('form').reset(); memoryEl('form').hidden = true; memoryEditID = '';
        memoryEl('form-error').textContent = '';
        if (restoreFocus) (memoryOrigin?.isConnected && memoryOrigin.getClientRects().length ? memoryOrigin : memoryEl('create')).focus();
        memoryOrigin = null;
      }
      function resetMemory() {
        closeMemorySuggestions(false);
        ++memoryEpoch;
        if (memoryController) memoryController.abort();
        memoryController = null; memoryBusy = false; memoryData = null;
        closeMemoryForm(false); memoryEl('list').replaceChildren(); memoryEl('enabled').checked = false;
        memoryEl('error').textContent = ''; memoryEl('status').textContent = 'Not loaded'; memoryControls();
      }
      function openMemoryForm(entry, origin) {
        closeMemoryForm(false); memoryOrigin = origin; memoryEditID = entry?.id || '';
        memoryEl('form-title').textContent = memoryEditID ? 'Edit memory' : 'Save memory';
        memoryEl('category').value = entry?.category === 'project' ? 'project' : 'user';
        memoryEl('content').value = entry?.content || '';
        memoryEl('form').hidden = false; memoryControls();
        memoryEl('content').focus(); memoryEl('form').scrollIntoView({block:'nearest'});
      }
      function renderMemory() {
        const list = memoryEl('list'); list.replaceChildren();
        memoryEl('enabled').checked = Boolean(memoryData?.enabled);
        if (!memoryData) { memoryControls(); return; }
        memoryEl('status').textContent = (memoryData.enabled ? 'Enabled' : 'Disabled') + ' · ' + memoryData.entries.length + ' saved memories';
        if (!memoryData.entries.length) list.append(runNode('p', 'No saved memories.', 'connection-detail'));
        for (const entry of memoryData.entries) {
          const row = runNode('article', undefined, 'memory-entry');
          const heading = runNode('h3', entry.category === 'project' ? 'Project' : 'User');
          const body = runNode('p', entry.content, 'memory-fact');
          const updated = runNode('p', entry.updated_at ? 'Updated: ' + entry.updated_at : '', 'connection-detail');
          const actions = runNode('div', undefined, 'research-settings-actions');
          const edit = runNode('button', 'Edit', 'reset'), remove = runNode('button', 'Delete', 'reset danger');
          edit.type = remove.type = 'button'; edit.dataset.memoryEdit = entry.id; remove.dataset.memoryDelete = entry.id;
          edit.setAttribute('aria-label', 'Edit ' + entry.category + ' memory: ' + entry.content);
          remove.setAttribute('aria-label', 'Delete ' + entry.category + ' memory: ' + entry.content);
          edit.addEventListener('click', () => openMemoryForm(entry, edit));
          remove.addEventListener('click', () => {
            if (memoryBusy) return;
            const confirm = runNode('button', 'Confirm delete', 'reset danger'); confirm.type = 'button'; confirm.dataset.memoryConfirm = entry.id;
            const cancel = runNode('button', 'Keep memory', 'reset'); cancel.type = 'button';
            confirm.addEventListener('click', () => { void mutateMemory('/api/memories/' + encodeURIComponent(entry.id), 'DELETE', undefined, 'delete', entry.id); });
            cancel.addEventListener('click', () => { actions.replaceChildren(edit, remove); remove.focus(); });
            actions.replaceChildren(runNode('span', 'Delete this memory?'), confirm, cancel); confirm.focus();
          });
          actions.append(edit, remove); row.append(heading, body, updated, actions); list.append(row);
        }
        memoryControls();
      }
      async function memoryRequest(path, method, body, signal, headers = {}) {
        const response = await fetch(path, {method, cache:'no-store', signal, headers:{...(body === undefined ? {} : {'Content-Type':'application/json'}),...headers}, body:body === undefined ? undefined : JSON.stringify(body)});
        const result = await response.json();
        if (!response.ok) throw new Error(typeof result.error === 'string' ? result.error : 'Memory request failed.');
        return result;
      }
      function validMemoryData(data) { return data && typeof data.enabled === 'boolean' && Array.isArray(data.entries); }
      async function readMemory() {
        if (memoryBusy || settingsPanel.hidden || chatApp.hidden) return;
        const epoch = memoryEpoch, controller = new AbortController(); memoryController = controller;
        memoryBusy = true; memoryEl('error').textContent = ''; memoryEl('status').textContent = 'Loading memory…'; memoryControls();
        const timer = setTimeout(() => controller.abort(), 15000);
        try {
          const data = await memoryRequest('/api/memories', 'GET', undefined, controller.signal);
          if (epoch !== memoryEpoch) return;
          if (!validMemoryData(data)) throw new Error('Invalid memory response.');
          memoryData = data; renderMemory();
        } catch (_) {
          if (epoch === memoryEpoch) {
            memoryData = null; memoryEl('list').replaceChildren(); memoryEl('status').textContent = 'Memory unavailable';
            memoryEl('error').textContent = 'Could not load saved memory. Refresh memory to try again.';
          }
        } finally {
          clearTimeout(timer);
          if (epoch === memoryEpoch) {
            memoryBusy = false; memoryController = null; memoryControls();
            if (!memoryEl('form').hidden && document.activeElement.id === 'back-to-chat') memoryEl('content').focus();
          }
        }
      }
      async function mutateMemory(path, method, body, action, id) {
        if (memoryBusy) return;
        const epoch = memoryEpoch, controller = new AbortController(); memoryController = controller;
        const error = memoryEl(action === 'save' ? 'form-error' : 'error');
        memoryBusy = true; error.textContent = ''; memoryControls();
        const timer = setTimeout(() => controller.abort(), 15000);
        let acknowledged = false;
        try {
          const result = await memoryRequest(path, method, body, controller.signal);
          if (epoch !== memoryEpoch) return;
          acknowledged = true;
          const data = await memoryRequest('/api/memories', 'GET', undefined, controller.signal);
          if (epoch !== memoryEpoch) return;
          if (!validMemoryData(data)) throw new Error('Could not verify memory.');
          const saved = action === 'save' ? data.entries.find(entry => entry.id === result.entry?.id) : null;
          if ((action === 'save' && (!saved || saved.content !== body.content || saved.category !== body.category)) ||
              (action === 'delete' && data.entries.some(entry => entry.id === id)) ||
              (action === 'toggle' && data.enabled !== body.enabled)) throw new Error('Change could not be verified.');
          memoryData = data;
          if (action === 'save' || (action === 'delete' && memoryEditID === id)) closeMemoryForm(false);
          renderMemory(); memoryEl('status').textContent += ' · ' + (action === 'save' ? 'Memory saved.' : action === 'delete' ? 'Memory deleted.' : 'Setting saved.');
          (action === 'save' || action === 'delete' ? memoryEl('create') : memoryEl('enabled')).focus();
        } catch (failure) {
          if (epoch === memoryEpoch) {
            // Never replay an ambiguous write; force a fresh read before another save.
            memoryData = null; memoryEl('list').replaceChildren(); memoryEl('enabled').checked = false;
            memoryEl('status').textContent = 'Refresh required';
            error.textContent = (acknowledged ? 'The change was accepted but could not be verified. ' : 'The request failed or its outcome is unknown. ') + 'Refresh memory before trying again. Your draft is kept; the request was not replayed.';
          }
        } finally {
          clearTimeout(timer);
          if (epoch === memoryEpoch) { memoryBusy = false; memoryController = null; memoryControls(); }
        }
      }
      memoryEl('retry').addEventListener('click', () => { void readMemory(); });
      memoryEl('create').addEventListener('click', event => openMemoryForm(null, event.currentTarget));
      memoryEl('cancel').addEventListener('click', () => closeMemoryForm());
      memoryEl('form').addEventListener('submit', event => {
        event.preventDefault(); if (memoryBusy || !memoryData) return;
        const content = memoryEl('content').value.trim();
        if (!content) { memoryEl('form-error').textContent = 'Enter a fact to remember.'; memoryEl('content').focus(); return; }
        void mutateMemory('/api/memories' + (memoryEditID ? '/' + encodeURIComponent(memoryEditID) : ''), memoryEditID ? 'PUT' : 'POST', {category:memoryEl('category').value,content}, 'save');
      });
      memoryEl('enabled').addEventListener('change', () => {
        if (!memoryData || memoryBusy) return;
        void mutateMemory('/api/memory-settings', 'PUT', {enabled:memoryEl('enabled').checked}, 'toggle');
      });
      memoryEl('export').addEventListener('click', async () => {
        if (memoryBusy || !memoryData) return;
        const epoch = memoryEpoch, controller = new AbortController(); memoryController = controller;
        memoryBusy = true; memoryEl('error').textContent = ''; memoryControls();
        const timer = setTimeout(() => controller.abort(), 15000);
        try {
          const response = await fetch('/api/memories/export', {cache:'no-store',signal:controller.signal});
          if (!response.ok) throw new Error('export');
          const blob = await response.blob(); if (epoch !== memoryEpoch) return;
          const url = URL.createObjectURL(blob), link = document.createElement('a'); link.href = url; link.download = 'agent-memories.json';
          document.body.append(link); link.click(); link.remove(); setTimeout(() => URL.revokeObjectURL(url), 1000);
          memoryEl('status').textContent = 'Memory export downloaded.';
        } catch (_) { if (epoch === memoryEpoch) memoryEl('error').textContent = 'Memory export failed. Try again.'; }
        finally { clearTimeout(timer); if (epoch === memoryEpoch) { memoryBusy = false; memoryController = null; memoryControls(); } }
      });
      window.addEventListener('pagehide', resetMemory);

      const permissionEl = id => document.getElementById('permissions-' + id);
      const permissionsPath = '/api/research/permissions';
      let permissionsEpoch = 0, permissionsMutation = null, permissionKeyChanging = false;

      function clearPermissions() {
        ++permissionsEpoch;
        permissionEl('list').replaceChildren();
        permissionEl('status').textContent = '';
        permissionEl('error').textContent = '';
        permissionEl('retry').hidden = true;
      }
      function renderPermissions(data) {
        if (!Array.isArray(data.grants)) throw new Error('Search permissions could not be read.');
        const list = permissionEl('list');
        list.replaceChildren();
        for (const grant of data.grants) {
          if (!grant?.id || !['session','always'].includes(grant.scope)) continue;
          const label = grant.scope === 'always' ? 'All conversations' : 'Conversation: ' + (grant.title || 'Untitled');
          const row = runNode('li', undefined, 'research-settings-grant');
          const button = runNode('button', 'Revoke', 'reset danger');
          button.type = 'button';
          button.setAttribute('aria-label', 'Revoke search permission for ' + label);
          button.addEventListener('click', () => void revokeSearchPermission(grant.id));
          row.append(runNode('span', label), button);
          list.append(row);
        }
        permissionEl('status').textContent = list.childElementCount ? '' : 'No saved search permissions.';
      }
      async function readSearchPermissions(unconfirmedId = '') {
        if (permissionKeyChanging) return;
        clearPermissions();
        const epoch = permissionsEpoch;
        permissionEl('status').textContent = 'Loading search permissions…';
        await permissionsMutation?.catch(() => {});
        if (epoch !== permissionsEpoch) return;
        try {
          const data = await researchAPI(permissionsPath);
          if (epoch !== permissionsEpoch) return;
          renderPermissions(data);
          if (unconfirmedId && data.grants.some(grant => grant.id === unconfirmedId)) {
            permissionEl('error').textContent = 'Revocation was not confirmed. This search permission is still listed.';
          }
        } catch (_) {
          if (epoch !== permissionsEpoch) return;
          permissionEl('status').textContent = '';
          permissionEl('error').textContent = 'Could not load search permissions.';
          permissionEl('retry').hidden = false;
        }
      }
      async function revokeSearchPermission(id) {
        if (permissionsMutation || permissionKeyChanging || settingsPanel.hidden) return;
        const epoch = permissionsEpoch;
        const restoreFocus = permissionEl('list').contains(document.activeElement);
        for (const button of permissionEl('list').querySelectorAll('button')) button.disabled = true;
        permissionEl('status').textContent = 'Revoking search permission…';
        permissionsMutation = researchAPI(permissionsPath + '/revoke', {id});
        let refresh = false;
        try {
          const data = await permissionsMutation;
          if (epoch === permissionsEpoch) renderPermissions(data);
        } catch (_) {
          refresh = epoch === permissionsEpoch;
        } finally { permissionsMutation = null; }
        if (refresh) {
          // The write may have committed. Reconcile read-only; never replay it.
          await readSearchPermissions(id);
          if (epoch + 1 === permissionsEpoch && restoreFocus && document.activeElement === document.body) permissionEl('title').focus();
          return;
        }
        if (epoch === permissionsEpoch && restoreFocus && document.activeElement === document.body) permissionEl('title').focus();
      }
      permissionEl('retry').addEventListener('click', () => void readSearchPermissions());
      window.addEventListener('pagehide', clearPermissions);

      function showSettings(open, updateURL = true) {
        if (researchFlow) return;
        closeMemorySuggestions(false);
        if (open) closeRunInspector(false);
        if (!open) { stopUsage(); leaveSearchSettings(); clearPermissions(); resetMemory(); }
        if (updateURL && (window.location.hash === '#settings') !== open) {
          const url = new URL(window.location.href);
          url.hash = open ? 'settings' : '';
          window.history.pushState(null, '', url);
        }
        settingsPanel.hidden = !open;
        document.getElementById('settings-title').hidden = !open;
        messageList.hidden = open;
        document.getElementById('chat-layout').hidden = open;
        document.querySelector('.composer-wrap').hidden = open;
        settingsButton.setAttribute('aria-pressed', String(open));
        closeAccount(false);
        setSidebar(false, false);
        if (!passwordBusy) { passwordForm.reset(); passwordStatus.textContent = ''; }
        if (open) { void readSearchSettings(); void readSearchPermissions(); void readMemory(); document.getElementById('back-to-chat').focus(); if (!connectionBusy) refreshConnectionState(); }
        else input.focus();
      }
      settingsButton.addEventListener('click', function () { showSettings(true); });
      document.getElementById('manage-connections').addEventListener('click', function () { showSettings(true); });
      document.getElementById('back-to-chat').addEventListener('click', function () { showSettings(false); });
      function restorePage() {
        if (!chatApp.hidden) showSettings(window.location.hash === '#settings', false);
      }
      window.addEventListener('popstate', restorePage);
      window.addEventListener('hashchange', restorePage);
      document.getElementById('security-toggle').addEventListener('click', function () {
        if (passwordBusy) return;
        const open = passwordForm.hidden;
        passwordForm.hidden = !open;
        this.setAttribute('aria-expanded', String(open));
        document.getElementById('security-chevron').textContent = open ? '−' : '＋';
        if (!open) { passwordForm.reset(); passwordStatus.textContent = ''; }
      });
      passwordForm.addEventListener('submit', async function (event) {
        event.preventDefault();
        if (passwordBusy) return;
        passwordStatus.classList.add('error');
        if (newPassword.value !== confirmPassword.value) { passwordStatus.textContent = 'New passwords do not match.'; confirmPassword.focus(); return; }
        if (Array.from(newPassword.value).length < 12 || new TextEncoder().encode(newPassword.value).length > 72) { passwordStatus.textContent = 'Use at least 12 characters and no more than 72 bytes.'; newPassword.focus(); return; }
        passwordBusy = true;
        passwordStatus.textContent = '';
        const button = document.getElementById('password-submit');
        const controls = Array.from(passwordForm.elements);
        controls.forEach(control => { control.disabled = true; });
        passwordForm.setAttribute('aria-busy', 'true');
        button.textContent = 'Updating…';
        try {
          const response = await fetch('/api/auth/password', {
            method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ current_password: currentPassword.value, new_password: newPassword.value })
          });
          const result = await response.json();
          if (!response.ok) throw new Error(result.error || 'Password could not be updated. Please try again.');
          passwordForm.reset();
          passwordStatus.classList.remove('error');
          passwordStatus.textContent = 'Password updated. Your other sessions have been signed out.';
        } catch (error) { passwordStatus.textContent = error.message || 'Password could not be updated. Please try again.'; }
        finally {
          passwordBusy = false;
          controls.forEach(control => { control.disabled = false; });
          passwordForm.setAttribute('aria-busy', 'false');
          button.textContent = 'Update password';
          if (settingsPanel.hidden) { passwordForm.reset(); passwordStatus.textContent = ''; }
        }
      });

      function closeAccount(restoreFocus) {
        accountMenu.hidden = true;
        accountToggle.setAttribute('aria-expanded', 'false');
        if (restoreFocus) accountToggle.focus();
      }
      function setSidebar(open, restoreFocus) {
        const expanded = mobile.matches && open;
        chatApp.classList.toggle('sidebar-open', expanded);
        sidebarToggle.setAttribute('aria-expanded', String(expanded));
        sidebarToggle.setAttribute('aria-label', expanded ? 'Close session navigation' : 'Open session navigation');
        backdrop.hidden = !expanded;
        updateSidebarInert();
        if (!expanded) {
          closeAccount(false);
          if (mobile.matches) setConversationSearch(false);
        }
        if (expanded) document.getElementById('new-chat').focus({ preventScroll: true });
        else if (restoreFocus && mobile.matches) sidebarToggle.focus();
      }
      sidebarToggle.addEventListener('click', function () { setSidebar(!chatApp.classList.contains('sidebar-open'), true); });
      backdrop.addEventListener('click', function () { setSidebar(false, true); });
      mobile.addEventListener('change', function () { setSidebar(false, false); });
      setSidebar(false, false);
      const sidebarResize = document.getElementById('sidebar-resize');
      function setSidebarWidth(width) {
        const max = Math.min(480, window.innerWidth * .45);
        width = Math.round(Math.max(180, Math.min(max, width)));
        chatApp.style.setProperty('--sidebar-width', width + 'px');
        sidebarResize.setAttribute('aria-valuenow', String(width));
        sidebarResize.setAttribute('aria-valuemax', String(Math.floor(max)));
      }
      function resizeWithPointer(handle, start) {
        handle.addEventListener('pointerdown', function (event) {
          if (event.button !== 0) return;
          const move = start(event);
          if (!move) return;
          event.preventDefault();
          handle.setPointerCapture(event.pointerId);
          function moving(next) { if (next.pointerId === event.pointerId) move(next); }
          function finish(next) {
            if (next.pointerId !== event.pointerId) return;
            window.removeEventListener('pointermove', moving);
            handle.removeEventListener('lostpointercapture', finish);
            window.removeEventListener('pointerup', finish);
            window.removeEventListener('pointercancel', finish);
            if (handle.hasPointerCapture(event.pointerId)) handle.releasePointerCapture(event.pointerId);
          }
          window.addEventListener('pointermove', moving);
          handle.addEventListener('lostpointercapture', finish);
          window.addEventListener('pointerup', finish);
          window.addEventListener('pointercancel', finish);
        });
      }
      resizeWithPointer(sidebarResize, function (event) {
        if (mobile.matches) return;
        const width = sidebar.getBoundingClientRect().width, x = event.clientX;
        return next => { if (!mobile.matches) setSidebarWidth(width + next.clientX - x); };
      });
      const composerResize = document.getElementById('composer-resize');
      function setComposerHeight(height) {
        input.style.height = Math.max(42, Math.min(400, window.innerHeight * .45, height)) + 'px';
      }
      resizeWithPointer(composerResize, function (event) {
        const height = input.getBoundingClientRect().height, y = event.clientY;
        return next => setComposerHeight(height + y - next.clientY);
      });
      composerResize.addEventListener('keydown', function (event) {
        if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return;
        event.preventDefault();
        setComposerHeight(input.getBoundingClientRect().height + (event.key === 'ArrowUp' ? 16 : -16));
      });
      sidebarResize.addEventListener('keydown', function (event) {
        if (mobile.matches) return;
        const width = sidebar.getBoundingClientRect().width;
        const values = { ArrowLeft: width - 16, ArrowRight: width + 16, Home: 180, End: 480 };
        if (!(event.key in values)) return;
        event.preventDefault();
        setSidebarWidth(values[event.key]);
      });
      window.addEventListener('resize', function () {
        if (!chatApp.hidden && !mobile.matches) setSidebarWidth(sidebar.getBoundingClientRect().width);
      });
      accountToggle.addEventListener('click', function () {
        const open = accountMenu.hidden;
        accountMenu.hidden = !open;
        accountToggle.setAttribute('aria-expanded', String(open));
      });
      document.addEventListener('click', function (event) {
        if (!accountMenu.hidden && !event.target.closest('.account-area')) closeAccount(false);
      });
      document.addEventListener('keydown', function (event) {
        if (event.key === 'Escape' && !event.isComposing) {
          if (!accountMenu.hidden) { closeAccount(true); event.preventDefault(); }
          else if (chatApp.classList.contains('sidebar-open')) { setSidebar(false, true); event.preventDefault(); }
        }
        if (event.key === 'Tab' && mobile.matches && chatApp.classList.contains('sidebar-open')) {
          const controls = Array.from(sidebar.querySelectorAll('button, input, select, a[href]')).filter(el => !el.disabled && el.getClientRects().length);
          const first = controls[0], last = controls[controls.length - 1];
          if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last.focus(); }
          else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first.focus(); }
        }
      });
      passwordToggle.addEventListener('click', function () {
        const visible = passwordInput.type === 'password';
        passwordInput.type = visible ? 'text' : 'password';
        passwordToggle.setAttribute('aria-pressed', String(visible));
        passwordToggle.setAttribute('aria-label', visible ? 'Hide password' : 'Show password');
        passwordToggle.textContent = visible ? 'Hide' : 'Show';
      });

      accountModeButton.addEventListener('click', function () {
        if (authBusy) return;
        registering = !registering;
        document.getElementById('auth-title').textContent = registering ? 'Make yourself at home.' : 'Welcome back.';
        document.getElementById('auth-intro').textContent = registering ? 'Create your personal Daemon account.' : 'Sign in to pick up the conversation.';
        document.getElementById('account-mode-label').textContent = registering ? 'Already have an account?' : 'New to Daemon?';
        document.getElementById('password-hint').hidden = !registering;
        accountSubmit.textContent = registering ? 'Create account' : 'Sign in';
        accountModeButton.textContent = registering ? 'Sign in' : 'Create an account';
        accountForm.reset();
        passwordInput.autocomplete = registering ? 'new-password' : 'current-password';
        passwordInput.type = 'password';
        passwordToggle.setAttribute('aria-pressed', 'false');
        passwordToggle.setAttribute('aria-label', 'Show password');
        passwordToggle.textContent = 'Show';
        authError.textContent = '';
        usernameInput.removeAttribute('aria-invalid');
        passwordInput.removeAttribute('aria-invalid');
        usernameInput.focus();
      });

      accountForm.addEventListener('submit', async function (event) {
        event.preventDefault();
        if (authBusy) return;
        const credentials = { username: usernameInput.value, password: passwordInput.value };
        authBusy = true;
        for (const control of [accountSubmit, accountModeButton, usernameInput, passwordInput, passwordToggle]) control.disabled = true;
        accountForm.setAttribute('aria-busy', 'true');
        accountSubmit.setAttribute('aria-busy', 'true');
        accountSubmit.textContent = registering ? 'Creating account…' : 'Signing in…';
        authError.textContent = '';
        try {
          const response = await fetch(registering ? '/api/auth/register' : '/api/auth/login', {
            method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(credentials)
          });
          const result = await response.json();
          if (!response.ok) throw new Error(result.error || 'Account request failed.');
          window.location.reload();
        } catch (error) {
          authError.textContent = error.message || 'Account request failed.';
          usernameInput.setAttribute('aria-invalid', 'true');
          passwordInput.setAttribute('aria-invalid', 'true');
        } finally {
          authBusy = false;
          for (const control of [accountSubmit, accountModeButton, usernameInput, passwordInput, passwordToggle]) control.disabled = false;
          accountForm.setAttribute('aria-busy', 'false');
          accountSubmit.setAttribute('aria-busy', 'false');
          accountSubmit.textContent = registering ? 'Create account' : 'Sign in';
        }
      });

      function setInteractionState() {
        const locked = busy || loadingConversation;
        sendButton.disabled = locked;
        document.getElementById('new-chat').disabled = locked;
        for (const button of conversationList.querySelectorAll('.session')) button.disabled = locked;
        form.setAttribute('aria-busy', String(locked));
        settingsButton.disabled = researchFlow;
        document.getElementById('logout-button').disabled = researchFlow;
        modelSelect.disabled = researchFlow || !modelsAvailable;
      }

      function historyGroup(seconds) {
        const date = new Date(Number(seconds) * 1000);
        if (!Number.isFinite(date.getTime()) || !seconds) return 'Earlier';
        const today = new Date(); today.setHours(0, 0, 0, 0);
        const yesterday = new Date(today); yesterday.setDate(yesterday.getDate() - 1);
        const week = new Date(today); week.setDate(week.getDate() - 7);
        if (date >= today) return 'Today';
        if (date >= yesterday) return 'Yesterday';
        if (date >= week) return 'Previous 7 days';
        return 'Earlier';
      }

      function renderConversations() {
        conversationList.replaceChildren();
        if (historyError) {
          const error = document.createElement('p'); error.className = 'history-state error'; error.textContent = historyError;
          const retry = document.createElement('button'); retry.type = 'button'; retry.className = 'reset'; retry.textContent = 'Retry';
          retry.addEventListener('click', function () { void refreshConversations(); });
          conversationList.append(error, retry);
        }
        const query = conversationSearch.value.trim().toLocaleLowerCase();
        const matches = savedConversations.filter(item => (item.title || 'Conversation').toLocaleLowerCase().includes(query));
        for (const group of ['Today', 'Yesterday', 'Previous 7 days', 'Earlier']) {
          const items = matches.filter(item => historyGroup(item.updated_at) === group);
          if (!items.length) continue;
          const heading = document.createElement('h2'); heading.className = 'history-group'; heading.textContent = group; conversationList.appendChild(heading);
          for (const item of items) {
            const button = document.createElement('button'); button.type = 'button'; button.className = 'session';
            const title = document.createElement('span');
            title.className = 'session-title';
            title.textContent = item.title || 'Conversation';
            button.title = title.textContent;
            button.appendChild(title);
            button.dataset.conversationId = item.id;
            if (item.id === conversationId) button.setAttribute('aria-current', 'true');
            const date = new Date(Number(item.updated_at) * 1000);
            if (item.updated_at && Number.isFinite(date.getTime())) { const label = document.createElement('small'); label.textContent = date.toLocaleDateString(undefined, { month: 'short', day: 'numeric' }); button.appendChild(label); }
            button.addEventListener('click', function () { void loadConversation(item); });
            conversationList.appendChild(button);
          }
        }
        if (!matches.length && !historyError) {
          const empty = document.createElement('p'); empty.className = 'history-state'; empty.textContent = query ? 'No matching conversations.' : 'No saved conversations yet.'; conversationList.appendChild(empty);
        }
        setInteractionState();
      }
      conversationSearch.addEventListener('input', renderConversations);
      function setConversationSearch(open, restoreFocus) {
        conversationSearchField.hidden = !open;
        conversationSearchToggle.setAttribute('aria-expanded', String(open));
        if (!open && conversationSearch.value) {
          conversationSearch.value = '';
          renderConversations();
        }
        if (open) conversationSearch.focus({ preventScroll: true });
        else if (restoreFocus) conversationSearchToggle.focus({ preventScroll: true });
      }
      conversationSearchToggle.addEventListener('click', function () {
        setConversationSearch(conversationSearchField.hidden, true);
      });
      sidebar.addEventListener('keydown', function (event) {
        if (event.key !== 'Escape' || event.isComposing || conversationSearchField.hidden || !accountMenu.hidden) return;
        event.preventDefault();
        event.stopPropagation();
        setConversationSearch(false, true);
      });

      async function refreshConversations() {
        const request = ++historyRequest;
        try {
          const response = await fetch('/api/conversations', { cache: 'no-store' });
          const result = await response.json();
          if (!response.ok || !Array.isArray(result.conversations)) throw new Error('load');
          if (request !== historyRequest) return;
          savedConversations = result.conversations.filter(item => item && item.id).sort((a, b) => Number(b.updated_at || 0) - Number(a.updated_at || 0));
          historyError = '';
        } catch (_) { if (request !== historyRequest) return; historyError = 'Saved conversations could not be loaded.'; }
        renderConversations();
      }

      async function requireSignIn() {
        authLoading.hidden = false;
        authGate.hidden = true;
        chatApp.hidden = true;
        resetMemory();
        try {
          const response = await fetch('/api/auth/me', { cache: 'no-store' });
          if (!response.ok) throw new Error('signed out');
          const user = await response.json();
          if (modelStorageKey !== 'everyoneagent.model' && modelStorageKey !== 'everyoneagent.model.' + user.id) { authorizationController?.abort(); authorizationController = null; stopDeviceLogin(); connectionBusy = false; }
          modelStorageKey = 'everyoneagent.model.' + user.id;
          document.getElementById('current-username').textContent = user.username;
          document.getElementById('user-avatar').textContent = Array.from(user.username || '?')[0].toLocaleUpperCase();
          authGate.hidden = true;
          authLoading.hidden = true;
          chatApp.hidden = false;
          restorePage();
          connectionStatus.textContent = 'Signed in as ' + user.username + '.';
          await refreshConnectionState();
          await refreshConversations();
        } catch (_) { authorizationController?.abort(); authorizationController = null; stopUsage(); stopDeviceLogin(); connectionBusy = false; authLoading.hidden = true; authGate.hidden = false; chatApp.hidden = true; }
      }

      document.getElementById('logout-button').addEventListener('click', async function () {
        if (researchFlow) return;
        if (searchBusy) return;
        resetMemory();
        leaveSearchSettings();
        clearPermissions();
        const button = this;
        const error = document.getElementById('logout-error');
        error.hidden = true; button.disabled = true;
        try {
          const response = await fetch('/api/auth/logout', { method: 'POST' });
          if (!response.ok) throw new Error('Sign out failed. Please try again.');
          authorizationController?.abort(); authorizationController = null; stopUsage(); stopDeviceLogin();
          window.location.reload();
        } catch (_) { error.textContent = 'Sign out failed. Please try again.'; error.hidden = false; if (!settingsPanel.hidden) void readSearchPermissions(); }
        finally { button.disabled = false; }
      });

      async function loadConversation(item) {
        if (busy || loadingConversation) return;
        showSettings(false);
        loadingConversation = true;
        const version = ++conversationVersion;
        setInteractionState();
        setSidebar(false, true);
        try {
          const response = await fetch('/api/conversations/' + encodeURIComponent(item.id), { cache: 'no-store' });
          const result = await response.json();
          if (!response.ok || !Array.isArray(result.messages)) throw new Error('load');
          if (version !== conversationVersion) return;
          conversationId = item.id;
          closeRunInspector(false);
          omittedConversationMessages = Number(result.omitted_messages) || 0;
          historyError = '';
          conversation.length = 0;
          closeMessageMenu();
          messageList.replaceChildren();
          input.value = '';
          for (const item of result.messages || []) { const bubble = addMessage(item.role, item.content); if (item.role === 'assistant') attachRun(bubble, item.run_id); conversation.push({ role: item.role, content: item.content }); }
          setConversationNotice();
          notice.classList.remove('error');
          renderConversations();
        } catch (_) {
          if (version === conversationVersion) {
            showError('That conversation could not be loaded. Your current conversation is unchanged.', '');
            historyError = 'That conversation could not be loaded. Select it again to retry.';
            renderConversations();
          }
        } finally {
          loadingConversation = false;
          setInteractionState();
        }
      }

      // A deliberately small Markdown subset. Build DOM nodes, never interpret
      // model output as HTML or load embedded images/resources.
      function appendMessageInline(parent, value, depth = 0) {
        if (depth > 6) { parent.append(document.createTextNode(value)); return; }
        const tokens = /\x60([^\x60\n]+)\x60|\*\*([^\n]+?)\*\*|\*([^*\n]+)\*|\[([^\]\n]+)\]\(([^\s)]+)\)/g;
        let offset = 0;
        for (const match of value.matchAll(tokens)) {
          parent.append(document.createTextNode(value.slice(offset, match.index)));
          let node;
          if (match[1] !== undefined) {
            node = document.createElement('code');
            node.textContent = match[1];
          } else if (match[2] !== undefined || match[3] !== undefined) {
            node = document.createElement(match[2] !== undefined ? 'strong' : 'em');
            appendMessageInline(node, match[2] ?? match[3], depth + 1);
          } else {
            let url;
            try { url = new URL(match[5]); } catch (_) {}
            if (url && (url.protocol === 'https:' || url.protocol === 'http:')) {
              node = document.createElement('a');
              node.href = url.href;
              node.target = '_blank';
              node.rel = 'noopener noreferrer';
              appendMessageInline(node, match[4], depth + 1);
            } else {
              node = document.createTextNode(match[0]);
            }
          }
          parent.append(node);
          offset = match.index + match[0].length;
        }
        parent.append(document.createTextNode(value.slice(offset)));
      }

      function splitMessageTableRow(line) {
        line = line.trim();
        const cells = [''];
        let offset = 0;
        let trailingPipe = false;
        for (const match of line.matchAll(/\\[\\|]|\|/g)) {
          cells[cells.length - 1] += line.slice(offset, match.index);
          offset = match.index + match[0].length;
          if (match[0] === '|') {
            cells.push('');
            trailingPipe = offset === line.length;
          } else {
            cells[cells.length - 1] += match[0] === '\\|' ? '|' : match[0];
            trailingPipe = false;
          }
        }
        if (cells.length === 1) return null;
        cells[cells.length - 1] += line.slice(offset);
        if (line.startsWith('|')) cells.shift();
        if (trailingPipe) cells.pop();
        return cells.map(cell => cell.trim());
      }

      function appendMessageTable(parent, lines, start, blockStart) {
        if (start + 1 >= lines.length || !/^\s*[:|\-]/.test(lines[start + 1])) return start;
        const delimiters = splitMessageTableRow(lines[start + 1]);
        if (!delimiters?.length || !delimiters.every(cell => /^:?-+:?$/.test(cell))) return start;
        const headings = splitMessageTableRow(lines[start]);
        // Leave exceptionally wide tables as text rather than expanding each row into many cells.
        if (headings?.length !== delimiters.length || headings.length > 32) return start;

        const scroller = document.createElement('div');
        scroller.className = 'message-table-scroll';
        scroller.tabIndex = 0;
        scroller.setAttribute('role', 'region');
        scroller.setAttribute('aria-label', 'Response table');
        const table = document.createElement('table');
        const head = document.createElement('thead');
        const body = document.createElement('tbody');
        const appendRow = (section, cells, header) => {
          const row = document.createElement('tr');
          delimiters.forEach((delimiter, index) => {
            const cell = document.createElement(header ? 'th' : 'td');
            if (header) cell.scope = 'col';
            if (delimiter.endsWith(':')) cell.style.textAlign = delimiter.startsWith(':') ? 'center' : 'right';
            else if (delimiter.startsWith(':')) cell.style.textAlign = 'left';
            appendMessageInline(cell, cells[index] ?? '');
            row.append(cell);
          });
          section.append(row);
        };
        appendRow(head, headings, true);
        table.append(head);
        let i = start + 2;
        // Require explicit pipe rows so adjacent prose is never consumed as table data.
        for (; i < lines.length && !blockStart(lines[i]); i++) {
          const cells = splitMessageTableRow(lines[i]);
          if (!cells?.length) break;
          appendRow(body, cells, false);
        }
        if (body.firstChild) table.append(body);
        scroller.append(table);
        parent.append(scroller);
        return i;
      }

      function renderMessageText(parent, content) {
        const lines = content.replace(/\r\n?/g, '\n').split('\n');
        const blockStart = line => /^(?:\x60{3,}|~{3,}|#{1,6}\s|\s*[-+*]\s|\s*\d+[.)]\s|>\s?)/.test(line);
        for (let i = 0; i < lines.length;) {
          const line = lines[i];
          if (!line.trim()) { i++; continue; }
          const fence = line.match(/^(\x60{3,}|~{3,})[^\n]*$/);
          if (fence) {
            const body = [];
            i++;
            while (i < lines.length) {
              const close = lines[i].match(/^(\x60{3,}|~{3,})\s*$/);
              if (close && close[1][0] === fence[1][0] && close[1].length >= fence[1].length) { i++; break; }
              body.push(lines[i++]);
            }
            const pre = document.createElement('pre');
            pre.tabIndex = 0;
            pre.setAttribute('aria-label', 'Code block');
            const code = document.createElement('code');
            code.textContent = body.join('\n');
            pre.append(code);
            parent.append(pre);
            continue;
          }
          const heading = line.match(/^(#{1,6})\s+(.+)$/);
          if (heading) {
            const node = document.createElement('h' + Math.min(4, Math.max(2, heading[1].length)));
            appendMessageInline(node, heading[2]);
            parent.append(node); i++; continue;
          }
          const listItem = line.match(/^\s*([-+*]|\d+[.)])\s+(.+)$/);
          if (listItem) {
            const ordered = /^\d/.test(listItem[1]);
            const list = document.createElement(ordered ? 'ol' : 'ul');
            if (ordered) list.start = Number.parseInt(listItem[1], 10);
            while (i < lines.length) {
              const item = lines[i].match(/^\s*([-+*]|\d+[.)])\s+(.+)$/);
              if (!item || /^\d/.test(item[1]) !== ordered) break;
              const li = document.createElement('li');
              appendMessageInline(li, item[2]);
              list.append(li); i++;
            }
            parent.append(list); continue;
          }
          if (!blockStart(line)) {
            const next = appendMessageTable(parent, lines, i, blockStart);
            if (next !== i) { i = next; continue; }
          }
          const quote = /^>\s?/.test(line);
          const body = [];
          do {
            body.push(quote ? lines[i].replace(/^>\s?/, '') : lines[i]);
            i++;
          } while (i < lines.length && lines[i].trim() && (quote ? /^>\s?/.test(lines[i]) : !blockStart(lines[i])));
          const node = document.createElement(quote ? 'blockquote' : 'p');
          appendMessageInline(node, body.join('\n'));
          parent.append(node);
        }
      }

      function replyAction(action, label, icon) {
        const button = runNode('button', undefined, 'reply-action ' + action);
        button.type = 'button';
        button.setAttribute('aria-label', label);
        // The SVG is a fixed glyph, never message content.
        button.innerHTML = '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">' + icon + '</svg>';
        const tooltip = runNode('span', label, 'reply-tooltip');
        tooltip.setAttribute('aria-hidden', 'true');
        button.append(tooltip);
        button.addEventListener('pointerenter', event => {
          if (event.pointerType === 'mouse') button.setAttribute('data-mouse-hover', '');
        });
        button.addEventListener('pointerleave', () => button.removeAttribute('data-mouse-hover'));
        return button;
      }
      function addReplyCopy(sender, content) {
        const label = 'Copy response';
        const copy = replyAction('copy-reply', label, '<g class="reply-copy-icon"><rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/></g><path class="reply-check" d="m5 12 4 4L19 6"/>');
        const tooltip = copy.querySelector('.reply-tooltip');
        const status = runNode('span', undefined, 'visually-hidden');
        status.setAttribute('role', 'status');
        let attempt = 0, timer;
        function reset() {
          copy.removeAttribute('data-copied');
          copy.removeAttribute('data-copy-failed');
          tooltip.textContent = label;
          status.textContent = '';
        }
        copy.addEventListener('click', async () => {
          const current = ++attempt;
          clearTimeout(timer);
          reset();
          let result, message;
          try {
            await navigator.clipboard.writeText(content);
            result = 'data-copied'; message = 'Response copied';
          } catch (_) {
            result = 'data-copy-failed'; message = 'Copy failed — try again';
          }
          if (current !== attempt || !copy.isConnected) return;
          copy.setAttribute(result, '');
          tooltip.textContent = status.textContent = message;
          timer = setTimeout(reset, 2000);
        });
        sender.append(copy, status);
      }
      function addMessage(role, content, {pending = false} = {}) {
        const bubble = document.createElement('article');
        bubble.className = 'message ' + role;
        const sender = document.createElement('div');
        sender.className = 'sender';
        sender.textContent = role === 'user' ? 'You' : 'Daemon';
        const text = document.createElement('div');
        text.className = 'message-text';
        if (role === 'assistant') renderMessageText(text, content);
        else text.textContent = content;
        bubble.append(sender, text);
        if (role === 'user') {
          const copy = runNode('button', 'Copy'); copy.type = 'button';
          const suggest = runNode('button', 'Suggest memories…'); suggest.type = 'button'; suggest.dataset.suggestMemory = '';
          const toggle = addMessageMenu(sender, [copy, suggest], () => { suggest.disabled = researchFlow || memorySuggestionBusy; });
          copy.addEventListener('click', async () => {
            try { await navigator.clipboard.writeText(content); if (messageMenuOrigin === toggle) closeMessageMenu(true); }
            catch (_) { copy.textContent = 'Copy failed — try again'; }
          });
          suggest.addEventListener('click', () => { closeMessageMenu(); openMemorySuggestions(content, toggle, bubble); });
        }
        if (role === 'assistant' && !pending) addReplyCopy(sender, content);
        messageList.appendChild(bubble);
        messageList.scrollTop = messageList.scrollHeight;
        return bubble;
      }

      function setConversationNotice(message = '') {
        notice.textContent = message;
        notice.hidden = !message;
      }

      function showError(message, action) {
        setConversationNotice(message);
        notice.replaceChildren(document.createTextNode(message));
        if (action === 'manage_usage') {
          const separator = document.createTextNode(' ');
          const link = document.createElement('a');
          link.href = 'https://chatgpt.com/settings/usage';
          link.target = '_blank';
          link.rel = 'noopener noreferrer';
          link.textContent = 'Manage usage';
          notice.append(separator, link);
        }
        notice.classList.add('error');
      }

      function updateConnectionControls() {
        const pending = connectionBusy || Boolean(connectionRefresh);
        for (const button of [connectButton, addAccountButton, disconnectButton]) button.disabled = pending || Boolean(deviceLogin);
        checkConnectionButton.disabled = pending;
        accountSelect.disabled = pending || Boolean(deviceLogin) || profileCount === 0 || (profileCount === 1 && Boolean(activeProfileID));
        connectionBadge.textContent = connectionRefresh ? 'Checking…' : deviceLogin ? 'Awaiting approval' : connectionStateLabel;
        if (deviceLogin) connectionBadge.className = 'connection-badge warning';
        checkConnectionButton.setAttribute('aria-busy', String(Boolean(connectionRefresh)));
        checkConnectionButton.setAttribute('aria-label', connectionRefresh ? 'Checking ChatGPT connection status' : connectionBadge.textContent + '. Refresh ChatGPT connection status');
      }

      function connectionFeedback(text, warning) {
        providerFeedback.textContent = text;
        providerFeedback.hidden = !text;
        providerFeedback.classList.toggle('warning', Boolean(warning));
        providerFeedback.classList.toggle('visually-hidden', !warning && text === 'Connected to ChatGPT with Codex.');
      }

      function refreshConnectionState() {
        if (connectionRefresh) return connectionRefresh;
        connectionRefresh = refreshConnectionData().finally(function () {
          connectionRefresh = null;
          updateConnectionControls();
          syncUsage();
        });
        updateConnectionControls();
        return connectionRefresh;
      }

      async function refreshConnectionData() {
        stopUsage();
        let connected = false;
        let oauthSelected = false;
        let planUsageEnabled = false;
        let statusAvailable = false;

        let profilesAvailable = false;
        selectedProfile = null;
        activeProfileID = '';
        profileCount = 0;
        pendingProfiles = [];
        try {
          const response = await fetch('/api/auth/status', { cache: 'no-store' });
          if (!response.ok) throw new Error('status');
          const status = await response.json();
          connected = Boolean(status.connected);
          oauthSelected = Boolean(status.oauth_selected);
          planUsageEnabled = Boolean(status.plan_usage_enabled);
          statusAvailable = true;
        } catch (_) {}

        try {
            const response = await fetch('/api/auth/profiles', { cache: 'no-store' });
            if (!response.ok) throw new Error('profiles');
            const result = await response.json();
            const profiles = Array.isArray(result.profiles) ? result.profiles : [];
            profilesAvailable = true;
            profileCount = profiles.length;
            activeProfileID = result.active_profile_id || '';
            pendingProfiles = profiles.filter(profile => profile && profile.id && profile.registration_pending);
            accountSelect.replaceChildren();
            const placeholder = document.createElement('option');
            placeholder.value = '';
            placeholder.textContent = 'Select active account…';
            accountSelect.appendChild(placeholder);
            for (const profile of profiles) {
              if (!profile || !profile.id) continue;
              const option = document.createElement('option');
              option.value = profile.id;
              option.dataset.registrationPending = profile.registration_pending ? 'true' : 'false';
              option.textContent = (profile.label || 'ChatGPT account') + (profile.email ? ' · ' + profile.email : '') + (profile.registration_pending ? ' · finish sign-in' : (profile.plan_usage_enabled ? ' · connected' : (profile.oauth_selected ? ' · sign-in required' : ' · disconnected')));
              accountSelect.appendChild(option);
              if (profile.id === activeProfileID) {
                selectedProfile = profile;
              }
            }
            accountSelect.value = result.active_profile_id || '';
            accountSelect.hidden = profiles.length === 0;

            addAccountButton.hidden = profiles.length === 0;
        } catch (_) {
          accountSelect.hidden = true;
          addAccountButton.hidden = true;
        }

        document.getElementById('account-select-label').hidden = accountSelect.hidden;
        connectionAvailable = statusAvailable && profilesAvailable;
        const pendingProfile = selectedProfile?.registration_pending || (!activeProfileID && pendingProfiles.length > 0);
        const ready = connectionAvailable && connected && planUsageEnabled;
        connectionStatus.hidden = ready;
        connectionStateLabel = !connectionAvailable ? 'Unavailable' : ready ? 'Connected' : pendingProfile ? 'Awaiting sign-in' : connected ? 'Permission required' : oauthSelected ? 'Sign-in required' : 'Not connected';
        connectionBadge.className = 'connection-badge' + (ready ? '' : (!connectionAvailable || pendingProfile || connected || oauthSelected) ? ' warning' : ' off');
        connectionStatus.textContent = !connectionAvailable
          ? 'Couldn’t check the ChatGPT connection. Select the status pill above to try again. Your saved accounts have not been removed.'
          : (connected && planUsageEnabled
            ? 'Active account: ' + (selectedProfile?.label || 'ChatGPT account') + '.'
            : (connected
              ? 'Review ChatGPT permissions to enable plan access.'
              : 'Connect your ChatGPT account to Agent with Codex.'));
        if (pendingProfile && connectionAvailable) connectionStatus.textContent = 'Select an incomplete account to finish sign-in.';
        connectButton.hidden = ready || !connectionAvailable;
        connectButton.textContent = pendingProfile ? 'Resume sign-in ↗' : connected ? 'Review ChatGPT permissions ↗' : oauthSelected ? 'Reconnect with ChatGPT ↗' : 'Continue with ChatGPT ↗';
        addAccountButton.hidden = profileCount === 0 || !connectionAvailable;
        disconnectButton.hidden = !oauthSelected || !selectedProfile || !connectionAvailable;
        const providerActions = document.getElementById('provider-actions');
        providerActions.hidden = [connectButton, addAccountButton, disconnectButton].every(button => button.hidden);

        try {
          const response = await fetch('/api/models', { cache: 'no-store' });
          const result = await response.json();
          if (!response.ok || !Array.isArray(result.models)) throw new Error('models');
          modelSelect.replaceChildren();
          for (const model of result.models) {
            if (!model || !model.id) continue;
            const option = document.createElement('option');
            option.value = model.id;
            option.textContent = model.name || model.id;
            modelSelect.appendChild(option);
          }
          if (!modelSelect.options.length) throw new Error('empty models');
          let preferredModel = '';
          try { preferredModel = localStorage.getItem(modelStorageKey) || ''; } catch (_) {}
          modelSelect.value = result.models.some(model => model.id === preferredModel)
            ? preferredModel
            : modelSelect.options[0].value;
          modelsAvailable = true;
        } catch (_) {
          modelSelect.replaceChildren(new Option('Models unavailable', ''));
          modelsAvailable = false;
          if (ready) {
            connectionStatus.hidden = false;
            connectionStatus.textContent = 'Connected to ChatGPT, but its model list could not be loaded.';
          }
        } finally { setInteractionState(); }
      }

      checkConnectionButton.addEventListener('click', async function () {
        if (connectionBusy || connectionRefresh) return;
        providerError.hidden = true;
        connectionFeedback('');
        await refreshConnectionState();
        if (connectionAvailable) connectionFeedback('Connection status refreshed.');
        else { providerError.textContent = 'Could not check the connection. Please try again. Your saved accounts have not been removed.'; providerError.hidden = false; }
      });

      function confirmConnectionChange(change) {
        if (connectionBusy || connectionRefresh) return;
        providerError.hidden = true;
        connectionFeedback('');
        connectionChange = change;
        connectionPassword.value = '';
        connectionConfirmError.hidden = true;
        connectionConfirmError.textContent = '';
        document.getElementById('disconnect-title').textContent = change.title;
        document.getElementById('disconnect-account').textContent = change.label;
        document.getElementById('disconnect-description').textContent = change.action === 'disconnect'
          ? 'Signs this account out of Codex for conversations and allowance. Your saved conversations and subscription are kept.'
          : 'Confirm with your Agent password, not your ChatGPT password.';
        const confirm = document.getElementById('confirm-disconnect');
        confirm.textContent = change.button;
        confirm.className = change.action === 'disconnect' ? 'reset danger' : 'send';
        connectionBusy = true;
        updateConnectionControls();
        disconnectDialog.showModal();
        if (change.action !== 'disconnect') connectionPassword.focus();
      }

      async function startChatGPTAuthorization(path, trigger) {
        if (connectionBusy || connectionRefresh || deviceLogin) return;
        const expectedActive = activeProfileID;
        const epoch = deviceEpoch;
        providerError.hidden = true;
        connectionFeedback('Opening ChatGPT sign-in…');
        connectionBusy = true;
        updateConnectionControls();
        const controller = new AbortController(); authorizationController = controller;
        const timeout = setTimeout(() => controller.abort(), 20000);
        try {
          const response = await fetch(path, {
            method: 'POST', headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
            body: JSON.stringify({ expected_active_profile_id: expectedActive }), signal: controller.signal
          });
          let result = {};
          if ((response.headers.get('content-type') || '').includes('application/json')) result = await response.json();
          if (authorizationController !== controller || epoch !== deviceEpoch || expectedActive !== activeProfileID || chatApp.hidden) return;
          if (!response.ok) throw new Error(result.error || 'ChatGPT sign-in could not be started. Please try again.');
          if (result.connected === true && typeof result.profile_id === 'string' && result.profile_id) {
            await refreshConnectionState();
            connectionFeedback('Connected to ChatGPT with Codex.');
          } else beginDeviceLogin(result);
        } catch (failure) {
          if (authorizationController !== controller || epoch !== deviceEpoch || chatApp.hidden) return;
          connectionFeedback('');
          providerError.textContent = failure.name === 'AbortError' ? 'ChatGPT sign-in timed out. Refresh the connection before trying again.' : failure.message || 'ChatGPT sign-in could not be started. Please try again.';
          providerError.hidden = false;
          await refreshConnectionState();
        } finally {
          clearTimeout(timeout);
          if (authorizationController === controller && !chatApp.hidden) {
            authorizationController = null;
            connectionBusy = false;
            updateConnectionControls();
            if (!settingsPanel.hidden) {
              const target = [trigger, connectButton, checkConnectionButton].find(control => control && !control.disabled && control.getClientRects().length);
              if (target) target.focus();
            }
          }
        }
      }

      connectButton.addEventListener('click', function () {
        if (connectionBusy || connectionRefresh || deviceLogin) return;
        if (!activeProfileID && pendingProfiles.length > 1) {
          providerError.textContent = 'Select the incomplete ChatGPT account above to resume its sign-in.';
          providerError.hidden = false;
          accountSelect.focus();
          return;
        }
        void startChatGPTAuthorization('/auth/start', connectButton);
      });

      addAccountButton.addEventListener('click', function () {
        if (connectionBusy || connectionRefresh || deviceLogin) return;
        void startChatGPTAuthorization('/auth/start?mode=add', addAccountButton);
      });

      accountSelect.addEventListener('change', function () {
        if (connectionBusy || connectionRefresh || deviceLogin) return;
        const profileID = accountSelect.value;
        const option = accountSelect.selectedOptions[0];
        accountSelect.value = activeProfileID;
        if (!profileID || profileID === activeProfileID) return;
        if (option?.dataset.registrationPending === 'true') {
          void startChatGPTAuthorization('/auth/start?mode=retry&profile_id=' + encodeURIComponent(profileID), accountSelect);
          return;
        }
        confirmConnectionChange({ action: 'switch', profileID: profileID, title: 'Switch ChatGPT account?',
          label: option.textContent, button: 'Switch account', trigger: accountSelect });
      });

      disconnectButton.addEventListener('click', function () {
        if (connectionBusy || connectionRefresh || deviceLogin || !selectedProfile) return;
        confirmConnectionChange({ action: 'disconnect', profileID: selectedProfile.id, title: 'Disconnect ChatGPT?',
          label: 'Disconnect ' + (selectedProfile.label || 'ChatGPT account') + (selectedProfile.email ? ' · ' + selectedProfile.email : '') + ' from Agent?',
          button: 'Disconnect account', trigger: disconnectButton });
      });
      document.getElementById('cancel-disconnect').addEventListener('click', function () { if (!connectionSubmitting) disconnectDialog.close(); });
      disconnectDialog.addEventListener('cancel', function (event) { if (connectionSubmitting) event.preventDefault(); });
      disconnectDialog.addEventListener('close', function () {
        const trigger = connectionChange?.trigger;
        connectionChange = null;
        connectionPassword.value = '';
        connectionConfirmError.textContent = '';
        connectionConfirmError.hidden = true;
        accountSelect.value = activeProfileID;
        connectionBusy = false;
        updateConnectionControls();
        if (!settingsPanel.hidden && trigger && !trigger.hidden) trigger.focus();
      });
      connectionConfirmForm.addEventListener('submit', async function (event) {
        event.preventDefault();
        if (!disconnectDialog.open || !connectionChange || connectionSubmitting) return;
        const change = connectionChange;
        connectionSubmitting = true;
        connectionConfirmError.hidden = true;
        const controls = Array.from(connectionConfirmForm.elements);
        const payload = { password: connectionPassword.value };
        connectionPassword.value = '';
        payload.profile_id = change.profileID;
        controls.forEach(control => { control.disabled = true; });
        connectionConfirmForm.setAttribute('aria-busy', 'true');
        const confirm = document.getElementById('confirm-disconnect');
        confirm.textContent = 'Confirming…';
        try {
          const response = await fetch(change.action === 'switch' ? '/api/auth/profiles/active' : '/api/auth/disconnect', {
            method: 'POST', headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
            body: JSON.stringify(payload)
          });
          let result = {};
          if ((response.headers.get('content-type') || '').includes('application/json')) result = await response.json();
          if (!response.ok) {
            const failure = new Error(result.error || (response.status === 409 ? 'The active ChatGPT account changed. Review the account and try again.' : change.action === 'disconnect' ? 'The ChatGPT connection could not be removed. Please try again.' : 'Your ChatGPT connection could not be changed. Please try again.'));
            failure.passwordConfirmation = response.status === 401 || response.status === 429;
            throw failure;
          }

          disconnectDialog.close();
          await refreshConnectionState();
          if (change.action === 'switch') connectionFeedback('Active ChatGPT account changed.');
          else connectionFeedback(result.remote_revocation_confirmed
            ? 'Disconnected from ChatGPT on this host.'
            : 'Tokens were cleared here, but remote revocation was not confirmed. Revoke this app in ChatGPT settings.', !result.remote_revocation_confirmed);
        } catch (failure) {
          if (failure.passwordConfirmation) {
            connectionConfirmError.textContent = failure.message;
            connectionConfirmError.hidden = false;
          } else {
            disconnectDialog.close();
            providerError.textContent = failure.message || 'The ChatGPT connection could not be changed. Please try again.';
            providerError.hidden = false;
            await refreshConnectionState();
          }
        } finally {
          payload.password = '';
          connectionPassword.value = '';
          connectionSubmitting = false;
          controls.forEach(control => { control.disabled = false; });
          connectionConfirmForm.setAttribute('aria-busy', 'false');
          confirm.textContent = change.button;
          connectionBusy = disconnectDialog.open;
          updateConnectionControls();
          if (disconnectDialog.open) connectionPassword.focus();
          else if (!settingsPanel.hidden) {
            const target = [change.trigger, connectButton, checkConnectionButton].find(control => control && !control.disabled && control.getClientRects().length);
            if (target) target.focus();
          }
        }
      });

      modelSelect.addEventListener('change', function () {
        try { localStorage.setItem(modelStorageKey, modelSelect.value); } catch (_) {}
      });

      void requireSignIn();
      window.addEventListener('pageshow', function (event) {
        // Restore connection state, never revive an obsolete startup request.
        if (event.persisted && !disconnectDialog.open) {
          authorizationController?.abort(); authorizationController = null;
          connectionBusy = false;
          void requireSignIn();
        }
      });

      const researchEl = id => document.getElementById('research-' + id);
      const researchConsent = researchEl('consent');
      const researchConsentHome = researchConsent.parentElement;
      const researchApprove = researchEl('approve'), researchCancel = researchEl('cancel');
      const researchScopeToggle = researchEl('scope-toggle'), researchOptions = researchEl('scope-options');
      const researchChoices = Array.from(researchOptions.querySelectorAll('button'));
      const researchSplit = researchEl('split'), researchFeedback = researchEl('feedback');
      const researchScope = researchEl('scope'), researchStop = researchEl('stop');
      const researchControlFeedback = researchEl('control-feedback');
      let activeResearch = null;
      let researchChoice = researchChoices[0];

      async function researchAPI(path, payload, signal) {
        const controller = new AbortController();
        const timer = setTimeout(() => controller.abort(), 10000);
        try {
          const response = await fetch(path, {method:payload === undefined ? 'GET' : 'POST', cache:'no-store',
            signal:signal ? AbortSignal.any([signal, controller.signal]) : controller.signal,
            headers:{'Content-Type':'application/json'}, body:payload === undefined ? undefined : JSON.stringify(payload)});
          const result = await response.json();
          if (!response.ok) throw new Error(result.error || 'Research permission request failed.');
          return result;
        } catch (error) {
          if (controller.signal.aborted) throw new Error('Research permission request timed out.');
          throw error;
        } finally { clearTimeout(timer); }
      }

      function chooseResearchScope(option) {
        researchChoice = option;
        for (const choice of researchChoices) choice.setAttribute('aria-pressed', String(choice === option));
        researchApprove.textContent = option.textContent;
      }
      function showResearchOptions(open) {
        if (researchOptions.hidden === !open) return;
        researchOptions.hidden = !open;
        researchScopeToggle.setAttribute('aria-expanded', String(open));
        if (open) {
          researchOptions.scrollIntoView({block:'nearest'});
          researchChoice.focus();
        }
      }
      researchScopeToggle.addEventListener('click', () => showResearchOptions(researchOptions.hidden));
      for (const option of researchChoices) option.addEventListener('click', () => {
        chooseResearchScope(option); researchApprove.focus(); showResearchOptions(false);
      });
      researchSplit.addEventListener('keydown', event => {
        if (researchOptions.hidden) {
          if (event.target === researchScopeToggle && event.key === 'ArrowDown') { event.preventDefault(); showResearchOptions(true); }
          return;
        }
        if (event.key === 'Escape') { event.preventDefault(); researchScopeToggle.focus(); showResearchOptions(false); return; }
        const index = researchChoices.indexOf(document.activeElement);
        if (index < 0) return;
        const count = researchChoices.length;
        const next = {ArrowDown:(index + 1) % count, ArrowUp:(index - 1 + count) % count, Home:0, End:count - 1}[event.key];
        if (next !== undefined) { event.preventDefault(); researchChoices[next].focus(); }
      });
      researchSplit.addEventListener('focusout', event => { if (!researchSplit.contains(event.relatedTarget)) showResearchOptions(false); });
      document.addEventListener('pointerdown', event => { if (!researchSplit.contains(event.target)) showResearchOptions(false); });

      function updateResearchControls(state) {
        const stopping = !!state.controlPromise;
        researchStop.disabled = researchCancel.disabled = state.finished || stopping;
        researchApprove.disabled = researchScopeToggle.disabled = state.finished || stopping || state.approving || !state.pending || state.attempted.has(state.pending.id);
      }
      function showPendingSearch(state, pending) {
        if (state.pending?.id === pending?.id) return;
        state.pending = pending;
        const hadFocus = researchConsent.contains(document.activeElement);
        showResearchOptions(false);
        researchFeedback.textContent = '';
        researchEl('query').textContent = pending?.query || '';
        researchConsent.hidden = !pending;
        state.thinking.querySelector('.message-text').hidden = !!pending;
        updateResearchControls(state);
        if (pending) {
          chooseResearchScope(researchChoices[0]);
          messageList.scrollTop = messageList.scrollHeight;
          if (runPanel.hidden) researchEl('consent-title').focus({preventScroll:true});
        } else if (hadFocus && !researchStop.disabled) researchStop.focus();
      }
      async function pollResearch(state) {
        const revision = state.pollRevision;
        try {
          const {task} = await researchAPI(state.path, undefined, state.controller.signal);
          if (activeResearch !== state || state.finished || state.controlPromise || state.approving || state.pollRevision !== revision || task?.id !== state.id) return;
          const pending = task.pending_search;
          showPendingSearch(state, pending && typeof pending.id === 'string' && pending.id && typeof pending.query === 'string' ? pending : null);
        } catch (_) {
          // Read failures never make or retry a grant.
        } finally {
          if (activeResearch === state && !state.finished) state.timer = setTimeout(() => void pollResearch(state), 400);
        }
      }
      researchApprove.addEventListener('click', async () => {
        const state = activeResearch;
        if (!state?.pending || researchApprove.disabled) return;
        const pending = state.pending;
        const scope = researchChoice.dataset.scope;
        state.attempted.add(pending.id);
        state.approving = true;
        showResearchOptions(false);
        researchFeedback.textContent = 'Confirming permission…';
        if (researchConsent.contains(document.activeElement)) researchCancel.focus();
        updateResearchControls(state);
        try {
          const {task} = await researchAPI(state.path + '/search', {id:pending.id, scope});
          if (task?.id !== state.id) throw new Error('Approval was not confirmed.');
          if (activeResearch === state && !state.finished && !state.controlPromise && state.pending === pending) showPendingSearch(state, null);
        } catch (error) {
          if (activeResearch === state && !state.finished && !state.controlPromise && state.pending === pending) {
            researchFeedback.textContent = error.message + ' Agent will check the current request. You can cancel the response.';
            if (runPanel.hidden) researchCancel.focus();
          }
        } finally {
          // Discard any GET snapshot taken before this decision settled.
          state.pollRevision++;
          state.approving = false;
          if (activeResearch === state) updateResearchControls(state);
        }
      });

      function requestEndResearch() {
        const state = activeResearch;
        if (!state || state.finished || state.controlPromise) return;
        const feedback = state.pending ? researchFeedback : researchControlFeedback;
        const stopButton = state.pending ? researchCancel : researchStop;
        const restoreFocus = document.activeElement === stopButton;
        showResearchOptions(false);
        feedback.textContent = 'Stopping response…';
        state.controlPromise = (async () => {
          try {
            const {task} = await researchAPI(state.path + '/stop', {});
            if (activeResearch !== state) return;
            if (task?.id !== state.id || task.status !== 'cancelled') throw new Error('The server did not confirm cancellation.');
            state.terminal = 'Response canceled.';
            state.controller.abort();
          } catch (error) {
            if (activeResearch !== state) return;
            feedback.textContent = error.message + ' The response may still be running.';
          } finally {
            state.pollRevision++;
            state.controlPromise = null;
            if (activeResearch === state) {
              updateResearchControls(state);
              if (restoreFocus && !state.terminal && runPanel.hidden && document.activeElement === document.body) stopButton.focus();
            }
          }
        })();
        updateResearchControls(state);
      }
      researchStop.addEventListener('click', requestEndResearch);
      researchCancel.addEventListener('click', requestEndResearch);

      function finishResearchExecution(state) {
        if (state.finished) return;
        state.finished = true;
        clearTimeout(state.timer);
        state.controller.abort();
        showPendingSearch(state, null);
        researchConsentHome.insertBefore(researchConsent, form);
        researchScope.hidden = true;
        delete researchScope.dataset.taskId;
        activeResearch = null;
      }

      form.addEventListener('submit', async function (event) {
        event.preventDefault();
        const content = input.value.trim();
        if (!content || busy || loadingConversation) return;
        const version = conversationVersion;
        const runID = newRunID();
        const requestMessages = conversation.slice(-39).concat([{ role: 'user', content: content }]);
        const request = Object.freeze({ messages: Object.freeze(requestMessages.map(message => Object.freeze(Object.assign({}, message)))), model: modelSelect.value, conversation_id: conversationId, run_id: runID, omitted_messages: omittedConversationMessages + Math.max(0, conversation.length - 39) });
        let researchTaskID = '';
        const releaseResearchLock = () => {
          researchFlow = false;
          input.disabled = false;
        };
        researchFlow = true;
        closeMemorySuggestions(false);
        busy = true;
        input.disabled = true;
        setInteractionState();
        setConversationNotice('Preparing response…');
        notice.classList.remove('error');
        try {
          const {task} = await researchAPI('/api/research/tasks?mode=auto', request);
          if (task !== null) {
            if (typeof task?.id !== 'string' || !task.id || task.status !== 'approved' || task.scope !== 'public_web_search' || task.search_available !== true) {
              throw new Error('Web search could not be prepared.');
            }
            researchTaskID = task.id;
          }
        } catch (error) {
          showError(error.message || 'The response could not be prepared.');
          releaseResearchLock();
          busy = false;
          setInteractionState();
          input.focus();
          return;
        }
        if (!researchTaskID) releaseResearchLock();

        const welcome = document.getElementById('welcome');
        if (welcome) welcome.remove();
        addMessage('user', content);
        const thinking = addMessage('assistant', 'Thinking…', {pending:true});
        pendingRuns.add(runID);
        attachRun(thinking, runID);
        input.value = '';
        setInteractionState();
        setConversationNotice('Waiting for the model…');
        notice.classList.remove('error');
        const researchExecution = researchTaskID ? {
          id:researchTaskID, path:'/api/research/tasks/' + encodeURIComponent(researchTaskID), thinking,
          controller:new AbortController(), terminal:'', pending:null, attempted:new Set(), finished:false, pollRevision:0
        } : null;
        if (researchExecution) {
          activeResearch = researchExecution;
          thinking.querySelector('.message-text').after(researchConsent);
          researchScope.dataset.taskId = researchExecution.id;
          researchScope.hidden = false;
          researchControlFeedback.textContent = '';
          updateResearchControls(researchExecution);
        }

        try {
          const responsePromise = fetch('/api/chat', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            signal: researchExecution?.controller.signal,
            body: JSON.stringify(researchTaskID ? Object.assign({}, request, { research_task_id: researchTaskID }) : request)
          });
          if (researchExecution) void pollResearch(researchExecution);
          const response = await responsePromise;
          const result = await response.json();
          if (researchExecution?.controlPromise) await researchExecution.controlPromise;
          if (researchExecution) finishResearchExecution(researchExecution);
          if (researchExecution?.terminal) throw new Error(researchExecution.terminal);
          if (version !== conversationVersion) return;
          if (!response.ok) {
            const requestError = new Error(result.error || 'The request failed.');
            requestError.action = result.action;
            throw requestError;
          }
          thinking.remove();
          conversationId = result.conversation_id || conversationId;
          attachRun(addMessage('assistant', result.reply), result.run_id || runID);
          conversation.push({ role: 'user', content: content }, { role: 'assistant', content: result.reply });
          if (conversation.length > 40) omittedConversationMessages += conversation.splice(0, conversation.length - 40).length;
          setConversationNotice(conversationId ? '' : 'Reply received. This conversation has not been saved.');
          await refreshConversations();
        } catch (error) {
          if (researchExecution?.controlPromise) await researchExecution.controlPromise;
          if (researchExecution) finishResearchExecution(researchExecution);
          if (version !== conversationVersion) return;
          thinking.remove();
          if (researchExecution?.terminal) {
            attachRun(addMessage('assistant', researchExecution.terminal), runID);
            setConversationNotice(researchExecution.terminal + ' Previous outbound requests cannot be undone.');
          } else {
            attachRun(addMessage('assistant', 'I could not complete that request.'), runID);
            showError(error.message || 'Check the model provider settings and try again.', error.action);
            if (error.action === 'reauthorize') await refreshConnectionState();
          }
        } finally {
          pendingRuns.delete(runID);
          if (inspectedRun === runID) { clearTimeout(runTimer); if (runController) { stopRunPolling(); } void readRun(); }
          if (researchExecution) releaseResearchLock();
          busy = false;
          setInteractionState();
          if (settingsPanel.hidden && runPanel.hidden) input.focus();
        }
      });

      input.addEventListener('keydown', function (event) {
        if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) {
          event.preventDefault();
          form.requestSubmit();
        }
      });

      document.getElementById('new-chat').addEventListener('click', function () {
        if (busy || loadingConversation) return;
        showSettings(false);
        conversationVersion++;
        closeRunInspector(false);
        omittedConversationMessages = 0;
        conversation.length = 0;
        conversationId = '';
        setConversationSearch(false);
        renderConversations();
        setSidebar(false, false);
        input.value = '';
        closeMessageMenu();
        messageList.replaceChildren();
        const welcome = document.createElement('div');
        welcome.className = 'welcome';
        welcome.id = 'welcome';
        const title = document.createElement('h1');
        title.textContent = 'What can I help with?';
        const prompt = document.createElement('p');
        prompt.textContent = 'Ask a question to start a conversation.';
        welcome.append(title, prompt);
        messageList.appendChild(welcome);
        setConversationNotice('Messages are saved to your account after each reply.');
        notice.classList.remove('error');
        input.focus();
      });
    })();
  </script>
</body>
</html>`
