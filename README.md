# Vacancy Tracker

A lightweight CLI application for managing job vacancies, built with Go.

Vacancy Tracker allows users to add job listings, browse saved vacancies, and retrieve the highest-paying opportunities. All data is persisted locally in a JSON file and automatically restored on startup.

## Features

- **Add vacancies** with company name, seniority level, and salary.
- **List vacancies** in insertion order.
- **Rank vacancies** by salary and retrieve the top N results.
- **Validate input** and report field-specific errors.
- **Persist data** in a local JSON file.
- **Restore state** automatically on application startup.
- **Handle errors gracefully** without terminating the application on invalid user input.

## Tech Stack

- **Language:** Go
- **Data serialization:** `encoding/json`
- **Persistence:** Local filesystem (`os`)
- **Core concepts:** Interfaces, structs, slices, methods, and sorting
- **Error handling:** Wrapped errors, `errors.Is`, `errors.As`, and `errors.Join`
- **Context management:** `context.Context`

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

### Architecture

The application follows a layered structure with clear separation of concerns.

| Package | Responsibility |
|---|---|
| `cmd/vacancy-tracker` | Application entry point and dependency wiring |
| `internal/vacancy` | Domain model and validation rules |
| `internal/repository` | Storage abstraction |
| `internal/storage` | JSON-based persistence implementation |
| `internal/app` | Application services and business logic |
| `internal/cli` | Command parsing and terminal interaction |

The application service depends on the `Repository` interface rather than a concrete storage implementation. This keeps business logic independent of persistence details and allows alternative storage backends to be introduced without changing the service layer.

## Getting Started

### Prerequisites

- Go 1.22 or later

### Clone the repository

```bash
git clone <REPOSITORY_URL>
cd vacancy-tracker
```

### Run the application

```bash
go run ./cmd/vacancy-tracker
```

### Build the application

```bash
go build ./cmd/vacancy-tracker
```

### Verify all packages

```bash
go build ./...
```

## CLI Usage

The application supports the following commands:

| Command | Description |
|---|---|
| `add <company> <grade> <salary>` | Add a new vacancy |
| `list` | Display all saved vacancies |
| `top <N>` | Display the N highest-paying vacancies |
| `help` | Display available commands |
| `exit` | Exit the application |

Company names must be a single word. Supported grades are `junior`, `middle`, and `senior`. Salary must be a positive integer.

### Example

```text
> add Ozon middle 250000
Vacancy added successfully.

> add Yandex senior 400000
Vacancy added successfully.

> add VK junior 180000
Vacancy added successfully.

> list

Company              Grade          Salary
----------------------------------------------
Ozon                 middle         250000
Yandex               senior         400000
VK                   junior         180000

> top 2

Company              Grade          Salary
----------------------------------------------
Yandex               senior         400000
Ozon                 middle         250000

> exit
Goodbye!
```

## Data Persistence

Vacancies are stored in:

```text
data/vacancies.json
```

The application loads existing records on startup and persists changes whenever a new vacancy is added.

If the data file does not exist, the application starts with an empty collection and creates the required directory when saving the first record.

## Design Principles

- **Separation of concerns:** Domain logic, application services, storage, and CLI interaction are isolated into dedicated packages.
- **Dependency inversion:** Business logic relies on an interface rather than a concrete persistence implementation.
- **Explicit error handling:** Errors are wrapped with contextual information and support inspection through Go's standard error-handling APIs.
- **Testability:** CLI input and output are abstracted through `io.Reader` and `io.Writer`.
- **Encapsulation:** The application service owns the in-memory vacancy collection and exposes operations rather than its internal state.

## Future Improvements

Potential extensions include:

- Unit and integration tests.
- Atomic file writes to improve persistence reliability.
- Vacancy IDs and update/delete operations.
- Filtering by company, grade, or salary range.
- Structured logging with `log/slog`.
- PostgreSQL storage implementation.
- HTTP API for remote access.

---

**Vacancy Tracker** is a Go project focused on clean package boundaries, interface-driven design, explicit error handling, and reliable local persistence.