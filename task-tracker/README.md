# Task Tracker

A small command-line task manager written in Go. Tasks are saved to a JSON file
(`tasks.json` by default), so they persist between runs.

## Build

```bash
go build -o task-tracker
```

## Usage

```bash
./task-tracker -action <add|edit|delete|list> [flags]
```

| Flag           | Description                                                  |
| -------------- | ------------------------------------------------------------ |
| `-action`      | What to do: `add`, `edit`, `delete`, or `list` (required)    |
| `-description` | Task description (required for `add`)                        |
| `-status`      | Task status: `todo` (default) or `done`                      |
| `-id`          | Task ID (required for `edit` and `delete`)                   |
| `-file`        | Path to the JSON storage file (default `tasks.json`)         |

### Examples

```bash
# Add a task (status defaults to "todo")
./task-tracker -action add -description "Buy milk"

# Add a task that is already done
./task-tracker -action add -description "Ship project" -status done

# List all tasks
./task-tracker -action list

# List only done tasks
./task-tracker -action list -status done

# Update a task's status and/or description
./task-tracker -action edit -id 1 -status done
./task-tracker -action edit -id 1 -description "Buy oat milk"

# Delete a task
./task-tracker -action delete -id 2
```

New tasks get an auto-incremented ID and `CreatedAt`/`UpdatedAt` timestamps
(RFC 3339). The JSON file is created automatically on first use, so you can start
with no setup.
