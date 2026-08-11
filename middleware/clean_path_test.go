package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestCleanPathRouteParams(t *testing.T) {
	r := chi.NewRouter()
	r.Use(CleanPath)

	var extractedParam string
	r.Get("/files/{filepath:*}", func(w http.ResponseWriter, r *http.Request) {
		extractedParam = chi.URLParam(r, "filepath")
		w.WriteHeader(http.StatusOK)
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	// Request with double slashes that should be cleaned
	res, err := http.Get(ts.URL + "/files/docs//photos/../image.png")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	expected := "docs/image.png"
	if extractedParam != expected {
		t.Errorf("expected parameter %q, got %q", expected, extractedParam)
	}
}

func TestCleanPathSubrouterRouteParams(t *testing.T) {
	r := chi.NewRouter()
	r.Route("/api/{version}", func(r chi.Router) {
		r.Use(CleanPath)
		r.Get("/files/{filepath:*}", func(w http.ResponseWriter, r *http.Request) {
			version := chi.URLParam(r, "version")
			filepath := chi.URLParam(r, "filepath")
			if version != "v1" {
				t.Errorf("expected version 'v1', got %q", version)
			}
			if filepath != "docs/image.png" {
				t.Errorf("expected filepath 'docs/image.png', got %q", filepath)
			}
			w.WriteHeader(http.StatusOK)
		})
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/v1/files/docs//photos/../image.png")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
}
