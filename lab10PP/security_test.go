package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestHashesAndAES(t *testing.T) {
	vectors := map[string]string{
		"md5":    "900150983cd24fb0d6963f7d28e17f72",
		"sha256": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
		"sha512": "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f"}
	for alg, sum := range vectors {
		if ok, err := checkHash(alg, "abc", strings.ToUpper(sum)); !ok || err != nil {
			t.Fatal(alg, err)
		}
		if ok, err := checkHash(alg, "changed", sum); ok || err != nil {
			t.Fatal("mismatch", alg, err)
		}
	}
	for _, size := range []int{16, 24, 32} {
		key := strings.Repeat("x", size)
		encrypted, err := aesText(key, "Go привет", false)
		if err != nil {
			t.Fatal(err)
		}
		second, err := aesText(key, "Go привет", false)
		if err != nil || encrypted == second {
			t.Fatal("nonce reuse", err)
		}
		plain, err := aesText(key, encrypted, true)
		if plain != "Go привет" || err != nil {
			t.Fatal(plain, err)
		}
		if _, err = aesText(strings.Repeat("y", size), encrypted, true); err == nil {
			t.Fatal("wrong AES key accepted")
		}
	}
}
func TestSignedMessageAndRSA(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "keys")
	if err := signingKeys(dir); err != nil {
		t.Fatal(err)
	}
	if err := signingKeys(dir); err == nil {
		t.Fatal("existing keys replaced")
	}
	env, err := sign(filepath.Join(dir, "private.pem"), "from Alice")
	if err != nil {
		t.Fatal(err)
	}
	pub := filepath.Join(dir, "public.pem")
	msg, err := verify(pub, env)
	if err != nil || msg != "from Alice" {
		t.Fatal(msg, err)
	}
	if _, err = verify(pub, bytes.ReplaceAll(env, []byte("Alice"), []byte("Eve"))); err == nil {
		t.Fatal("changed message accepted")
	}
	encrypted, err := rsaText(filepath.Join(dir, "encrypt.pem"), "Hello", false)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := rsaText(filepath.Join(dir, "decrypt.pem"), encrypted, true)
	if err != nil || plain != "Hello" {
		t.Fatal(plain, err)
	}
}
func TestMutualTLS(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "certs")
	if err := makeCerts(dir); err != nil {
		t.Fatal(err)
	}
	srv, err := tcpConfig(dir, "server")
	if err != nil {
		t.Fatal(err)
	}
	listener, err := tls.Listen("tcp", "127.0.0.1:0", srv)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			c, e := listener.Accept()
			if e != nil {
				return
			}
			go echo(c)
		}
	}()
	client, err := tcpConfig(dir, "client")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	if reply, e := exchange(addr, client, "hello"); e != nil || reply != "Received: hello\n" {
		t.Fatal(reply, e)
	}
	for _, name := range []string{"no client cert", "wrong hostname", "untrusted server", "untrusted client"} {
		c := client.Clone()
		switch name {
		case "no client cert":
			c.Certificates = nil
		case "wrong hostname":
			c.ServerName = "example.invalid"
		case "untrusted server":
			c.RootCAs = x509.NewCertPool()
		case "untrusted client":
			other := filepath.Join(t.TempDir(), "other")
			if err := makeCerts(other); err != nil {
				t.Fatal(err)
			}
			otherCfg, err := tcpConfig(other, "client")
			if err != nil {
				t.Fatal(err)
			}
			c.Certificates = otherCfg.Certificates
		}
		if _, err := exchange(addr, c, "hello"); err == nil {
			t.Fatal(name)
		}
	}
}
func TestProtectedAPI(t *testing.T) {
	h := protected(testAPI(t), "admin-pass", "user-pass")
	type credentials struct{ Token, Csrf string }
	call := func(method, path, body, bearer, cookie, csrf string, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "https://localhost"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			r.Header.Set("Authorization", "Bearer "+bearer)
		}
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: cookieName, Value: cookie})
		}
		if csrf != "" {
			r.Header.Set("X-CSRF-Token", csrf)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	login := func(role string) credentials {
		w := call("POST", "/login", `{"login":"`+role+`","password":"`+role+`-pass"}`, "", "", "", 200)
		var s credentials
		if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil {
			t.Fatal(err)
		}
		c := w.Result().Cookies()[0]
		if c.Value != s.Token || !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || s.Csrf == "" {
			t.Fatal("invalid session cookie or token")
		}
		return s
	}
	call("POST", "/login", `{"login":"admin","password":"wrong"}`, "", "", "", 401)
	a, u := login("admin"), login("user")
	body := `{"name":"Alice","age":21,"email":"alice@example.com"}`
	call("GET", "/users", "", "", "", "", 401)
	call("GET", "/users", "", "invalid", "", "", 401)
	call("GET", "/users", "", u.Token, "", "", 200)
	call("POST", "/users", body, u.Token, "", "", 403)
	call("POST", "/users", body, "", a.Token, "", 403)
	call("POST", "/users", body, "", a.Token, u.Csrf, 403)
	call("POST", "/users", body, "", a.Token, a.Csrf, 201)
	call("PUT", "/users/1", body, a.Token, "", "", 200)
	call("DELETE", "/users/1", "", u.Token, "", "", 403)
	call("DELETE", "/users/1", "", a.Token, "", "", 204)
	call("POST", "/logout", "", "", a.Token, "", 403)
	call("POST", "/logout", "", "", a.Token, a.Csrf, 204)
	call("GET", "/users", "", a.Token, "", "", 401)
	call("GET", "/users", "", "", u.Token, "", 200)
}
