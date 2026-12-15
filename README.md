# Vacancy Tracker

A lightweight command-line application for managing job vacancies, built with Go.

Vacancy Tracker allows users to maintain a local collection of job opportunities, validate vacancy data, prevent duplicate entries, and quickly identify the highest-paying positions.

## Features

- **Add vacancies** — create new vacancy records with company name, grade, and salary.
- **List vacancies** — display all saved vacancies.
- **Top vacancies** — show the highest-paying vacancies.
- **Input validation** — validate required fields, salary values, and supported grades.
- **Duplicate prevention** — reject vacancies that have the same company, grade, and salary.
- **JSON persistence** — store vacancy data in a local JSON file.
- **Data restoration** — automatically load previously saved vacancies on startup.
- **Graceful error handling** — display user-friendly error messages without terminating the application when an invalid command is entered.

## Tech Stack

- **Language:** Go 1.22+
- **Standard library:**
    - `encoding/json` — JSON serialization and deserialization.
    - `os` and `path/filepath` — file system operations.
    - `context` — context propagation.
    - `errors` — error wrapping and inspection.
    - `sort` — sorting vacancies by salary.
    - `strings` and `strconv` — command parsing and input processing.

## Project Structure

```text
vacancy-tracker/
├── cmd/
│   └── vacancy-tracker/
│       └── main.go
├── internal/
│   ├── app/
│   │   └── service.go
│   ├── cli/
│   │   └── cli.go
│   ├── repository/
│   │   └── repository.go
│   ├── storage/
│   │   └── json.go
│   └── vacancy/
│       └── model.go
├── data/
│   └── vacancies.json
├── go.mod
├── .gitignore
└── README.md
```

## Architecture

The application follows a layered structure with clear separation of responsibilities.

| Package | Responsibility |
|---|---|
| `cmd/vacancy-tracker` | Application entry point and dependency initialization. |
| `internal/vacancy` | Vacancy domain model and validation rules. |
| `internal/repository` | Repository interface defining the storage contract. |
| `internal/storage` | JSON-based implementation of the repository interface. |
| `internal/app` | Application services and business logic. |
| `internal/cli` | Command parsing, user input, and terminal output. |

The application service depends on the repository interface rather than a concrete storage implementation. This keeps business logic independent of the persistence mechanism.

## Getting Started

### Prerequisites

- Go 1.22 or later.

### Run the application

Clone the repository:

```bash
git clone <repository-url>
cd vacancy-tracker
```

Run the application:

```bash
go run ./cmd/vacancy-tracker
```

Build the application:

```bash
go build ./...
```

## CLI Commands

| Command | Description |
|---|---|
| `add <company> <grade> <salary>` | Add a vacancy. |
| `list` | Display all vacancies. |
| `top <N>` | Display the top N vacancies by salary. |
| `help` | Display available commands. |
| `exit` | Exit the application. |

### Adding a vacancy

Use the following format:

```text
add <company> <grade> <salary>
```

Supported grades:

- `junior`
- `middle`
- `senior`

Company names containing multiple words must use underscores instead of spaces.

Examples:

```text
add Google senior 450000
add Bank_of_America middle 350000
add Рога_и_Копыта senior 1000000
```

Underscores are automatically replaced with spaces before the vacancy is saved.

For example:

```text
Bank_of_America
```

is stored as:

```text
Bank of America
```

### Listing vacancies

```text
list
```

Displays all saved vacancies.

### Showing top vacancies

```text
top 3
```

Displays the three highest-paying vacancies in descending order of salary.

## Validation and Duplicate Prevention

Each vacancy is validated before being added.

The application checks that:

- The company name is not empty.
- The salary is a positive integer.
- The grade is one of the supported values.

The application also prevents duplicate vacancies.

A vacancy is considered a duplicate when all three fields match an existing record:

- Company name (case-insensitive comparison).
- Grade (case-insensitive comparison).
- Salary.

For example, adding `google senior 450000` when `Google senior 450000` already exists will be rejected.

A vacancy with the same company and grade but a different salary is treated as a separate record.

Invalid commands and duplicate entries produce user-friendly error messages. The application remains running, allowing the user to continue working.

## Data Persistence

Vacancies are stored locally in:

```text
data/vacancies.json
```

The application loads existing records on startup and saves changes after successful additions.

The JSON file is created automatically when saving data if the required directory does not exist.

## Design Principles

The project focuses on several core software engineering principles:

- **Separation of concerns** — each package has a clearly defined responsibility.
- **Dependency inversion** — application logic depends on an interface rather than a concrete storage implementation.
- **Encapsulation** — application state is managed by the service layer.
- **Explicit error handling** — errors are propagated, wrapped, and inspected using Go's standard error handling mechanisms.
- **Testability** — CLI input and output are abstracted through `io.Reader` and `io.Writer`.

## Future Improvements

Potential directions for extending the application:

- Unit and integration tests.
- Atomic JSON file writes.
- Vacancy identifiers and update/delete operations.
- Filtering and searching vacancies.
- Structured logging with `log/slog`.
- PostgreSQL storage implementation.
- HTTP API.

---

Vacancy Tracker is a Go project focused on clean package boundaries, interface-driven design, explicit error handling, and reliable local persistence.