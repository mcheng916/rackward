package media

// cleanuparr is read from its own databases (decision 0191).

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanuparrSweep(t *testing.T) {
	for cron, want := range map[string]int{
		"0 0/5 * * * ?": 5,  // what cleanuparr itself writes
		"*/15 * * * *":  15, // the five-field form
		"* * * * *":     1,  // every minute
		"0 30 * * * ?":  60, // half past, once an hour
		"nonsense":      0,
	} {
		if got := sweepMinutes(cron); got != want {
			t.Errorf("sweepMinutes(%q) = %d, want %d", cron, got, want)
		}
	}
	for _, w := range []struct {
		sweeps, every int
		want          string
	}{
		{63, 5, "in 5h 15m"}, {12, 5, "in 1h"}, {3, 5, "in 15m"},
	} {
		if got := sweepAway(w.sweeps, w.every); got != w.want {
			t.Errorf("sweepAway(%d, %d) = %q, want %q", w.sweeps, w.every, got, w.want)
		}
	}
}

func TestCleanuparrParse(t *testing.T) {
	parse := func(t *testing.T, json string) *AppState {
		t.Helper()
		st := &AppState{Kind: "cleanuparr"}
		if err := (&Snapshot{}).parseCleanuparr(st, map[string][]byte{"strikes.json": []byte(json)}); err != nil {
			t.Fatalf("%v", err)
		}
		return st
	}
	st := parse(t, `{"watching":3,"max_seen":9,"reap_at":72,"every_min":5,"dry_run":false}`)
	if len(st.Stats) != 2 || st.Stats[0].Value != "3" || st.Stats[1].Value != "in 5h 15m" {
		t.Errorf("stats %+v", st.Stats)
	}
	st = parse(t, `{"watching":1,"max_seen":72,"reap_at":72,"every_min":5}`)
	if st.Stats[1].Value != "now" {
		t.Errorf("stats %+v", st.Stats)
	}
	st = parse(t, `{"watching":1,"max_seen":9,"reap_at":72,"every_min":5,"dry_run":true}`)
	if st.Stats[1].Value != "dry run" || len(st.Issues) != 1 || st.Issues[0].Level != "warning" {
		t.Errorf("stats %+v issues %+v", st.Stats, st.Issues)
	}
	st = parse(t, `{"watching":0}`)
	if len(st.Stats) != 1 || st.Stats[0].Value != "nothing" {
		t.Errorf("stats %+v", st.Stats)
	}
}

// mkDB writes a database the way cleanuparr keeps it: WAL on, with the tables
// the two queries need.
func mkDB(t *testing.T, path, ddl string, rows []string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		t.Fatal(err)
	}
	for _, s := range append([]string{ddl}, rows...) {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%v: %s", err, s)
		}
	}
}

func TestReadCleanuparr(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "cleanuparr.db")
	ev := filepath.Join(dir, "events.db")
	mkDB(t, cfg, `CREATE TABLE general_configs (dry_run INTEGER); CREATE TABLE stall_rules (max_strikes INTEGER, enabled INTEGER, queue_cleaner_config_id INTEGER); CREATE TABLE queue_cleaner_configs (id INTEGER, cron_expression TEXT, enabled INTEGER);`,
		[]string{
			`INSERT INTO general_configs VALUES (1)`,
			`INSERT INTO queue_cleaner_configs VALUES (1, '0 0/5 * * * ?', 1)`,
			`INSERT INTO stall_rules VALUES (72, 1, 1)`,
			`INSERT INTO stall_rules VALUES (10, 0, 1)`, // disabled: must not set the plan
		})
	mkDB(t, ev, `CREATE TABLE download_items (id INTEGER, is_removed INTEGER); CREATE TABLE strikes (download_item_id INTEGER, type TEXT);`,
		[]string{
			`INSERT INTO download_items VALUES (1, 0), (2, 0), (3, 1)`,
			`INSERT INTO strikes VALUES (1, 'stalled'), (1, 'stalled'), (2, 'stalled'), (3, 'stalled'), (1, 'slow')`,
		})
	st, err := readCleanuparr(cfg, ev)
	if err != nil {
		t.Fatal(err)
	}
	if st.Watching != 2 || st.MaxSeen != 2 || st.ReapAt != 72 || st.EveryMin != 5 || !st.DryRun {
		t.Errorf("got %+v", st)
	}
}

func TestReadCleanuparrMissing(t *testing.T) {
	if _, err := readCleanuparr(filepath.Join(t.TempDir(), "gone.db"), ""); err == nil || !strings.Contains(err.Error(), "unable to open") {
		t.Errorf("err = %v", err)
	}
}
