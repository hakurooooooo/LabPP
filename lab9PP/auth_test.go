package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIndependentSessions(t *testing.T) {
	h := authorized(testAPI(t), "operator", "secret")
	call := func(method, path, token, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	call("GET", "/users", "", "", 401)
	call("POST", "/login", "", "{}", 401)
	call("POST", "/login", "", "{", 400)
	login := func() string {
		w := call("POST", "/login", "", `{"login":"operator","password":"secret"}`, 200)
		var response struct{ Token string }
		if err := json.NewDecoder(w.Body).Decode(&response); err != nil || response.Token == "" {
			t.Fatal("missing token")
		}
		return response.Token
	}
	a, b := login(), login()
	if a == b {
		t.Fatal("clients share a token")
	}
	call("POST", "/users", a, `{"name":"Ann","age":20,"email":"ann@example.com"}`, 201)
	call("GET", "/users/1", b, "", 200)
	call("POST", "/logout", a, "", 204)
	call("GET", "/users", a, "", 401)
	call(http.MethodDelete, "/users/1", b, "", 204)
}
