package media

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Bestbow35/rackward/internal/collector"
)

// gluetunServer answers like a control server: the two reads, a key asked for when want is set, and the exit read
// gone (404) when exit is empty — a stopped tunnel has no exit to name.
func gluetunServer(t *testing.T, status, ip, region, country, wantKey string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if wantKey != "" && r.Header.Get("X-Api-Key") != wantKey {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/v1/vpn/status":
			_, _ = w.Write([]byte(`{"status":"` + status + `"}`))
		case "/v1/publicip/ip":
			if ip == "" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(`{"public_ip":"` + ip + `","region":"` + region + `","country":"` + country + `"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func TestGluetunReadsTheTunnel(t *testing.T) {
	for _, x := range []struct {
		status, ip, region, country, key string
		wantStatus                       bool
		wantErr                          string
	}{
		{"running", "38.9.12.4", "New Jersey", "US", "", true, ""},
		{"stopped", "", "", "", "", true, ""},                            // the container answers even when the tunnel doesn't
		{"running", "38.9.12.4", "New Jersey", "US", "secret", true, ""}, // with a key in front of it
		{"running", "", "", "", "wrong", false, "wants a key"},           // 401: the news is that we can't ask
	} {
		srv := gluetunServer(t, x.status, x.ip, x.region, x.country, x.key)
		src := &Source{App: App{Name: "vpn", Kind: "gluetun", URL: srv.URL}, Key: "secret"}
		f, err := NewFetcher([]*Source{src}, 2*time.Second, 1, nil)
		if err != nil {
			t.Fatal(err)
		}
		w := &raw{r: collector.Raw{}}
		f.phase1(context.Background(), src, w)
		gotErr := string(w.r["vpn/error.txt"])
		if x.wantErr == "" && (gotErr != "" || w.r["vpn/status.json"] == nil) {
			t.Errorf("%s/%s: error %q, status read %v", x.status, x.key, gotErr, w.r["vpn/status.json"] != nil)
		}
		if x.wantErr != "" && !strings.Contains(gotErr, x.wantErr) {
			t.Errorf("%s/%s: error %q, want %q", x.status, x.key, gotErr, x.wantErr)
		}
		if x.wantStatus && w.r["vpn/status.json"] != nil {
			var v gluetunStatus
			if err := json.Unmarshal(w.r["vpn/status.json"], &v); err != nil {
				t.Fatal(err)
			}
			if v.Status != x.status || v.PublicIP != x.ip {
				t.Errorf("read %+v", v)
			}
		}
		srv.Close()
	}
}

func TestGluetunSpeaksForItself(t *testing.T) {
	files := func(v gluetunStatus) map[string][]byte {
		b, _ := json.Marshal(v)
		return map[string][]byte{"status.json": b}
	}
	up := &AppState{}
	if err := parseGluetun(up, files(gluetunStatus{Status: "running", PublicIP: "38.9.12.4", Region: "New Jersey", Country: "US"})); err != nil {
		t.Fatal(err)
	}
	if len(up.Stats) != 2 || up.Stats[0].Value != "up · US" || !strings.Contains(up.Stats[1].Value, "38.9.12.4") || len(up.Issues) != 0 {
		t.Errorf("up: %+v", up)
	}
	down := &AppState{}
	if err := parseGluetun(down, files(gluetunStatus{Status: "stopped"})); err != nil {
		t.Fatal(err)
	}
	if len(down.Stats) != 1 || down.Stats[0].Value != "stopped" || len(down.Issues) != 1 || !strings.Contains(down.Issues[0].Message, "somewhere else") {
		t.Errorf("down: %+v", down)
	}
}
