package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

type input struct {
	Name  string `json:"name"`
	Age   *int   `json:"age"`
	Email string `json:"email"`
}

type apiError struct {
	Status  int
	Message string
}

func (e *apiError) Error() string { return e.Message }
func bad(message string) error    { return &apiError{400, message} }

type API struct{ db *sql.DB }

func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout = 5000;
CREATE TABLE IF NOT EXISTS users (
id INTEGER PRIMARY KEY AUTOINCREMENT,
name TEXT NOT NULL CHECK(length(trim(name)) BETWEEN 1 AND 100),
age INTEGER NOT NULL CHECK(age BETWEEN 0 AND 150),
email TEXT NOT NULL
);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// All handlers return errors to one common HTTP error handler.
func wrap(fn func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			status, message := 500, "internal server error"
			var ae *apiError
			if errors.As(err, &ae) {
				status, message = ae.Status, ae.Message
			} else {
				log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
			}
			respond(w, status, map[string]string{"error": message})
		}
	}
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if value != nil {
		if err := json.NewEncoder(w).Encode(value); err != nil {
			log.Printf("response: %v", err)
		}
	}
}

func (a *API) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/users", http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("/users", wrap(a.collection))
	mux.HandleFunc("/users/{id}", wrap(a.item))
	mux.HandleFunc("/", wrap(func(w http.ResponseWriter, r *http.Request) error { return &apiError{404, "route not found"} }))
	return mux
}

func readInput(w http.ResponseWriter, r *http.Request) (input, error) {
	var in input
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&in); err != nil {
		return in, bad("invalid JSON body or unknown fields")
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return in, bad("body must contain one JSON object")
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(in.Email)
	if len([]rune(in.Name)) < 1 || len([]rune(in.Name)) > 100 {
		return in, bad("name must contain 1 to 100 characters")
	}
	if in.Age == nil || *in.Age < 0 || *in.Age > 150 {
		return in, bad("age is required and must be between 0 and 150")
	}
	if len(in.Email) > 254 || !validEmail(in.Email) {
		return in, bad("email must be a valid email address")
	}
	return in, nil
}

func queryInt(r *http.Request, key string, def, min, max int) (int, error) {
	values, exists := r.URL.Query()[key]
	if !exists {
		return def, nil
	}
	if len(values) != 1 {
		return 0, bad("invalid query parameter: " + key)
	}
	n, err := strconv.Atoi(values[0])
	if err != nil || n < min || n > max {
		return 0, bad(fmt.Sprintf("%s must be between %d and %d", key, min, max))
	}
	return n, nil
}

func (a *API) collection(w http.ResponseWriter, r *http.Request) error {
	switch r.Method {
	case http.MethodGet:
		page, err := queryInt(r, "page", 1, 1, 1000000)
		if err != nil {
			return err
		}
		limit, err := queryInt(r, "limit", 10, 1, 100)
		if err != nil {
			return err
		}
		where := " WHERE 1=1"
		args := []any{}
		if name := strings.TrimSpace(r.URL.Query().Get("name")); name != "" {
			where += " AND instr(lower(name), lower(?)) > 0"
			args = append(args, name)
		}
		if _, ok := r.URL.Query()["age"]; ok {
			age, err := queryInt(r, "age", 0, 0, 150)
			if err != nil {
				return err
			}
			where += " AND age = ?"
			args = append(args, age)
		}
		// A transaction keeps the count and page consistent during concurrent writes.
		tx, err := a.db.BeginTx(r.Context(), nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		var total int
		if err := tx.QueryRowContext(r.Context(), "SELECT count(*) FROM users"+where, args...).Scan(&total); err != nil {
			return err
		}
		rows, err := tx.QueryContext(r.Context(), "SELECT id,name,age,email FROM users"+where+" ORDER BY id LIMIT ? OFFSET ?", append(args, limit, (page-1)*limit)...)
		if err != nil {
			return err
		}
		users := []User{}
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Name, &u.Age, &u.Email); err != nil {
				rows.Close()
				return err
			}
			users = append(users, u)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		respond(w, 200, map[string]any{"users": users, "total": total, "page": page, "limit": limit})
	case http.MethodPost:
		in, err := readInput(w, r)
		if err != nil {
			return err
		}
		res, err := a.db.ExecContext(r.Context(), "INSERT INTO users(name,age,email) VALUES(?,?,?)", in.Name, *in.Age, in.Email)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		w.Header().Set("Location", fmt.Sprintf("/users/%d", id))
		respond(w, 201, User{id, in.Name, *in.Age, in.Email})
	default:
		w.Header().Set("Allow", "GET, POST")
		return &apiError{405, "method not allowed"}
	}
	return nil
}

func (a *API) item(w http.ResponseWriter, r *http.Request) error {
	if r.Method != "GET" && r.Method != "PUT" && r.Method != "DELETE" {
		w.Header().Set("Allow", "GET, PUT, DELETE")
		return &apiError{405, "method not allowed"}
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return bad("id must be a positive integer")
	}
	if r.Method == "GET" {
		var u User
		err := a.db.QueryRowContext(r.Context(), "SELECT id,name,age,email FROM users WHERE id=?", id).Scan(&u.ID, &u.Name, &u.Age, &u.Email)
		if errors.Is(err, sql.ErrNoRows) {
			return &apiError{404, "user not found"}
		}
		if err != nil {
			return err
		}
		respond(w, 200, u)
		return nil
	}
	var result sql.Result
	var in input
	if r.Method == "PUT" {
		in, err = readInput(w, r)
		if err != nil {
			return err
		}
		result, err = a.db.ExecContext(r.Context(), "UPDATE users SET name=?,age=?,email=? WHERE id=?", in.Name, *in.Age, in.Email, id)
	} else {
		result, err = a.db.ExecContext(r.Context(), "DELETE FROM users WHERE id=?", id)
	}
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return &apiError{404, "user not found"}
	}
	if r.Method == "PUT" {
		respond(w, 200, User{id, in.Name, *in.Age, in.Email})
	} else {
		w.WriteHeader(204)
	}
	return nil
}

func runAPI() {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "users.db"
	}
	db, err := openDB(path)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8443"
	}
	admin, user := os.Getenv("LAB10_ADMIN_PASSWORD"), os.Getenv("LAB10_USER_PASSWORD")
	if admin == "" || user == "" || admin == user {
		log.Fatal("set distinct LAB10_ADMIN_PASSWORD and LAB10_USER_PASSWORD")
	}
	srv := &http.Server{Addr: addr, Handler: protected((&API{db}).handler(), admin, user), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			log.Print(err)
		}
	}()
	log.Printf("API listening on %s, database: %s", addr, path)
	if err := srv.ListenAndServeTLS("certs/server.pem", "certs/server-key.pem"); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
