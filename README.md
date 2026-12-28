# gopg (go project generator)

**English** | [Bahasa Indonesia](README.id.md)

A simple CLI tool to generate a Go backend project skeleton

## Installation

Install directly from GitHub:
```bash
go install github.com/ex-enryuu/gopg@latest
```

Or clone the repository, then install the program:
```bash
git clone https://github.com/ex-enryuu/gopg.git
cd gopg
go install
```

`go install` puts the program in Go's bin folder (usually `%USERPROFILE%\go\bin` on Windows), make sure that folder is in your `PATH` environment variable

## Usage

### Create a basic project
Move to the folder where you want the project to be created, then run:
```bash
gopg init <project-name>
```
Example:
```bash
gopg init be-example
```

### Create a project with a database
```bash
gopg init <project-name> --db postgres
```
Don't forget to fill in the database connection in `.env` before running the project. Currently available databases:
- postgres

### Add a module
Run from inside the project folder:
```bash
gopg add <module>
```
Example:
```bash
gopg add user
```

## Generated project

### Project structure
```
be-example/
├── api/
│   └── user/             (only with `add`)
│       ├── controller/
│       ├── entity/
│       ├── interfaces/
│       ├── model/
│       ├── repository/
│       └── service/
├── config/
│   └── database.go       (only with `--db`)
├── constants/
├── helper/
├── sql/                  (only with `--db`)
├── .env
├── .env.example
├── .gitignore
├── go.mod
└── main.go
```

### Folder purpose

#### From `init`

| Folder | Purpose |
| --- | --- |
| `api/` | all modules, one folder per feature |
| `config/` | infrastructure setup, such as the database connection |
| `constants/` | fixed values used in many places |
| `helper/` | shared helper functions, such as reading `.env` |
| `sql/` | SQL scripts such as `CREATE TABLE` (only with `--db`) |

#### From `add`

| Folder | Purpose |
| --- | --- |
| `controller/` | receives requests and sends responses |
| `service/` | business logic |
| `repository/` | database queries |
| `entity/` | structs that represent database tables |
| `model/` | structs for API requests and responses |
| `interfaces/` | interfaces for services and repositories |

### Running the project
After the project is created, `go mod tidy` and `go fmt` run automatically. The generated project can be run right away:
```bash
cd <project-name>
go run .
```

## Notes
Empty folders contain a `.gitkeep` file so they are still included when pushed to a Git repository. You can delete it once the folder has other files
