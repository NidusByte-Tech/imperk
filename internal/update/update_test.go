package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, test := range []struct {
		latest, current string
		want            bool
	}{
		{"1.0.1", "1.0.0", true},
		{"v1.2.0", "1.1.9", true},
		{"2.0.0", "1.9.9", true},
		{"1.0.0", "1.0.0", false},
		{"1.0.0", "1.0.1", false},
		{"1.10.0", "1.9.0", true},
		{"latest", "1.0.0", false},
	} {
		if got := Newer(test.latest, test.current); got != test.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", test.latest, test.current, got, test.want)
		}
	}
}

func TestLatestReadsTagAndKeepsLinkOnGitHub(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("missing User-Agent")
		}
		w.Write([]byte(`{"tag_name":"v1.2.3","html_url":"https://example.com/phish"}`))
	}))
	defer server.Close()
	checker := &Checker{Client: server.Client(), Endpoint: server.URL}
	release, err := checker.Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if release.Version != "1.2.3" || release.URL != ReleasesPage {
		t.Fatalf("release = %+v", release)
	}
}

func TestLatestRejectsErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusForbidden)
	}))
	defer server.Close()
	checker := &Checker{Client: server.Client(), Endpoint: server.URL}
	if _, err := checker.Latest(context.Background()); err == nil {
		t.Fatal("expected an error for a failed response")
	}
}

func TestLatestReadsTheReleasesPageRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			http.Redirect(w, r, releaseTagPrefix+"v1.4.2", http.StatusFound)
		default:
			t.Errorf("the API was asked although the page named a release")
		}
	}))
	defer server.Close()
	checker := &Checker{Client: server.Client(), Endpoint: server.URL + "/api", Page: server.URL + "/page"}
	release, err := checker.Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if release.Version != "1.4.2" || release.URL != releaseTagPrefix+"v1.4.2" {
		t.Fatalf("release = %+v", release)
	}
}

func TestLatestFallsBackToTheAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			http.Redirect(w, r, "https://example.com/elsewhere", http.StatusFound)
		case "/api":
			w.Write([]byte(`{"tag_name":"v1.5.0","html_url":"` + releaseTagPrefix + `v1.5.0"}`))
		}
	}))
	defer server.Close()
	checker := &Checker{Client: server.Client(), Endpoint: server.URL + "/api", Page: server.URL + "/page"}
	release, err := checker.Latest(context.Background())
	if err != nil || release.Version != "1.5.0" {
		t.Fatalf("release = %+v, err = %v", release, err)
	}
}
