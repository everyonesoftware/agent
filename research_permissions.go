package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const publicWebSearchScope = "public_web_search"

// Queries are transient and only visible to the task owner while a decision is pending.
type pendingResearchSearch struct {
	ID       string `json:"id"`
	Query    string `json:"query"`
	approved chan string
	done     <-chan struct{}
}

type researchSearchDecision struct {
	ID    string `json:"id"`
	Scope string `json:"scope"`
}

type researchSearchGrant struct {
	ID             string `json:"id"`
	Scope          string `json:"scope"`
	ConversationID string `json:"conversation_id,omitempty"`
	Title          string `json:"title,omitempty"`
}

func migrateResearchPermissions(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS research_search_grants (
  id TEXT PRIMARY KEY, user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  conversation_id TEXT REFERENCES conversations(id) ON DELETE CASCADE);
 CREATE UNIQUE INDEX IF NOT EXISTS research_search_grants_account ON research_search_grants(user_id) WHERE conversation_id IS NULL;
 CREATE UNIQUE INDEX IF NOT EXISTS research_search_grants_conversation ON research_search_grants(user_id, conversation_id) WHERE conversation_id IS NOT NULL;`)
	return err
}

func (s *researchService) registerSearchPermissions(mux *http.ServeMux, accounts *accountStore) {
	for pattern, handler := range map[string]http.HandlerFunc{
		"POST /api/research/tasks/{id}/search":  s.approveSearch,
		"GET /api/research/permissions":         s.searchPermissions,
		"POST /api/research/permissions/revoke": s.searchPermissions,
	} {
		protected := accounts.middleware(handler)
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			protected.ServeHTTP(w, r)
		})
	}
}

// Calls are authorized serially. Revocation is ordered against authorization
// under mu and also cancels the request context of a task that used the grant.
func (s *researchService) authorizeSearch(ctx context.Context, t *researchTask, query string) (string, error) {
	s.mu.Lock()
	if ctx.Err() != nil || t.Status != "running" || !s.now().Before(t.ExpiresAt) || !s.taskCredentialValidLocked(t) {
		s.mu.Unlock()
		return "", context.Canceled
	}
	id, scope, err := s.savedSearchGrantLocked(t)
	if err != nil {
		s.mu.Unlock()
		return "", err
	}
	if id != "" {
		t.useSearchGrantLocked(id)
		s.mu.Unlock()
		return "search_" + scope, nil
	}
	started := time.Now()
	p := &pendingResearchSearch{ID: uuid.NewString(), Query: query, approved: make(chan string, 1), done: ctx.Done()}
	t.PendingSearch = p
	s.mu.Unlock()
	select {
	case scope := <-p.approved:
		traceTiming(ctx, "search_permission", started, nil)
		return "search_" + scope, s.check(ctx, t)
	case <-ctx.Done():
		traceTiming(ctx, "search_permission", started, ctx.Err())
		return "", ctx.Err()
	}
}

func (t *researchTask) useSearchGrantLocked(id string) {
	if t.usedSearchGrants == nil {
		t.usedSearchGrants = make(map[string]bool)
	}
	t.usedSearchGrants[id] = true
}

func (s *researchService) savedSearchGrantLocked(t *researchTask) (id, scope string, err error) {
	if t.newSessionGrant != "" {
		return t.newSessionGrant, "session", nil
	}
	err = s.accounts.db.QueryRow(`SELECT id, CASE WHEN conversation_id IS NULL THEN 'always' ELSE 'session' END
  FROM research_search_grants WHERE user_id=? AND (conversation_id=? OR conversation_id IS NULL)
  ORDER BY conversation_id IS NULL LIMIT 1`, t.owner, t.conversationID).Scan(&id, &scope)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return
}

func (s *researchService) approveSearch(w http.ResponseWriter, r *http.Request) {
	if requestIsCrossSite(r) {
		writeChatError(w, 403, "Cross-site research requests are not allowed.")
		return
	}
	var choice researchSearchDecision
	if !decodeResearchJSON(w, r, &choice, 1024) {
		return
	}
	if choice.Scope != "once" && choice.Scope != "session" && choice.Scope != "always" {
		writeChatError(w, 400, "Choose a search permission duration.")
		return
	}
	user, _ := currentAuthUser(r.Context())
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.tasks[r.PathValue("id")]
	if t == nil || t.owner != user.ID || t.Scope != publicWebSearchScope {
		writeChatError(w, 404, "Search task not found.")
		return
	}
	p := t.PendingSearch
	if t.Status != "running" || p == nil || p.ID != choice.ID || !s.now().Before(t.ExpiresAt) || !s.taskCredentialValidLocked(t) {
		writeChatError(w, 409, "This search is no longer waiting for permission.")
		return
	}
	select {
	case <-p.done:
		writeChatError(w, 409, "This search is no longer waiting for permission.")
		return
	default:
	}
	if choice.Scope != "once" {
		id, err := s.storeSearchGrantLocked(t, choice.Scope)
		if err != nil {
			writeChatError(w, 503, "Search permission could not be saved.")
			return
		}
		t.useSearchGrantLocked(id)
	}
	t.PendingSearch = nil
	p.approved <- choice.Scope
	writeChatJSON(w, 200, map[string]any{"task": t})
}

func (s *researchService) storeSearchGrantLocked(t *researchTask, scope string) (string, error) {
	id := uuid.NewString()
	var conversation any
	if scope == "session" {
		if t.conversationID == "" {
			t.newSessionGrant = id
			return id, nil
		}
		conversation = t.conversationID
	}
	_, err := s.accounts.db.Exec(`INSERT INTO research_search_grants(id,user_id,conversation_id) VALUES(?,?,?) ON CONFLICT DO NOTHING`, id, t.owner, conversation)
	if err != nil {
		return "", err
	}
	// Another outstanding prompt may already have granted this same scope.
	err = s.accounts.db.QueryRow(`SELECT id FROM research_search_grants WHERE user_id=? AND conversation_id IS ?`, t.owner, conversation).Scan(&id)
	return id, err
}

func (s *researchService) searchPermissions(w http.ResponseWriter, r *http.Request) {
	user, _ := currentAuthUser(r.Context())
	var revoke struct {
		ID string `json:"id"`
	}
	if r.Method == http.MethodPost {
		if requestIsCrossSite(r) {
			writeChatError(w, 403, "Cross-site research requests are not allowed.")
			return
		}
		if !decodeResearchJSON(w, r, &revoke, 1024) {
			return
		}
		if uuid.Validate(revoke.ID) != nil {
			writeChatError(w, 400, "Invalid search permission.")
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if revoke.ID != "" {
		if _, err := s.accounts.db.Exec(`DELETE FROM research_search_grants WHERE user_id=? AND id=?`, user.ID, revoke.ID); err != nil {
			writeChatError(w, 503, "Search permission could not be revoked.")
			return
		}
		for _, t := range s.tasks {
			if t.owner == user.ID && t.Status == "running" && t.usedSearchGrants[revoke.ID] {
				t.Status = "revoked"
				t.PendingSearch = nil
				t.cancel()
			}
		}
	}
	grants, err := s.listSearchGrantsLocked(user.ID)
	if err != nil {
		writeChatError(w, 503, "Search permissions could not be loaded.")
		return
	}
	writeChatJSON(w, 200, map[string]any{"grants": grants})
}

func (s *researchService) listSearchGrantsLocked(userID string) ([]researchSearchGrant, error) {
	rows, err := s.accounts.db.Query(`SELECT g.id, CASE WHEN c.id IS NULL THEN 'always' ELSE 'session' END, COALESCE(c.id,''), COALESCE(c.title,'')
  FROM research_search_grants g LEFT JOIN conversations c ON c.id=g.conversation_id WHERE g.user_id=?
  ORDER BY c.id IS NOT NULL,c.title COLLATE NOCASE,g.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	grants := []researchSearchGrant{}
	for rows.Next() {
		var g researchSearchGrant
		if err = rows.Scan(&g.ID, &g.Scope, &g.ConversationID, &g.Title); err != nil {
			return nil, err
		}
		grants = append(grants, g)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	for _, t := range s.tasks {
		if t.owner == userID && t.Status == "running" && t.newSessionGrant != "" {
			grants = append(grants, researchSearchGrant{ID: t.newSessionGrant, Scope: "session", Title: "New conversation"})
		}
	}
	return grants, nil
}
