# Todo Scheduler on Go

A web application for managing a TODO list with support for recurring tasks, implemented in Go. It allows users to add, edit, delete, complete tasks, and set repetition rules such as daily, yearly, weekly, and monthly schedules.

## Implemented Features

- **Simple SQLite Database** (`scheduler.db`)
- **REST API Endpoints**:
  - `/api/task` (CRUD operations)
  - `/api/tasks` (list tasks)
  - `/api/task/done` (mark task as done)
  - `/api/nextdate` (calculate next date)
  - `/api/signin` (authentication)
- **Task Repetition Rules**:
  - `d` — every N days
  - `y` — yearly
  - `w` — specific weekdays
  - `m` — specific days of the month
- **Task Search** by date or text
- **JWT Authentication** using a password from the `TODO_PASSWORD` environment variable
- **Docker Support** for containerized deployment

## Project Files
- The `tests` directory contains tests to verify the implemented API.
- The `web` directory contains frontend files.

## Local Setup Instructions

1. Clone the repository and navigate to the project directory:
git clone <repository-url>
cd todo-scheduler</repository-url>
text2. Set environment variables:
export TODO_PORT=7540
export TODO_DBFILE=./scheduler.db
export TODO_PASSWORD=your_secure_password
text- `TODO_PORT`: Port for the server (default: 7540).
- `TODO_DBFILE`: Path to the SQLite database file (default: `./scheduler.db`).
- `TODO_PASSWORD`: Password for JWT authentication.

3. Install dependencies:
go mod tidy
text4. Run the server:
go run main.go
text5. Open in browser: [http://localhost:7540](http://localhost:7540)

## Running Tests

Ensure the server is running in the background on port 7540 (or as defined in `TODO_PORT`), then:
go test ./tests
Configuration in `tests/settings.go`
Update the following variables as needed:
var Port = "7540"          // Match the server port
var DBFile = "../scheduler.db" // Path to the database file
var Token = ""             // Insert JWT token if authentication is enabled
var Search = true          // Enable search functionality
var FullNextDate = true    // Enable full next date calculation


- No modifications to tests are required beyond setting these variables.

## Building and Running with Docker

1. Build the Docker image:
docker build -t todo-scheduler:latest .

2. Run the container:
docker run -d -p 7540:7540 -v $(pwd)/scheduler.db:/app/scheduler.db --name todo-scheduler-container todo-scheduler:latest

-p 7540:7540: Maps port 7540 on the host to the container.
-v $(pwd)/scheduler.db:/app/scheduler.db: Mounts the local database file (create an empty scheduler.db if it doesn't exist).
On Windows, replace $(pwd) with the absolute path (e.g., C:/path/to/scheduler.db).
Check container status: docker ps.
3. Access the application in browser: http://localhost:7540
4. Stop and remove the container (optional):
docker stop todo-scheduler-container
docker rm todo-scheduler-container


## Authentication
If the TODO_PASSWORD environment variable is set, users will first see a login form (/login.html).

To obtain a JWT token:
curl -X POST http://localhost:7540/api/signin -H "Content-Type: application/json" -d '{"password": "your_secure_password"}'

Use the returned token for authenticated API requests.

Notes

Requires Go 1.21+ and the modernc.org/sqlite driver.
Ensure port 7540 is free, or adjust TODO_PORT accordingly.