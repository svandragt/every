package main

import (
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"io/fs"
	"log"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

//go:embed dist
var assets embed.FS

type Task struct {
	Name, Mode, Snooze string
	Days               []string
	Interval, Advance  int
	Paused             bool
}
type State struct {
	Tasks        []Task
	Clock, Topic string
	Private      bool
	Version      int
}

var db *sql.DB
var lock sync.Mutex
var code = os.Getenv("EVERY_CODE")
var target = "https://ntfy.sh/"

const day = "2006-01-02"

func date(s string) time.Time { d, _ := time.Parse(day, s); return d }
func (t Task) due() string {
	if t.Paused || t.Mode == "track" || len(t.Days) == 0 {
		return ""
	}
	n := t.Interval
	if t.Mode == "auto" {
		if len(t.Days) < 3 {
			return ""
		}
		gaps := []int{}
		for i := len(t.Days) - 1; i > 0 && len(gaps) < 7; i-- {
			gaps = append(gaps, int(date(t.Days[i]).Sub(date(t.Days[i-1])).Hours()/24))
		}
		sort.Ints(gaps)
		l := len(gaps)
		n = (gaps[l/2] + gaps[(l-1)/2] + 1) / 2
	}
	return date(t.Days[len(t.Days)-1]).AddDate(0, 0, n).Format(day)
}
func digest(s State, today string) string {
	rows := []string{}
	for _, t := range s.Tasks {
		d := t.due()
		if d == "" || t.Snooze > today || t.Days[len(t.Days)-1] >= today || date(d).AddDate(0, 0, -t.Advance).Format(day) > today {
			continue
		}
		n := int(date(d).Sub(date(today)).Hours() / 24)
		label := "due today"
		if n < 0 {
			label = fmt.Sprintf("%dd overdue", -n)
		} else if n > 0 {
			label = fmt.Sprintf("in %dd", n)
		}
		rows = append(rows, t.Name+" · "+label)
	}
	if len(rows) == 0 {
		return ""
	}
	if s.Private {
		return "Open Every to see what needs attention."
	}
	if len(rows) > 8 {
		rows = append(rows[:8], fmt.Sprintf("+ %d more", len(rows)-8))
	}
	return strings.Join(rows, "\n")
}
func read() (s State, last string, err error) {
	var raw []byte
	err = db.QueryRow("SELECT data,last FROM app WHERE id=1").Scan(&raw, &last)
	if err == nil {
		err = json.Unmarshal(raw, &s)
	}
	return
}
func tick(now time.Time) {
	lock.Lock()
	defer lock.Unlock()
	s, last, e := read()
	today := now.Format(day)
	if e != nil || last >= today || s.Topic == "" || now.Format("15:04") < s.Clock {
		return
	}
	msg := digest(s, today)
	if msg == "" {
		return
	}
	req, e := http.NewRequest("POST", target+s.Topic, strings.NewReader(msg))
	if e != nil {
		return
	}
	req.Header.Set("Title", "Every")
	if token := os.Getenv("NTFY_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, e := (&http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if e != nil {
		log.Print("ntfy unavailable")
		return
	}
	defer res.Body.Close()
	if res.StatusCode/100 == 2 {
		_, e = db.Exec("UPDATE app SET last=?", today)
		if e != nil {
			log.Print(e)
		}
	} else {
		log.Print("ntfy ", res.StatusCode)
	}
}
func valid(s State) bool {
	if _, e := time.Parse("15:04", s.Clock); e != nil || len(s.Clock) != 5 || s.Tasks == nil {
		return false
	}
	if ok, _ := regexp.MatchString("^(|[a-zA-Z0-9_-]{1,64})$", s.Topic); !ok {
		return false
	}
	for _, t := range s.Tasks {
		if len(t.Days) == 0 || len(t.Name) > 360 || t.Interval < 1 || t.Interval > 36500 || t.Advance < 0 || t.Advance > 36500 {
			return false
		}
		for i, d := range t.Days {
			if date(d).IsZero() || i > 0 && d <= t.Days[i-1] {
				return false
			}
		}
	}
	return true
}
func api(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+code)) != 1 {
		w.WriteHeader(401)
		return
	}
	lock.Lock()
	defer lock.Unlock()
	s, _, e := read()
	if e != nil {
		w.WriteHeader(500)
		return
	}
	if r.Method == "PUT" {
		var next State
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&next) != nil || !valid(next) {
			w.WriteHeader(400)
			return
		}
		if next.Version != s.Version {
			w.WriteHeader(409)
			return
		}
		next.Version++
		raw, _ := json.Marshal(next)
		if _, e = db.Exec("UPDATE app SET data=?", raw); e != nil {
			w.WriteHeader(500)
			return
		}
		s = next
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
}
func main() {
	if len(code) < 16 {
		log.Fatal("Set EVERY_CODE (16+ characters)")
	}
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "every.db"
	}
	var e error
	db, e = sql.Open("sqlite3", path)
	if e != nil {
		log.Fatal(e)
	}
	if _, e = db.Exec(`CREATE TABLE IF NOT EXISTS app(id INTEGER PRIMARY KEY,data BLOB,last TEXT);
 INSERT OR IGNORE INTO app VALUES(1,'{"Tasks":[],"Clock":"09:00","Private":true,"Topic":"","Version":0}','');`); e != nil {
		log.Fatal(e)
	}
	go func() {
		for {
			tick(time.Now())
			time.Sleep(time.Minute)
		}
	}()
	root, _ := fs.Sub(assets, "dist")
	http.Handle("/", http.FileServer(http.FS(root)))
	http.HandleFunc("/api", api)
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8787"
	}
	log.Fatal(http.ListenAndServe(addr, nil))
}
