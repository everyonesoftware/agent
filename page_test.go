package main

import (
	"strings"
	"testing"
)

func TestDaemonBranding(t *testing.T) {
	for _, required := range []string{
		`<title>Daemon</title>`, `placeholder="Message Daemon"`,
		`New to Daemon?`, `Create your personal Daemon account.`,
		`sender.textContent = role === 'user' ? 'You' : 'Daemon'`,
		`id="daemon-themes"`, `id="appearance-title"`,
	} {
		if !strings.Contains(homePage, required) {
			t.Errorf("Daemon branding is missing %s", required)
		}
	}
	if strings.Contains(homePage, "EveryoneAgent") {
		t.Error("page still contains the old display name")
	}
	if count := strings.Count(homePage, `<span class="mark" aria-hidden="true"></span>Daemon`); count != 3 {
		t.Errorf("loading, login and sidebar must all use the Daemon lockup; got %d", count)
	}
	for _, required := range []string{`url('/icons/agent.svg')`, `<link rel="icon" type="image/svg+xml" href="/icons/agent.svg">`} {
		if !strings.Contains(homePage, required) {
			t.Errorf("default Daemon artwork is missing %s", required)
		}
	}
	for _, removed := range []string{`>e1</span>`, `content: 'e1'`} {
		if strings.Contains(homePage, removed) {
			t.Errorf("page still contains retired e1 artwork: %s", removed)
		}
	}
	if siwcAgentName != "Daemon" {
		t.Errorf("new ChatGPT registrations should display Daemon, got %q", siwcAgentName)
	}
	// A visual rebrand must not invalidate sessions or saved model preferences.
	if authCookieName != "everyoneagent_session" {
		t.Error("existing session cookie name must be preserved")
	}
	if !strings.Contains(homePage, "'everyoneagent.model.' + user.id") {
		t.Error("existing per-user model preference key must be preserved")
	}
}

func TestHomePageUsesFocusWorkspace(t *testing.T) {
	for _, required := range []string{
		`content="dark"`, `id="session-sidebar"`, `id="conversation-list"`,
		`id="conversation-search"`, `id="current-username"`, `id="account-menu"`,
		`id="account-menu-toggle"`, `id="sidebar-toggle"`, `id="sidebar-backdrop"`,
		`id="settings-title"`, `id="chat-thread"`, `var(--background)`, `var(--surface)`, `var(--accent)`,
	} {
		if !strings.Contains(homePage, required) {
			t.Errorf("Focus workspace is missing %s", required)
		}
	}
	if strings.Contains(homePage, `id="conversation-select"`) {
		t.Error("saved conversations should be sidebar buttons, not a dropdown")
	}
	for _, removed := range []string{`id="conversation-title"`, `id="conversation-save-status"`} {
		if strings.Contains(homePage, removed) {
			t.Errorf("Focus workspace still includes redundant conversation header content: %s", removed)
		}
	}
}

func TestHomePageUsesQuietEntryAuthentication(t *testing.T) {
	for _, required := range []string{
		`Welcome back.`, `id="auth-intro"`, `id="toggle-password"`,
		`id="password-hint"`, `autocomplete="username"`, `autocomplete="current-password"`,
	} {
		if !strings.Contains(homePage, required) {
			t.Errorf("Quiet entry authentication is missing %s", required)
		}
	}
	for _, preserved := range []string{
		`id="account-form"`, `id="username-input"`, `id="password-input"`,
		`id="auth-error"`, `id="toggle-account-mode"`, `id="connect-chatgpt"`,
		`id="account-select"`, `id="model-select"`, `id="logout-button"`,
	} {
		if !strings.Contains(homePage, preserved) {
			t.Errorf("existing authentication or provider control missing: %s", preserved)
		}
	}
}

func TestLoginPageOmitsSupplementaryCopy(t *testing.T) {
	for _, removed := range []string{
		`Your personal conversation space`,
		`Connect your ChatGPT account after signing in.`,
		`Agent · Your own space`,
	} {
		if strings.Contains(homePage, removed) {
			t.Errorf("login page still contains %q", removed)
		}
	}
}
