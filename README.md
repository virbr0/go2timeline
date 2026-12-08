# Go2Timeline

A fast forensic super-timeline tool. Inspired by [Plaso/log2timeline](https://github.com/log2timeline/plaso), written in Go then refined like a fine pickled cucumber in order to improve DFIR workflow. 


---

## Step 0: Just Grab the Binary (wow, very brave)

If you place trust in my Claude vibe-coded binaries (you really shouldn't), you can skip all the build steps and just download the pre-built release:

```bash
# Linux x86_64
curl -L https://github.com/virbr0/go2timeline/releases/latest/download/go2timeline-v0.1.0-linux-amd64.tar.gz | tar xz

# Linux ARM64
curl -L https://github.com/virbr0/go2timeline/releases/latest/download/go2timeline-v0.1.0-linux-arm64.tar.gz | tar xz

# Then just run it
./go2timeline-linux-amd64 -o timeline.db /path/to/evidence
```

No Go, no compiler, no build step. Just raw, unverified binaries from the internet. Living dangerously. If you prefer NOT to run random spicy binaries, continue reading.

---

## Step 1: Get Go

You need Go 1.22+ installed. If you don't have it:

```bash
# macOS
brew install go

# Linux (Arch btw)
sudo pacman -S go

# Linux (Debian/Ubuntu)
sudo apt install golang-go

# Or just grab it from https://go.dev/dl/
```

You also need a C compiler (gcc/clang) because one of the dependencies (SQLite) needs it. You probably already have one. If not:

```bash
# macOS — it comes with Xcode command line tools
xcode-select --install

# Linux
sudo apt install build-essential   # Debian/Ubuntu
sudo pacman -S base-devel          # Arch
```

## Step 2: Build the Thing

Clone it and build the three binaries:

```bash
git clone https://github.com/virbr0/go2timeline.git
cd go2timeline

# Consider reviewing the source then build all three tools
go build -o go2timeline ./cmd/go2timeline
go build -o go2sort ./cmd/go2sort
go build -o go2info ./cmd/go2info
```

You now have three binaries sitting right there. No pip, no venv, no Docker, no tears, only dreams.

## Step 3: Point It at Some Evidence

```bash
# Basic — just throw a folder at it
./go2timeline -o timeline.db /path/to/evidence

# With a hostname (so every event row says what machine it came from)
./go2timeline -hostname "WORKSTATION-42" -o timeline.db /path/to/evidence

# Auto-detect hostname from the evidence itself (reads /etc/hostname etc.)
./go2timeline -o timeline.db /mnt/disk-image

# Source files are in a specific timezone (syslog, dpkg, etc. have no TZ info)
./go2timeline -timezone "UTC" -o timeline.db /path/to/evidence
./go2timeline -timezone "Asia/Hong_Kong" -o timeline.db /path/to/evidence
./go2timeline -timezone "America/New_York" -o timeline.db /path/to/evidence
```

Preprocessing (hostname/OS/timezone detection) is on by default. If `-timezone` is set, timestamps from formats without embedded timezone info (syslog, dpkg, apache, etc.) are reinterpreted as local to the source machine and stored as UTC. Formats that already carry timezone info (RFC3339, Chrome/WebKit epoch, etc.) are unaffected.

It'll chew through the files, match them against all parsers, and dump everything into a SQLite database, hopefully.

## Step 4: Get Your Timeline Out

```bash
# ADX-ready JSONL (every row has a Hostname column, ready to ingest)
./go2sort -f adx timeline.db > timeline.jsonl

# Plain JSON lines
./go2sort -f jsonl timeline.db > timeline.jsonl

# CSV
./go2sort -f csv timeline.db > timeline.csv

# Classic log2timeline CSV format (if you're used to that)
./go2sort -f l2tcsv timeline.db > timeline.csv
```

## Step 5: Filter Stuff (Optional)

Don't want 300K events? Filter it:

```bash
# Only events from a time range
./go2sort -start 2024-01-01T00:00:00Z -end 2024-02-01T00:00:00Z timeline.db

# Only syslog events
./go2sort -parser syslog timeline.db

# Only browser history
./go2sort -data-type "chrome:history:page_visited" timeline.db

# Search for a string
./go2sort -contains "admin" timeline.db

# Combine them
./go2sort -f adx -parser syslog -contains "failed" -limit 1000 timeline.db
```

## Step 6: ADX Ingestion (If That's Your Thing)

Get the Kusto commands to create the table:

```bash
./go2sort kusto-schema
```

This prints the `.create table` and `.create ingestion json mapping` commands. Paste them into your ADX cluster, then ingest the JSONL file. Every row has a `Hostname` column.

## Step 7: Inspect What You Got

```bash
./go2info timeline.db
```

Shows you event count, which parsers matched, what data types were found.

---

## What It Parses (70 Parsers)

| Category | Parsers |
|----------|---------|
| **System logs** | syslog, systemd_journal, utmp/wtmp, utmpx, asl, selinux, dpkg, apt_history |
| **Shell history** | bash_history, zsh_history, fish_history, viminfo |
| **Web servers** | apache_access, apache_error, postgresql, vsftpd |
| **Browsers** | chrome_history, chrome_cookies, chrome_autofill, firefox_history, firefox_cookies, firefox_downloads, safari, opera |
| **macOS** | fseventsd, macos_knowledgec, macos_tcc, macos_notes, spotlight, bsm, cups_ipp, airport, bluetooth, time_machine, install_history, and more |
| **Cloud** | cloudtrail, azure_activity, azure_appgw, gcp_log, m365_audit |
| **Containers** | docker_config, docker_logs, docker_layer, cri |
| **Binary formats** | systemd_journal, bsm, asl, cups_ipp, fseventsd, utmp, utmpx |
| **Other** | bodyfile, evtx, filestat, jsonl, chrome_cache, firefox_cache |

## Flags Cheat Sheet

**go2timeline:**

| Flag | What It Does |
|------|-------------|
| `-o timeline.db` | Output file (default: timeline.db) |
| `-w 8` | Number of worker threads (default: all your CPUs) |
| `-p syslog,utmp` | Only use specific parsers (comma-separated) |
| `-r=false` | Don't recurse into subdirectories |
| `-hostname "NAME"` | Set hostname on every event |
| `-timezone "US/Eastern"` | Source timezone for formats without TZ info (default: UTC) |
| `-preprocess=false` | Disable auto-detect hostname/OS/timezone (on by default) |
| `-log-level debug` | Verbose logging |

**go2sort:**

| Flag | What It Does |
|------|-------------|
| `-f adx` | Output format: adx, jsonl, csv, l2tcsv |
| `-o out.jsonl` | Output file (default: stdout) |
| `-start`, `-end` | Time range filter (RFC3339) |
| `-parser syslog` | Filter by parser name (comma-separated) |
| `-data-type X` | Filter by data type (comma-separated) |
| `-contains "text"` | Search in messages/filenames |
| `-limit 1000` | Max events to output |

## Direct SQLite Access

The timeline is just a SQLite database. You can query it directly:

```bash
sqlite3 timeline.db "SELECT COUNT(*) FROM events"
sqlite3 timeline.db "SELECT * FROM events WHERE parser_name='utmp' LIMIT 10"
sqlite3 timeline.db "SELECT parser_name, COUNT(*) as cnt FROM events GROUP BY parser_name ORDER BY cnt DESC"
```

---
## License

Apache-2.0
