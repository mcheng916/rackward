# 0191 — Cleanuparr: the reaper rides on the downloads card

Status: accepted
Date: 2026-12-29
Amends: 0134 (custom apps), 0148 (the media journey)

## Context
Cleanuparr keeps stalled downloads honest: it strikes each one that stops moving and removes it when the strikes run out. As a custom app (0134) it was a green dot — Rackward could not say how many
downloads it was watching, when it will act, or that the strikes are readable at all. It answers only `/health`; its page needs a login of its own. What it knows sits in two sqlite databases.

## Decision
- **Cleanuparr is a media kind**, not a journey stop: it carries no requests of its own. Like FlareSolverr on the search card (0148), it rides on the card of what it serves — the downloads card —
  showing how many it is watching and when it will reap the worst: `3 stalled · cleanuparr reaps in 5h 15m`.
- **What it reports comes from its own databases, read open read-only**: the strikes from one, the reap plan (max strikes, how often the cleaner runs) from the other. The folder is a new `db`
  setting, spelled as Rackward itself can see it — the same argument as a watcher's path — so Rackward needs the folder mounted into its own container, read-only, and nothing else of the reaper's.
- **Only its health comes over the address.** The `db` setting belongs to cleanuparr alone; a cleanuparr without one only loses its numbers, not its dot.
- **Dry run says so**: the reaper that only reports still counts what it would have removed, and the card warns instead of promising a countdown.
- **The wait is counted in sweeps, not hours**: strikes are added on a schedule, so the promise is when the next sweep can end them — never later than the real thing.

## Not done, and why
- **A kind for gluetun.** It has no strikes to report — its whole story is whether it answers, which is what a custom app already says. It stays one (0134), and Influence says what dies with it.
- **Reading the reaper's log.** Rackward could count what it has removed this week; the databases keep no such history worth the query yet.
- **Retrying on the user's behalf.** Rackward reads; acting stays cleanuparr's.

## Consequences
- `media_source` gains a `db` column, and an edit of it refetches at once.
- A cleanuparr whose databases sit on the NAS but not in Rackward's mount shows `unchecked`, which says exactly what is missing.
- The downloads card is where a stall is now fully legible: qBittorrent counts it, cleanuparr says when it ends, and Influence says the VPN carries it.
