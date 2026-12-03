package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"
)

const cookieName = "__Host-lab10"
const lifetime = time.Hour

type session struct {
	role, csrf string
	expires    time.Time
}

func randomToken() (string, error) {
	var b [32]byte
	_, err := rand.Read(b[:])
	return hex.EncodeToString(b[:]), err
}
func sameSecret(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
func sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: cookieName, Value: value, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: maxAge}
}
func protected(api http.Handler, adminPassword, userPassword string) http.Handler {
	var mu sync.Mutex
	sessions := map[string]session{}
	passwords := map[string]string{"admin": adminPassword, "user": userPassword}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", wrap(func(w http.ResponseWriter, r *http.Request) error {
		kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if kind != "application/json" {
			return &apiError{415, "send application/json"}
		}
		var in struct{ Login, Password string }
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		if dec.Decode(&in) != nil || dec.Decode(&struct{}{}) != io.EOF {
			return bad("invalid login request")
		}
		expected, ok := passwords[in.Login]
		if !ok || !sameSecret(expected, in.Password) {
			return &apiError{401, "invalid credentials"}
		}
		token, err := randomToken()
		if err != nil {
			return err
		}
		csrf, err := randomToken()
		if err != nil {
			return err
		}
		now := time.Now()
		mu.Lock()
		for k, s := range sessions {
			if !now.Before(s.expires) {
				delete(sessions, k)
			}
		}
		sessions[token] = session{in.Login, csrf, now.Add(lifetime)}
		mu.Unlock()
		http.SetCookie(w, sessionCookie(token, int(lifetime.Seconds())))
		respond(w, 200, map[string]string{"token": token, "csrf": csrf, "role": in.Login})
		return nil
	}))
	mux.HandleFunc("/", wrap(func(w http.ResponseWriter, r *http.Request) error {
		var token string
		cookieAuth := false
		if auth := r.Header.Get("Authorization"); auth != "" {
			scheme, value, _ := strings.Cut(auth, " ")
			if strings.EqualFold(scheme, "Bearer") {
				token = value
			}
		} else if cookie, err := r.Cookie(cookieName); err == nil {
			token = cookie.Value
			cookieAuth = true
		}
		mu.Lock()
		s, ok := sessions[token]
		if ok && !time.Now().Before(s.expires) {
			delete(sessions, token)
			ok = false
		}
		mu.Unlock()
		if !ok {
			return &apiError{401, "valid session required"}
		}
		write := r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS"
		if write && cookieAuth && !sameSecret(s.csrf, r.Header.Get("X-CSRF-Token")) {
			return &apiError{403, "invalid CSRF token"}
		}
		if r.URL.Path == "/logout" {
			if r.Method != "POST" {
				w.Header().Set("Allow", "POST")
				return &apiError{405, "use POST"}
			}
			mu.Lock()
			delete(sessions, token)
			mu.Unlock()
			http.SetCookie(w, sessionCookie("", -1))
			w.WriteHeader(204)
			return nil
		}
		if write && s.role != "admin" {
			return &apiError{403, "admin role required"}
		}
		api.ServeHTTP(w, r)
		return nil
	}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if origin := r.Header.Get("Origin"); origin != "" && origin != "https://"+r.Host {
			respond(w, 403, map[string]string{"error": "foreign origin"})
			return
		}
		mux.ServeHTTP(w, r)
	})
}
