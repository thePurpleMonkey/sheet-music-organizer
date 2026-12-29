package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gorilla/sessions"
)

func tutorialRequest(t *testing.T, userID int64, method, page, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, "/user/tutorial/"+page, strings.NewReader(body))
	if userID != 0 {
		previous := store
		store = sessions.NewCookieStore([]byte("temporary-test-session"))
		defer func() { store = previous }()
		session, err := store.New(r, "session")
		if err != nil {
			t.Fatal(err)
		}
		session.Values["authenticated"] = true
		session.Values["user_id"] = userID
		login := httptest.NewRecorder()
		if err := session.Save(r, login); err != nil {
			t.Fatal(err)
		}
		r.AddCookie(login.Result().Cookies()[0])
	}
	w := httptest.NewRecorder()
	makeRouter().ServeHTTP(w, r)
	return w
}

func TestTutorialRequests(t *testing.T) {
	for _, method := range []string{"GET", "PUT"} {
		if w := tutorialRequest(t, 0, method, "collections", ""); w.Code != http.StatusUnauthorized {
			t.Errorf("anonymous %s returned %d", method, w.Code)
		}
	}
	if w := tutorialRequest(t, 1, "GET", "unknown", ""); w.Code != http.StatusNotFound {
		t.Errorf("unknown tutorial returned %d", w.Code)
	}
	for _, body := range []string{"", "{}", `{"enabled":null}`, `{"enabled":"false"}`,
		`{"enabled":false,"user_id":2}`, `{"enabled":true} {}`} {
		if w := tutorialRequest(t, 1, "PUT", "collections", body); w.Code != http.StatusBadRequest {
			t.Errorf("PUT %s returned %d", body, w.Code)
		}
	}
}

func TestTutorialPreferences(t *testing.T) {
	dsn := os.Getenv("SMO_TEST_DATABASE")
	if dsn == "" {
		t.Skip("set SMO_TEST_DATABASE to a PostgreSQL test database with the schema installed")
	}
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// Keep the test data in a temporary table on a single connection.
	conn.SetMaxOpenConns(1)
	if _, err = conn.Exec("CREATE TEMP TABLE tutorial_preferences (LIKE public.tutorial_preferences INCLUDING ALL)"); err != nil {
		t.Fatal(err)
	}
	previous := db
	db = conn
	defer func() { db = previous }()

	check := func(user int64, page string, enabled, saved bool) {
		t.Helper()
		w := tutorialRequest(t, user, "GET", page, "")
		var status struct {
			UserID  int64 `json:"user_id"`
			Enabled bool  `json:"enabled"`
			Saved   bool  `json:"saved"`
		}
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &status) != nil ||
			status.UserID != user || status.Enabled != enabled || status.Saved != saved {
			t.Errorf("user %d %s returned %d %s", user, page, w.Code, w.Body)
		}
	}
	check(1, "collections", true, false)
	for _, enabled := range []bool{false, true} {
		body := fmt.Sprintf(`{"enabled":%t}`, enabled)
		if w := tutorialRequest(t, 1, "PUT", "collections", body); w.Code != http.StatusNoContent {
			t.Fatalf("PUT returned %d %s", w.Code, w.Body)
		}
		check(1, "collections", enabled, true)
		check(2, "collections?user_id=1", true, false)
		check(1, "setlists", true, false)
	}
}
