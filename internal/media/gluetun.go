// gluetun is the VPN tunnel a downloader sits behind (decision 0191). Whether its container runs is not the news —
// the news is whether the tunnel itself is up and where it comes out. Its control server answers both, read-only;
// newer Gluetuns put a key in front of it (an X-API-Key header when api_key is set), and a route Rackward never calls.

// changed version: rewritten in Go for Rackward's media collector.

package media

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Bestbow35/rackward/internal/collector/httpx"
)

// gluetunStatus: what Rackward wants from the control server's two reads — is the tunnel running, and where does it exit.
type gluetunStatus struct {
	Status   string `json:"status"`    // running | stopped
	PublicIP string `json:"public_ip"` // the address the world sees; empty when the tunnel isn't up
	Region   string `json:"region"`    // the city the exit is in, when Gluetun knows it
	Country  string `json:"country"`   // two letters
}

// gluetun reads the tunnel's state. A failed status read is the app being down (error.txt), like every other kind's
// first endpoint; the exit read is a nicety — without it the status alone still speaks.
func (f *Fetcher) gluetun(ctx context.Context, s *Source, w *raw) {
	var out gluetunStatus
	body, err := httpx.Get(ctx, s.client, s.base()+"/v1/vpn/status")
	if err != nil {
		var se *httpx.StatusError
		if errors.As(err, &se) && se.Code == http.StatusUnauthorized {
			w.put(s.Name+"/error.txt", []byte("the control server wants a key (401): give Rackward's role the GET routes in Gluetun's auth config"))
			return
		}
		w.put(s.Name+"/error.txt", []byte(err.Error()))
		return
	}
	if err := json.Unmarshal(body, &out); err != nil || out.Status == "" {
		w.put(s.Name+"/error.txt", []byte("didn't say the VPN status"))
		return
	}
	if body, err := httpx.Get(ctx, s.client, s.base()+"/v1/publicip/ip"); err == nil {
		var ip gluetunStatus
		if json.Unmarshal(body, &ip) == nil {
			out.PublicIP, out.Region, out.Country = ip.PublicIP, ip.Region, ip.Country
		}
	}
	b, _ := json.Marshal(out)
	w.put(s.Name+"/status.json", b)
}

// parseGluetun says what the tunnel is doing. Up is the control server answering; a stopped tunnel is the news
// the downloads behind it would want shouted: they are not on the internet right now.
func parseGluetun(st *AppState, files map[string][]byte) error {
	return decode(files, "status.json", &gluetunStatus{}, func(v *gluetunStatus) {
		up := v.Status == "running"
		where := v.Country
		if where == "" {
			where = v.Region
		}
		switch {
		case up && where != "":
			st.Stats = append(st.Stats, Stat{Label: "vpn", Value: "up · " + where})
		case up:
			st.Stats = append(st.Stats, Stat{Label: "vpn", Value: "up"})
		default:
			st.Stats = append(st.Stats, Stat{Label: "vpn", Value: v.Status})
			st.Issues = append(st.Issues, Issue{Level: "warning", Source: "gluetun", Message: "the tunnel is " + v.Status + " — what downloads behind it comes out somewhere else, or nowhere"})
		}
		if up && v.PublicIP != "" {
			st.Stats = append(st.Stats, Stat{Label: "exit", Value: v.exit()})
		}
	})
}

// gluetunExit names the tunnel for a tooltip: the exit address is the whole point of asking.
func (v gluetunStatus) exit() string {
	if v.PublicIP == "" {
		return ""
	}
	if v.Region != "" {
		return v.PublicIP + " · " + v.Region
	}
	return v.PublicIP
}
