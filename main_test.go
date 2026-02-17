package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestObtainAccessToken_Success(t *testing.T) {
	h := func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		// Verify form values are present
		if got := r.Form.Get("client_id"); got != "cid" {
			t.Fatalf("client_id = %q; want %q", got, "cid")
		}
		if got := r.Form.Get("client_secret"); got != "csec" {
			t.Fatalf("client_secret = %q; want %q", got, "csec")
		}
		if got := r.Form.Get("username"); got != "user" {
			t.Fatalf("username = %q; want %q", got, "user")
		}
		if got := r.Form.Get("password"); got != "pass" {
			t.Fatalf("password = %q; want %q", got, "pass")
		}
		if got := r.Form.Get("grant_type"); got != "password" {
			t.Fatalf("grant_type = %q; want %q", got, "password")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"access_token":"tok"}`))
	}

	srv := httptest.NewServer(http.HandlerFunc(h))
	defer srv.Close()

	body, err := ObtainAccessToken(srv.URL, "cid", "csec", "user", "pass")
	if err != nil {
		t.Fatalf("ObtainAccessToken error: %v", err)
	}
	if !strings.Contains(string(body), "access_token") {
		t.Fatalf("unexpected body: %s", string(body))
	}
}

func TestObtainAccessToken_Non2xx(t *testing.T) {
	h := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad request"))
	}

	srv := httptest.NewServer(http.HandlerFunc(h))
	defer srv.Close()

	body, err := ObtainAccessToken(srv.URL, "x", "y", "u", "p")
	if err == nil {
		t.Fatalf("expected error for non-2xx; got nil")
	}
	if string(body) != "bad request" {
		t.Fatalf("unexpected body: %q", string(body))
	}
}
