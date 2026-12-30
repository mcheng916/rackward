# 0191 — Cleanuparr: a helper card beside the downloads

Status: accepted
Date: 2026-12-29
Amends: 0134 (custom apps), 0148 (the media journey)

## Context
Cleanuparr keeps stalled downloads honest: it strikes each one that stops moving and removes it when the strikes run out. As a custom app (0134) it was a green dot — Rackward could not say how many
downloads it was watching, when it will act, or that the strikes are readable at all. It answers only `/health`; its page needs a login of its own. What it knows sits in two sqlite databases.
The first cut folded its words onto the downloads card, and the card ended up carrying the downloader's speed, queue, stalls and another app's countdown at once — more than anyone reads.

## Decision
- **Cleanuparr is a media kind**, not a journey stop: it carries no requests of its own. It stands on **a card of its own, hanging above the downloads card** in all three views, joined there —
  what watches a station says so on its own card and with a short line (`cleans`) — a stub where it hangs above, not with more text on the station's.
- **The VPN in front of the downloader wraps its card.** A custom app whose edges only feed a downloader — gluetun carrying qBittorrent's traffic — is a *tunnel*: the download card is drawn
  inside a frame named for it, red when the tunnel is down. It is no longer a requester (decision 0134's custom app keeps its ask card only when it asks somewhere), so it can never be mistaken
  for a failing request connection — and a wrapper is where the app lives, not a stop on its way.
- **The download card speaks only for itself**: `3 downloading · ↓ 559 KiB/s` and, when it matters, `2 stalled`. The countdown and the dry run belong to the reaper's card.
- **What it reports comes from its own databases, read open read-only**: the strikes from one, the reap plan (max strikes, how often the cleaner runs) from the other. The folder is a new `db`
  setting, spelled as Rackward itself can see it — the same argument as a watcher's path — so Rackward needs the folder mounted into its own container, read-only, and nothing else of the reaper's.
- **Only its health comes over the address.** The `db` setting belongs to cleanuparr alone; a cleanuparr without one only loses its numbers, not its dot.
- **Dry run says so**: the reaper that only reports still counts what it would have removed, and the card warns `counts, not reaps` instead of promising a countdown.
- **The wait is counted in sweeps, not hours**: strikes are added on a schedule, so the promise is when the next sweep can end them — never later than the real thing.

## Not done, and why
- **A kind for gluetun.** It has no strikes to report — its whole story is whether it answers, which is what a custom app already says. It stays one (0134), drawn as the wrapper; Influence says what dies with it.
  - *Amended 2026-12-30:* custom could only say "something answers at :8000" — the control server answers even with the tunnel down. Gluetun is now a kind of its own: it reads `GET /v1/vpn/status` and `GET /v1/publicip/ip` (GET-only apikey role in Gluetun's `auth/config.toml`) and its `vpn`/`exit` stats ride the frame — `gluetun · United States` when up, red `gluetun down` with the reason in the tooltip when the container lives but the tunnel does not. The frame goes round the whole card even when the card is tall (Tracks drew it round the head only), the place name rides in the same green a good stat wears, and Open on an app named only inside docker (`http://gluetun:8091`) lands on the host serving the page — a browser has no idea what `gluetun` is.
- **Reading the reaper's log.** Rackward could count what it has removed this week; the databases keep no such history worth the query yet.
- **Retrying on the user's behalf.** Rackward reads; acting stays cleanuparr's.

## Consequences
- `media_source` gains a `db` column, and an edit of it refetches at once.
- A cleanuparr whose databases sit on the NAS but not in Rackward's mount shows `unchecked`, which says exactly what is missing.
- A stall is legible across two cards: qBittorrent counts it, the reaper's card says when the next sweep ends it, and the frame around the downloads says which VPN carries it.
