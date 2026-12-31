package demo

import (
	"fmt"
	"path/filepath"

	"github.com/Bestbow35/rackward/internal/config"
)

// configYAML is the demo's whole configuration: short intervals so the
// script shows up within minutes, no login (it listens on loopback unless
// told otherwise), and one alert target that only writes to the log
// (what goes there: the recommended choices, set at the start).
const configYAML = `
server:
  listen: "127.0.0.1:8080"
  auth: none
log:
  level: info
# The lab's currency (Power page and Assets, M24).
power:
  currency: "€"
schedule:
  collectors: 30s
  checks: 20s
  health: 30s
  collector_timeout: 10s
  gone_after_cycles: 2
services:
  retry: 10s
  timeout: 5s
# The media stack (decision 0087): the guests of that name. MediaTransport answers for them.
# gluetun carries the downloader and cleanuparr reaps beside it (decision 0191); cleanuparr's db is written under the demo dir.
media:
  interval: 30s
  apps:
    - { name: seerr, kind: seerr, url: "http://10.10.1.36:5055", api_key: demo-seerr }
    - { name: sonarr, kind: sonarr, url: "http://10.10.1.41:8989", api_key: demo-sonarr }
    - { name: radarr, kind: radarr, url: "http://10.10.1.40:7878", api_key: demo-radarr }
    - { name: prowlarr, kind: prowlarr, url: "http://10.10.1.37:9696", api_key: demo-prowlarr }
    - { name: flaresolverr, kind: flaresolverr, url: "http://10.10.1.38:8191" }
    - { name: gluetun, kind: gluetun, url: "http://10.10.1.45:8000", sends_to: qbittorrent }
    - { name: qbittorrent, kind: qbittorrent, url: "http://10.10.1.39:8080" }
    - { name: cleanuparr, kind: cleanuparr, url: "http://10.10.1.46:11011" }
    - { name: fileflows, kind: fileflows, url: "http://10.10.1.55:19200" }
    - { name: plex, kind: plex, url: "http://10.10.1.13:32400", api_key: demo-plex }
    - { name: Discord bot, kind: custom, runs_on: bot-01, sends_to: seerr, icon: discord }
alerts:
  targets:
    demo-log: "logger://"
  group_wait: 15s
  recovery_wait: 1m
`

// Config is the demo configuration with its database under dir. No file or
// environment variable is read: the demo runs with no configuration at all.
func Config(dir string) (*config.Config, error) {
	res, err := config.Parse([]byte(configYAML), func(string) (string, bool) { return "", false })
	if err != nil {
		return nil, fmt.Errorf("demo config: %w", err)
	}
	c := res.Config
	c.Storage.Path = filepath.Join(dir, "rackward.db")
	if err := withCleanuparr(c, dir); err != nil {
		return nil, err
	}
	return c, nil
}

// withCleanuparr gives the demo its reaper (decision 0191): two small sqlite files under dir
// holding the strikes and the reap plan of a stack caught mid-download, written fresh each run.
func withCleanuparr(c *config.Config, dir string) error {
	for i := range c.Media.Apps {
		if c.Media.Apps[i].Kind != "cleanuparr" {
			continue
		}
		db := filepath.Join(dir, "cleanuparr")
		if err := writeCleanuparrDBs(db); err != nil {
			return fmt.Errorf("demo config: %w", err)
		}
		c.Media.Apps[i].DB = db
	}
	return nil
}
