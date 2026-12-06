package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestHealthzCommand(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/healthz" {
			t.Errorf("unexpected health request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	_, port, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PORT", port)
	// The probe must not initialize account storage.
	t.Setenv("APP_DATA_DIR", "")
	if err := run([]string{"healthz"}); err != nil {
		t.Fatalf("healthz failed: %v", err)
	}
}

func TestHealthzCommandRejectsUnhealthyResponses(t *testing.T) {
	for _, status := range []int{http.StatusNoContent, http.StatusFound, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "/healthy")
				w.WriteHeader(status)
			}))
			defer server.Close()
			_, port, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("PORT", port)
			if err := run([]string{"healthz"}); err == nil || !strings.Contains(err.Error(), "HTTP") {
				t.Fatalf("expected unhealthy HTTP response, got %v", err)
			}
		})
	}
}

func TestHealthzCommandRejectsUnavailableServer(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	_, port, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	server.Close()
	t.Setenv("PORT", port)
	if err := run([]string{"healthz"}); err == nil {
		t.Fatal("expected unavailable server to fail")
	}
}

func TestHealthzCommandTimesOut(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()
	_, port, err := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PORT", port)
	start := time.Now()
	if err := run([]string{"healthz"}); err == nil {
		t.Fatal("expected timeout")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("health probe took too long: %v", elapsed)
	}
}

func TestUnknownCommand(t *testing.T) {
	for _, args := range [][]string{{"unknown"}, {"healthz", "extra"}} {
		if err := run(args); err == nil || err.Error() != "usage: daemon [healthz]" {
			t.Fatalf("run(%q) = %v, want usage error", args, err)
		}
	}
}

func TestContainerExecutablePaths(t *testing.T) {
	dockerfile, err := os.ReadFile("Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		`-o /out/daemon .`,
		`COPY --from=build /out/daemon /daemon`,
		`ENTRYPOINT ["/daemon"]`,
		// Existing Compose deployments can retain their old health checks.
		`COPY --from=build /out/daemon /everyoneagent`,
		`COPY --from=build /out/daemon /agent`,
	} {
		if !strings.Contains(string(dockerfile), required) {
			t.Errorf("container executable contract is missing %s", required)
		}
	}
	compose, err := os.ReadFile("compose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{`image: ghcr.io/everyonesoftware/daemon:`, `container_name: daemon`, `test: ["CMD", "/daemon", "healthz"]`, `- everyoneagent-data:/data`} {
		if !strings.Contains(string(compose), required) {
			t.Errorf("default Compose must use the Daemon image without abandoning the existing data volume: missing %s", required)
		}
	}
}
