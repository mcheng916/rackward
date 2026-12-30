package media

// cleanuparr is the queue reaper (decision 0191): it strikes stalled downloads and
// removes them after enough strikes. It keeps no API Rackward can use, so the
// strikes are read from its own two sqlite databases, which it mounts read-only;
// only its health is fetched over HTTP.

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"

	_ "modernc.org/sqlite" // both databases are read with the one driver the store already carries
)

// cleanuparrStrikes: what Rackward wants to know from the reaper's databases.
type cleanuparrStrikes struct {
	Watching int  `json:"watching"`  // downloads being struck right now
	MaxSeen  int  `json:"max_seen"`  // the most strikes any one of them has
	ReapAt   int  `json:"reap_at"`   // the strike count that removes a download
	EveryMin int  `json:"every_min"` // minutes between two sweeps; 0 = unreadable plan
	DryRun   bool `json:"dry_run"`   // the master switch: strike forever, remove nothing
}

// cleanuparrRead reads the database folder and records the answer as
// <app>/strikes.json. A failure becomes a warning: the app is still judged
// by health.txt, which asked for nothing.
func (f *Fetcher) cleanuparrRead(s *Source, w *raw) []string {
	if s.DB == "" {
		return nil
	}
	st, err := readCleanuparr(filepath.Join(s.DB, "cleanuparr.db"), filepath.Join(s.DB, "events.db"))
	if err != nil {
		return []string{"strikes: " + err.Error()}
	}
	b, err := json.Marshal(st)
	if err != nil {
		return []string{"strikes: " + err.Error()}
	}
	w.put(s.Name+"/strikes.json", b)
	return nil
}

// readCleanuparr reads the plan from one database and the strikes from the other,
// both read-only: cleanuparr must not notice the reading. Both live in WAL mode,
// so the open rides on the writer's shared memory file instead of taking a lock.
func readCleanuparr(cfgDB, eventsDB string) (cleanuparrStrikes, error) {
	var out cleanuparrStrikes
	cfg, err := openReadonly(cfgDB)
	if err != nil {
		return out, err
	}
	defer cfg.Close()
	if err := cfg.QueryRow(`SELECT dry_run FROM general_configs LIMIT 1`).Scan(&out.DryRun); err != nil {
		return out, err
	}
	var cron string
	err = cfg.QueryRow(`SELECT s.max_strikes, q.cron_expression FROM stall_rules s
		JOIN queue_cleaner_configs q ON s.queue_cleaner_config_id = q.id
		WHERE s.enabled = 1 AND q.enabled = 1 ORDER BY s.max_strikes LIMIT 1`).Scan(&out.ReapAt, &cron)
	if err != nil {
		return out, err
	}
	out.EveryMin = sweepMinutes(cron)
	ev, err := openReadonly(eventsDB)
	if err != nil {
		return out, err
	}
	defer ev.Close()
	return out, ev.QueryRow(`SELECT COALESCE(MAX(c), 0), COUNT(*) FROM
		(SELECT COUNT(*) AS c FROM strikes k JOIN download_items d ON d.id = k.download_item_id
		 WHERE d.is_removed = 0 AND k.type = 'stalled' GROUP BY k.download_item_id)`).
		Scan(&out.MaxSeen, &out.Watching)
}

// openReadonly opens a sqlite database without the least intent to write.
// Not readonly_shm: it fails outright when the writer last left the database
// cleanly closed (no -shm); plain mode=ro rides on the writer's -shm when it
// is up, which is what a running cleanuparr leaves behind.
func openReadonly(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro&_pragma=busy_timeout(2000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, db.Ping()
}

// sweepMinutes answers "how often does the cleaner run?" from its cron line,
// which cleanuparr writes in the six-field form ("0 0/5 * * * ?"). A plain
// time reads as hourly: the wait shown is then a promise no sweep can break.
func sweepMinutes(cron string) int {
	fields := strings.Fields(cron)
	if len(fields) < 5 {
		return 0
	}
	min := fields[0] // five fields: the minute comes first
	if len(fields) >= 6 {
		min = fields[1]
	}
	if min == "*" {
		return 1
	}
	if _, step, ok := strings.Cut(min, "/"); ok {
		n, err := strconv.Atoi(step)
		if err != nil || n <= 0 {
			return 60
		}
		return n
	}
	return 60
}

// parseCleanuparr words the reaper's numbers for the qBittorrent card, where a
// stalled count without a countdown only frightens (decision 0191):
// "3 stalled · reaps in 5h 15m" says someone is on it and when they act.
func (s *Snapshot) parseCleanuparr(st *AppState, files map[string][]byte) error {
	return decode(files, "strikes.json", &cleanuparrStrikes{}, func(v *cleanuparrStrikes) {
		if v.Watching == 0 {
			st.Stats = append(st.Stats, Stat{Label: "watching", Value: "nothing"})
			return
		}
		st.Stats = append(st.Stats, Stat{Label: "watching", Value: strconv.Itoa(v.Watching)})
		switch {
		case v.DryRun:
			st.Stats = append(st.Stats, Stat{Label: "reaper", Value: "dry run"})
			st.Issues = append(st.Issues, Issue{Level: "warning", Source: "cleanuparr",
				Message: "dry run: struck downloads are counted but not removed"})
		case v.ReapAt == 0 || v.MaxSeen >= v.ReapAt:
			st.Stats = append(st.Stats, Stat{Label: "reaper", Value: "now"})
		case v.EveryMin <= 0:
			st.Stats = append(st.Stats, Stat{Label: "reaper", Value: "soon"})
		default:
			st.Stats = append(st.Stats, Stat{Label: "reaper", Value: sweepAway(v.ReapAt-v.MaxSeen, v.EveryMin)})
		}
	})
}

// sweepAway counts the sweeps left in words one can glance at.
func sweepAway(sweeps, everyMin int) string {
	m := sweeps * everyMin
	h, mm := m/60, m%60
	switch {
	case h == 0:
		return "in " + strconv.Itoa(mm) + "m"
	case mm == 0:
		return "in " + strconv.Itoa(h) + "h"
	default:
		return "in " + strconv.Itoa(h) + "h " + strconv.Itoa(mm) + "m"
	}
}
