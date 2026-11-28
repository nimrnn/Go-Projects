# GitHub Events Tracker

A simple command line interface (CLI) to fetch the recent activity of a GitHub user and display it in the terminal.

## Build

```bash
go build -o github-tracker
```

## Usage

```bash
./github-tracker -username <GitHub Username>
```

| Flag           | Description      |
| -------------- | ---------------- |
| `-username`    | GitHub username  |

### Examples

```bash
# Retrieve public events from 'nimrnn'
./github-tracker -username nimrnn
```

Users that do not exists will simply return `len(events) == 0` that means "no activities retrieved from the API"
