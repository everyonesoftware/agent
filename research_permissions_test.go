package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSearchPermissionScopes(t *testing.T) {
	var searches, fetches atomic.Int32
	searchStarted := make(chan struct{}, 1)
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []chatMessage
			Tools    json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		if strings.Contains(string(body.Tools), "web_fetch") {
			t.Error("search mode exposed retrieval")
		}
		count := 0
		for _, msg := range body.Messages {
			if msg.Role == "tool" {
				count++
			}
		}
		prompt := body.Messages[1].Content
		if prompt == "context to keep" {
			instructions := body.Messages[0].Content
			if !strings.Contains(instructions, "use an available tool that can verify them before answering") || strings.Contains(instructions, "web_search") {
				t.Error("core instructions must require verification without naming a specific tool")
			}
			var tools []struct {
				Function struct{ Name, Description string }
			}
			if err := json.Unmarshal(body.Tools, &tools); err != nil || len(tools) != 1 || tools[0].Function.Name != "web_search" {
				t.Errorf("expected only the search tool: %s", body.Tools)
			} else {
				for _, guidance := range []string{"explicitly asks you to search the web", "current public facts", "before answering", "Agent checks permission", "Never include private information"} {
					if !strings.Contains(tools[0].Function.Description, guidance) {
						t.Errorf("search tool description lacks %q", guidance)
					}
				}
			}
			if len(body.Messages) != 4 || body.Messages[2].Role != "assistant" || body.Messages[3].Content != "answer without search" || !strings.Contains(string(body.Tools), `"web_search"`) {
				t.Errorf("ordinary context or search tool missing: %+v", body.Messages)
			}
			fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"Fixture reply"}}]}`)
			return
		}
		if count == 0 || (count == 1 && prompt == "twice") {
			name, args := "web_search", fmt.Sprintf(`{"query":"query %d"}`, count+1)
			if prompt == "fetch" {
				name, args = "web_fetch", `{"url":"https://example.com/"}`
			}
			if prompt == "other" {
				name, args = "memory_save", `{"text":"not allowed"}`
			}
			if prompt == "blocked" {
				args = `{"query":"blocked query"}`
			}
			fmt.Fprintf(w, `{"choices":[{"message":{"role":"assistant","tool_calls":[{"id":"call_%d","type":"function","function":{"name":%q,"arguments":%q}}]}}]}`, count, name, args)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"Fixture reply"}}]}`)
	}))
	defer model.Close()
	web := &researchFixtureWeb{searchFn: func(ctx context.Context, query string) (string, error) {
		if query == "blocked query" {
			searchStarted <- struct{}{}
			<-ctx.Done()
			return "", ctx.Err()
		}
		if query != "query 1" && query != "query 2" {
			t.Errorf("sent a different query: %q", query)
		}
		searches.Add(1)
		return `{"results":[]}`, nil
	}, fetchFn: func(_ context.Context, _ string) (string, error) { fetches.Add(1); return `{"text":"unexpected"}`, nil }}
	provider := &openAICompatibleProvider{baseURL: model.URL, model: "fixture", client: model.Client()}
	h, c, service := researchHarness(t, provider, web)
	autoPath := "/api/research/tasks?mode=auto"
	memory := researchRequest(h, c, "POST", autoPath, `{"messages":[{"role":"user","content":"/remember a preference"}]}`)
	if memory.Code != 200 || strings.TrimSpace(memory.Body.String()) != `{"task":null}` {
		t.Fatal("explicit memory must bypass search setup", memory.Code, memory.Body)
	}
	type task struct {
		ID, Status, Scope string
		Pending           *struct{ ID, Query string } `json:"pending_search"`
	}
	readTask := func(w *httptest.ResponseRecorder, code int) task {
		t.Helper()
		var result struct{ Task task }
		if w.Code != code || json.Unmarshal(w.Body.Bytes(), &result) != nil {
			t.Fatalf("task: %d %s", w.Code, w.Body)
		}
		return result.Task
	}
	start := func(prompt, conversation string) (string, <-chan *httptest.ResponseRecorder) {
		t.Helper()
		payload := fmt.Sprintf(`{"messages":[{"role":"user","content":%q}],"conversation_id":%q}`, prompt, conversation)
		v := readTask(researchRequest(h, c, "POST", autoPath, payload), 201)
		if v.Scope != "public_web_search" || v.Status != "approved" {
			t.Fatalf("not a search-only task: %+v", v)
		}
		ch := make(chan *httptest.ResponseRecorder, 1)
		handler, cookie := h, c
		go func() { ch <- researchRequest(handler, cookie, "POST", "/api/chat", researchWithTask(payload, v.ID)) }()
		return "/api/research/tasks/" + v.ID, ch
	}
	pending := func(path, query string) string {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			v := readTask(researchRequest(h, c, "GET", path, ""), 200)
			if v.Pending != nil && v.Pending.Query == query {
				return v.Pending.ID
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("missing approval for %q", query)
		return ""
	}
	decide := func(path, id, scope string, code int) {
		t.Helper()
		readTask(researchRequest(h, c, "POST", path+"/search", fmt.Sprintf(`{"id":%q,"scope":%q}`, id, scope)), code)
	}
	finish := func(ch <-chan *httptest.ResponseRecorder, code int, expectedStages ...string) string {
		t.Helper()
		select {
		case w := <-ch:
			var v struct {
				Conversation string `json:"conversation_id"`
				RunID        string `json:"run_id"`
			}
			if w.Code != code || json.Unmarshal(w.Body.Bytes(), &v) != nil {
				t.Fatalf("chat: %d %s", w.Code, w.Body)
			}
			if len(expectedStages) > 0 {
				trace := researchRequest(h, c, "GET", "/api/runs/"+v.RunID, "")
				var data struct{ Run Run }
				if trace.Code != 200 || json.Unmarshal(trace.Body.Bytes(), &data) != nil {
					t.Fatalf("trace: %d %s", trace.Code, trace.Body)
				}
				var stages []string
				for _, timing := range data.Run.Timings {
					if timing.Stage == "search_permission" || timing.Stage == "web_search" {
						stages = append(stages, timing.Stage)
					}
				}
				if strings.Join(stages, ",") != strings.Join(expectedStages, ",") {
					t.Fatalf("search stages = %v, want %v", stages, expectedStages)
				}
			}
			return v.Conversation
		case <-time.After(3 * time.Second):
			t.Fatal("chat did not finish")
			return ""
		}
	}
	grants := func() []struct {
		ID, Scope    string
		Conversation string `json:"conversation_id"`
	} {
		t.Helper()
		w := researchRequest(h, c, "GET", "/api/research/permissions", "")
		var v struct {
			Grants []struct {
				ID, Scope    string
				Conversation string `json:"conversation_id"`
			}
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Grants == nil {
			t.Fatalf("grants: %d %s", w.Code, w.Body)
		}
		return v.Grants
	}
	ordinary := `{"messages":[{"role":"user","content":"context to keep"},{"role":"assistant","content":"earlier reply"},{"role":"user","content":"answer without search"}]}`
	ordinaryTask := readTask(researchRequest(h, c, "POST", autoPath, ordinary), 201)
	ordinaryReply := make(chan *httptest.ResponseRecorder, 1)
	ordinaryReply <- researchRequest(h, c, "POST", "/api/chat", researchWithTask(ordinary, ordinaryTask.ID))
	finish(ordinaryReply, 200)
	if searches.Load() != 0 || fetches.Load() != 0 {
		t.Fatal("ordinary answer triggered tools")
	}
	path, ch := start("twice", "")
	id := pending(path, "query 1")
	other := researchRequest(h, nil, "POST", "/api/auth/register", `{"username":"other-search-fixture","password":"correct-horse-battery"}`)
	if other.Code != 201 {
		t.Fatal(other.Code, other.Body)
	}
	otherCookie := other.Result().Cookies()[0]
	readTask(researchRequest(h, otherCookie, "GET", path, ""), 404)
	readTask(researchRequest(h, otherCookie, "POST", path+"/search", fmt.Sprintf(`{"id":%q,"scope":"always"}`, id)), 404)
	crossSite := httptest.NewRequest("POST", path+"/search", strings.NewReader(fmt.Sprintf(`{"id":%q,"scope":"always"}`, id)))
	crossSite.Header.Set("Sec-Fetch-Site", "cross-site")
	crossSite.AddCookie(c)
	rejected := httptest.NewRecorder()
	h.ServeHTTP(rejected, crossSite)
	readTask(rejected, 403)
	if searches.Load() != 0 {
		t.Fatal("search before approval")
	}
	decide(path, "unrelated", "always", 409)
	decide(path, id, "once", 200)
	second := pending(path, "query 2")
	if second == id || searches.Load() != 1 || len(grants()) != 0 {
		t.Fatal("once granted more than the exact call")
	}
	decide(path, id, "always", 409)
	decide(path, second, "session", 200)
	conversation := finish(ch, 200, "search_permission", "web_search", "search_permission", "web_search")
	list := grants()
	if len(list) != 1 || list[0].Scope != "session" || list[0].Conversation != conversation || conversation == "" {
		t.Fatalf("session grant not attached to saved conversation: %+v", list)
	}
	_, ch = start("twice", conversation)
	finish(ch, 200, "web_search", "web_search")
	path, ch = start("once", "")
	id = pending(path, "query 1")
	readTask(researchRequest(h, c, "POST", path+"/stop", `{}`), 200)
	finish(ch, 409)
	if searches.Load() != 4 {
		t.Fatalf("unexpected outbound searches after Cancel: %d", searches.Load())
	}
	decide(path, id, "always", 409)
	path, ch = start("once", "")
	id = pending(path, "query 1")
	decide(path, id, "always", 200)
	finish(ch, 200)
	// Reopen the SQLite database with an empty task service; only saved grants
	// may be present in the next server instance.
	accounts, err := newAccountStore(filepath.Join(service.accounts.dataDir, "research.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { accounts.db.Close() })
	reopened := newResearchService(web)
	mux := http.NewServeMux()
	reopened.register(mux, accounts)
	mux.Handle("POST /api/chat", accounts.middleware(chatHandlerWithResearch(provider, accounts, reopened)))
	mux.Handle("DELETE /api/conversations/{id}", accounts.middleware(http.HandlerFunc(accounts.deleteConversation)))
	h = mux
	readTask(researchRequest(h, c, "GET", path, ""), 404)
	_, ch = start("once", "")
	finish(ch, 200)
	_, ch = start("fetch", "")
	finish(ch, 403)
	_, ch = start("other", "")
	finish(ch, 403)
	if fetches.Load() != 0 {
		t.Fatal("grant authorized page retrieval")
	}
	list = grants()
	if len(list) != 2 || list[0].Scope != "always" {
		t.Fatalf("grants not listed: %+v", list)
	}
	if w := researchRequest(h, otherCookie, "POST", "/api/research/permissions/revoke", fmt.Sprintf(`{"id":%q}`, list[0].ID)); w.Code != 200 || !strings.Contains(w.Body.String(), `"grants":[]`) || len(grants()) != 2 {
		t.Fatalf("foreign revoke changed or exposed grants: %d %s", w.Code, w.Body)
	}
	ownerCookie := c
	c = otherCookie
	path, ch = start("once", "")
	pending(path, "query 1")
	readTask(researchRequest(h, c, "POST", path+"/stop", `{}`), 200)
	finish(ch, 409)
	c = ownerCookie
	_, ch = start("blocked", "")
	select {
	case <-searchStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("account grant did not dispatch a search")
	}
	for _, g := range list {
		w := researchRequest(h, c, "POST", "/api/research/permissions/revoke", fmt.Sprintf(`{"id":%q}`, g.ID))
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
	}
	finish(ch, 409)
	if len(grants()) != 0 {
		t.Fatal("revoked grants still listed")
	}
	path, ch = start("once", conversation)
	id = pending(path, "query 1")
	decide(path, id, "session", 200)
	finish(ch, 200)
	if w := researchRequest(h, c, "DELETE", "/api/conversations/"+conversation, ""); w.Code >= 300 || len(grants()) != 0 {
		t.Fatalf("deleting a conversation did not remove its grant: %d %s", w.Code, w.Body)
	}
}
