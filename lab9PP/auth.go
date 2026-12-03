package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

func authorized(api http.Handler, login, password string) http.Handler {
	var mu sync.Mutex
	sessions := make(map[string]time.Time)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", wrap(func(w http.ResponseWriter, r *http.Request) error {
		var in struct{ Login, Password string }
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		if err := dec.Decode(&in); err != nil || dec.Decode(&struct{}{}) != io.EOF {
			return bad("invalid login request")
		}
		if in.Login != login || subtle.ConstantTimeCompare([]byte(in.Password), []byte(password)) != 1 {
			return &apiError{401, "invalid login or password"}
		}
		var raw [32]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return err
		}
		token := hex.EncodeToString(raw[:])
		now := time.Now()
		mu.Lock()
		for key, expiry := range sessions {
			if !now.Before(expiry) {
				delete(sessions, key)
			}
		}
		sessions[token] = now.Add(time.Hour)
		mu.Unlock()
		w.Header().Set("Cache-Control", "no-store")
		respond(w, 200, map[string]string{"token": token})
		return nil
	}))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		mu.Lock()
		valid := strings.EqualFold(scheme, "Bearer") && time.Now().Before(sessions[token])
		logout := r.URL.Path == "/logout" && r.Method == "POST"
		if valid && logout {
			delete(sessions, token)
		}
		mu.Unlock()
		if !valid {
			w.Header().Set("WWW-Authenticate", "Bearer")
			respond(w, 401, map[string]string{"error": "session expired or login required"})
			return
		}
		if logout {
			w.WriteHeader(204)
			return
		}
		api.ServeHTTP(w, r)
	})
	return mux
}
