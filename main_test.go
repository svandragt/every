package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDaily(t *testing.T) {
	a := Task{Name: "Weekly", Days: []string{"2026-09-01", "2026-09-08", "2026-09-15", "2026-11-01"}, Mode: "auto", Interval: 7}
	if a.due() != "2026-11-08" {
		t.Fatal(a.due())
	}
	b := Task{Name: "Order", Days: []string{"2026-10-16"}, Mode: "fixed", Interval: 30, Advance: 7}
	s := State{Tasks: []Task{a, b}, Topic: "test", Clock: "09:00"}
	if digest(s, "2026-11-07") != "" || !strings.Contains(digest(s, "2026-11-08"), "in 7d") {
		t.Fatal("advance")
	}
	s.Tasks[0].Snooze = "2026-11-10"
	s.Tasks[1].Paused = true
	if digest(s, "2026-11-09") != "" || !strings.Contains(digest(s, "2026-11-10"), "2d overdue") {
		t.Fatal("snooze")
	}
	s.Private = true
	if strings.Contains(digest(s, "2026-11-10"), "Weekly") {
		t.Fatal("privacy")
	}
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++ }))
	defer srv.Close()
	target = srv.URL + "/"
	db, _ = sql.Open("sqlite3", ":memory:")
	defer db.Close()
	raw, _ := json.Marshal(s)
	_, err := db.Exec("CREATE TABLE app(id INTEGER,data BLOB,last TEXT); INSERT INTO app VALUES(1,?,'')", raw)
	if err != nil {
		t.Fatal(err)
	}
	now := date("2026-11-10").Add(9 * time.Hour)
	tick(now.Add(-time.Minute))
	if hits != 0 {
		t.Fatal("early")
	}
	tick(now)
	tick(now)
	if hits != 1 {
		t.Fatal(hits)
	}
	tick(now.AddDate(0, 0, 1))
	if hits != 2 {
		t.Fatal(hits)
	}
}
