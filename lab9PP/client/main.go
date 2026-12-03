package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

type user struct {
	ID    int64  `json:"id,omitempty"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}
type client struct {
	base, token string
	http        *http.Client
}

func (c *client) request(method, path string, body, result any) error {
	var data bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&data).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequest(method, c.base+path, &data)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		if res.StatusCode == 401 {
			c.token = ""
		}
		var msg struct{ Error string }
		if json.NewDecoder(res.Body).Decode(&msg) == nil && msg.Error != "" {
			return fmt.Errorf("%s: %s", res.Status, msg.Error)
		}
		return errors.New(res.Status)
	}
	if result != nil {
		if err := json.NewDecoder(res.Body).Decode(result); err != nil {
			return fmt.Errorf("invalid server response: %w", err)
		}
	}
	return nil
}

type console struct {
	input *bufio.Scanner
	out   io.Writer
	api   *client
}

func (ui *console) line(prompt string) (string, error) {
	fmt.Fprint(ui.out, prompt)
	if ui.input.Scan() {
		return strings.TrimSuffix(ui.input.Text(), "\r"), nil
	}
	if err := ui.input.Err(); err != nil {
		return "", err
	}
	return "", io.EOF
}
func (ui *console) number(prompt string, min, max int64) (int64, error) {
	s, err := ui.line(prompt)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || n < min || n > max {
		return 0, fmt.Errorf("enter a number from %d to %d", min, max)
	}
	return n, nil
}
func printUsers(out io.Writer, users []user) {
	if len(users) == 0 {
		fmt.Fprintln(out, "No users.")
		return
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tName\tAge\tEmail")
	for _, u := range users {
		fmt.Fprintf(w, "%d\t%s\t%d\t%s\n", u.ID, u.Name, u.Age, u.Email)
	}
	w.Flush()
}
func (ui *console) login() error {
	name, err := ui.line("Login: ")
	if err != nil {
		return err
	}
	pass, err := ui.line("Password: ")
	if err != nil {
		return err
	}
	var response struct{ Token string }
	if err := ui.api.request("POST", "/login", map[string]string{"login": name, "password": pass}, &response); err != nil {
		return err
	}
	if response.Token == "" {
		return errors.New("server returned an empty token")
	}
	ui.api.token = response.Token
	fmt.Fprintln(ui.out, "Logged in.")
	return nil
}
func (ui *console) action(choice string) error {
	path := "/users"
	switch choice {
	case "1":
		page, err := ui.number("Page (start at 1): ", 1, 1000000)
		if err != nil {
			return err
		}
		var list struct {
			Users []user
			Total int
		}
		if err := ui.api.request("GET", fmt.Sprintf("/users?page=%d", page), nil, &list); err != nil {
			return err
		}
		printUsers(ui.out, list.Users)
		fmt.Fprintf(ui.out, "Page %d, total users: %d\n", page, list.Total)
		return nil
	case "2", "4", "5":
		id, err := ui.number("ID: ", 1, 1<<63-1)
		if err != nil {
			return err
		}
		path += fmt.Sprintf("/%d", id)
	case "3":
	case "6":
		if err := ui.api.request("POST", "/logout", nil, nil); err != nil {
			return err
		}
		ui.api.token = ""
		fmt.Fprintln(ui.out, "Logged out.")
		return nil
	default:
		return errors.New("unknown menu option")
	}
	if choice == "5" {
		if err := ui.api.request("DELETE", path, nil, nil); err != nil {
			return err
		}
		fmt.Fprintln(ui.out, "User deleted.")
		return nil
	}
	method := "GET"
	var body any
	if choice == "3" || choice == "4" {
		name, err := ui.line("Name: ")
		if err != nil {
			return err
		}
		age, err := ui.number("Age: ", 0, 150)
		if err != nil {
			return err
		}
		email, err := ui.line("Email: ")
		if err != nil {
			return err
		}
		body = user{Name: name, Age: int(age), Email: email}
		method = "POST"
		if choice == "4" {
			method = "PUT"
		}
	}
	var result user
	if err := ui.api.request(method, path, body, &result); err != nil {
		return err
	}
	printUsers(ui.out, []user{result})
	return nil
}
func (ui *console) run() {
	for {
		if ui.api.token == "" {
			fmt.Fprintln(ui.out, "1 Login | 0 Exit")
		} else {
			fmt.Fprintln(ui.out, "1 List | 2 Find by ID | 3 Add | 4 Update | 5 Delete | 6 Logout | 0 Exit")
		}
		choice, err := ui.line("> ")
		if err == nil {
			if choice == "0" {
				return
			}
			if ui.api.token != "" {
				err = ui.action(choice)
			} else if choice == "1" {
				err = ui.login()
			} else {
				err = errors.New("choose 1 or 0")
			}
		}
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			fmt.Fprintln(ui.out, "Error:", err)
			if ui.input.Err() != nil {
				return
			}
		}
	}
}
func main() {
	base := strings.TrimRight(os.Getenv("API_URL"), "/")
	if base == "" {
		base = "http://127.0.0.1:8081"
	}
	ui := console{bufio.NewScanner(os.Stdin), os.Stdout, &client{base: base, http: &http.Client{Timeout: 5 * time.Second}}}
	ui.run()
}
