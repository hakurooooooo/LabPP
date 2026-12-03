package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func testAPI(t *testing.T) http.Handler {
	t.Helper()
	db, err := openDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return (&API{db}).handler()
}

func request(t *testing.T, h http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, status, w.Body.String())
	}
	return w
}

const userBody = `{"name":"Анна","age":22,"email":"anna@example.com"}`

func TestCRUD(t *testing.T) {
	h := testAPI(t)
	w := request(t, h, "POST", "/users", userBody, 201)
	if w.Header().Get("Location") != "/users/1" {
		t.Fatal("missing Location")
	}
	var created User
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Name != "Анна" || created.Age != 22 {
		t.Fatalf("unexpected user: %+v", created)
	}
	w = request(t, h, "GET", "/users/1", "", 200)
	var fetched User
	if err := json.Unmarshal(w.Body.Bytes(), &fetched); err != nil {
		t.Fatal(err)
	}
	if fetched != created {
		t.Fatal("stored user differs")
	}
	w = request(t, h, "PUT", "/users/1", `{"name":" Иван ","age":0,"email":"ivan@example.com"}`, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &fetched); err != nil {
		t.Fatal(err)
	}
	if fetched.Name != "Иван" || fetched.Age != 0 {
		t.Fatal("update failed")
	}
	w = request(t, h, "DELETE", "/users/1", "", 204)
	if w.Body.Len() != 0 {
		t.Fatal("204 must have no body")
	}
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		request(t, h, method, "/users/1", userBody, 404)
	}
}

func TestList(t *testing.T) {
	h := testAPI(t)
	request(t, h, "POST", "/users", `{"name":"Alice","age":22,"email":"a@example.com"}`, 201)
	request(t, h, "POST", "/users", `{"name":"Alex","age":30,"email":"b@example.com"}`, 201)
	request(t, h, "POST", "/users", `{"name":"Bob","age":22,"email":"c@example.com"}`, 201)
	for _, tc := range []struct {
		query        string
		total, count int
		name         string
	}{
		{"", 3, 3, "Alice"},
		{"?name=AL", 2, 2, "Alice"},
		{"?age=22", 2, 2, "Alice"},
		{"?name=Al&age=30", 1, 1, "Alex"},
		{"?page=2&limit=1", 3, 1, "Alex"},
		{"?page=10", 3, 0, ""},
		{"?name=missing", 0, 0, ""},
	} {
		t.Run(tc.query, func(t *testing.T) {
			w := request(t, h, "GET", "/users"+tc.query, "", 200)
			var result struct {
				Users []User `json:"users"`
				Total int    `json:"total"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.Total != tc.total || len(result.Users) != tc.count || result.Users == nil {
				t.Fatalf("unexpected page: %s", w.Body.String())
			}
			if tc.count > 0 && result.Users[0].Name != tc.name {
				t.Fatal("wrong ordering/filter")
			}
		})
	}
}

func TestValidation(t *testing.T) {
	h := testAPI(t)
	request(t, h, "POST", "/users", userBody, 201)
	for _, body := range []string{
		``, `null`, `[]`, `{`, `{}`, userBody + ` {}`,
		`{"name":" ","age":20,"email":"a@example.com"}`,
		`{"name":"A","email":"a@example.com"}`,
		`{"name":"A","age":null,"email":"a@example.com"}`,
		`{"name":"A","age":-1,"email":"a@example.com"}`,
		`{"name":"A","age":151,"email":"a@example.com"}`,
		`{"name":"A","age":1.5,"email":"a@example.com"}`,
		`{"name":"A","age":20,"email":"invalid"}`,
		`{"name":"A","age":20,"email":"a@example.com","admin":true}`,
		`{"name":"` + strings.Repeat("я", 101) + `","age":20,"email":"a@example.com"}`,
	} {
		for _, endpoint := range []struct{ method, path string }{{"POST", "/users"}, {"PUT", "/users/1"}} {
			w := request(t, h, endpoint.method, endpoint.path, body, 400)
			var payload map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil || payload["error"] == "" {
				t.Fatal("missing JSON error")
			}
		}
	}
	for _, query := range []string{"?page=0", "?page=x", "?limit=101", "?limit=0", "?age=-1", "?age=x", "?age=151", "?age=", "?page=1&page=2"} {
		request(t, h, "GET", "/users"+query, "", 400)
	}
	for _, id := range []string{"0", "-1", "abc", "999999999999999999999"} {
		for _, method := range []string{"GET", "PUT", "DELETE"} {
			request(t, h, method, "/users/"+id, userBody, 400)
		}
	}
	request(t, h, "PATCH", "/users/1", "", 405)
	request(t, h, "DELETE", "/users", "", 405)
	request(t, h, "GET", "/missing", "", 404)
}

func TestPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "users.db")
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	request(t, (&API{db}).handler(), "POST", "/users", userBody, 201)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	request(t, (&API{db}).handler(), "GET", "/users/1", "", 200)
}

func TestDatabaseError(t *testing.T) {
	db, err := openDB(filepath.Join(t.TempDir(), "closed.db"))
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	w := request(t, (&API{db}).handler(), "GET", "/users", "", 500)
	if strings.Contains(w.Body.String(), "closed") {
		t.Fatal("internal details leaked")
	}
}
