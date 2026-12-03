# Relational CRUD and User Management with Go

Project files transcribed and organized from the uploaded Session 12 practical module.

## Requirements
- Go 1.22+
- MySQL/MariaDB running in XAMPP
- Existing `db_school` database and `students` table from the previous module

## Setup
1. Open phpMyAdmin and run `database.sql` against the existing `db_school` database.
   **Warning:** the script truncates `students` and replaces its `major` column with `major_id`.
2. Confirm MySQL is available at `127.0.0.1:3306` with user `root` and an empty password. If not, update the DSN in `db.go` and `cmd/seedadmin/main.go`.
3. From this directory run:
   ```sh
   go mod tidy
   go run ./cmd/seedadmin
   ```
4. The seed command creates the initial account:
   - Username: `admin`
   - Password: `admin123`
5. Delete `cmd/seedadmin` after creating the account, as recommended by the module.
6. Start the web app:
   ```sh
   go run .
   ```
7. Open http://localhost:8080.

## Project structure
- `main.go`: templates, routes, web server
- `db.go`: database connection and MySQL error helper
- `auth.go`: in-memory sessions and middleware
- `handlers_students.go`: student JOIN, create, edit, delete
- `handlers_auth.go`: login and logout
- `handlers_users.go`: admin user management
- `cmd/seedadmin/main.go`: one-time initial admin creator
- `templates/`: HTML templates
- `database.sql`: database preparation script

## Notes
- Sessions are stored in memory and are lost when the server restarts.
- This is a teaching example. Before production use, add HTTPS/Secure cookies, CSRF protection, POST-only delete, login rate limiting, and persistent sessions.
- The deliberately unsafe SQL injection demonstration from the PDF is intentionally not included in the runnable application. Do not deploy unsafe SQL construction.
