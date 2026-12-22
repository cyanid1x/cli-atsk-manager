# Daily Tasks — Go CLI Task Manager

A lightweight, dependency-free command-line task manager written in Go. It tracks daily tasks from your terminal and persists them locally as JSON in your operating system's user configuration directory.

---

## Features

- **Add tasks** tagged automatically with today's date (`YYYY-MM-DD`).
- **List today's tasks** for focused daily tracking, or **list all tasks** across dates.
- **Mark tasks as done** (`[x]`) by task ID.
- **Delete tasks** by task ID.
- **Safe local persistence** using atomic temporary-file writes, duplicate-ID prevention, and graceful empty/corrupt file handling.
- **Zero external dependencies** — built entirely with the Go standard library.

---

## Project Structure & Workflow

```text
.
├── main.go       # Application entry point; passes CLI arguments to run() and handles exit codes
├── commands.go   # CLI command router and business logic (add, list, done, delete, help)
├── task.go       # Task data model (ID, Title, Date, Done)
├── storage.go    # JSON load/save layer with atomic writes and ID/corruption safeguards
└── go.mod        # Go module definition (Go 1.20+)
```

### How It Works (End-to-End Workflow)

1. **Startup (`main.go`)**: Reads command-line arguments (`os.Args[1:]`) and delegates execution to `run(args)`. Any error prints to `stderr` and exits with status code `1`.
2. **Configuration Resolution (`commands.go`)**: Resolves the OS-specific user config folder via `os.UserConfigDir()` and targets `daily-tasks/tasks.json`:
   - **Windows:** `%AppData%\daily-tasks\tasks.json`
   - **macOS:** `~/Library/Application Support/daily-tasks/tasks.json`
   - **Linux:** `~/.config/daily-tasks/tasks.json`
3. **Loading State (`storage.go`)**:
   - If `tasks.json` does not exist or is empty, initializes a fresh store starting at ID `1`.
   - Parses existing tasks from JSON and ensures `NextID` is always greater than the highest existing task ID.
   - Reports a clear file path error if the JSON file is malformed.
4. **Executing Tasks (`commands.go`)**:
   - `add`: Joins and trims title arguments, assigns `NextID` and today's date (`YYYY-MM-DD`), appends the task, and increments `NextID`.
   - `list`: Prints tasks formatted as `<ID> [<status>] <YYYY-MM-DD> <Title>`. Filters to today's date unless `all` is passed.
   - `done`: Finds the task matching `<id>` and sets `Done = true`.
   - `delete`: Finds the task matching `<id>` and removes it from the slice.
   - `help`: Displays usage instructions when called explicitly or with no arguments.
5. **Atomic Saving (`storage.go`)**: Whenever tasks are modified (`add`, `done`, `delete`), data is pretty-printed to `tasks.json.tmp` and atomically renamed to `tasks.json` so an interrupted write never corrupts existing tasks.

---

## Prerequisites

- [Go 1.20+](https://go.dev/dl/) installed and available on your `PATH`.

---

## Installation & Build

Clone the repository and enter the project directory:

```bash
git clone https://github.com/cyanid1x/cli-atsk-manager.git
cd cli-atsk-manager
```

Run directly with Go:

```bash
go run . help
```

Or compile a standalone executable:

```powershell
# Windows
go build -o daily-tasks.exe .

# macOS / Linux
go build -o daily-tasks .
```

---

## Commands & Usage

| Command | Description | Example |
| :--- | :--- | :--- |
| `add <title>` | Add a new task for today | `go run . add "Buy groceries"` |
| `list` | List tasks created today | `go run . list` |
| `list all` | List all tasks across all dates | `go run . list all` |
| `done <id>` | Mark a task as completed | `go run . done 1` |
| `delete <id>` | Permanently remove a task | `go run . delete 1` |
| `help` | Show usage summary | `go run . help` |

### Example Walkthrough

```text
$ go run . add "Buy groceries"
Saved.

$ go run . add "Finish Go project"
Saved.

$ go run . list
1 [ ] 2026-12-22 Buy groceries
2 [ ] 2026-12-22 Finish Go project

$ go run . done 1
Saved.

$ go run . list
1 [x] 2026-12-22 Buy groceries
2 [ ] 2026-12-22 Finish Go project

$ go run . delete 2
Saved.

$ go run . list all
1 [x] 2026-12-22 Buy groceries
```

---

## Data Format (`tasks.json`)

Tasks are stored in human-readable JSON:

```json
{
  "next_id": 3,
  "tasks": [
    {
      "id": 1,
      "title": "Buy groceries",
      "date": "2026-12-22",
      "done": true
    },
    {
      "id": 2,
      "title": "Finish Go project",
      "date": "2026-12-22",
      "done": false
    }
  ]
}
```
