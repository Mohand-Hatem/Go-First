<p align="center"><img src="https://raw.githubusercontent.com/egonelbre/gophers/master/.thumb/vector/superhero/lifting-1TB.png" width="220" alt="Muscle gopher lifting 1TB"></p>

<h1 align="center">💪 Task Management API 🐹</h1>

<p align="center"><b>A gopher that lifts your tasks, so you don't have to.</b></p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white" alt="Go 1.27">
  <img src="https://img.shields.io/badge/Gin-HTTP-008ECF" alt="Gin">
  <img src="https://img.shields.io/badge/PostgreSQL-GORM-4169E1?logo=postgresql&logoColor=white" alt="PostgreSQL with GORM">
  <img src="https://img.shields.io/badge/bugs-probably-orange" alt="bugs: probably">
</p>

A REST API for managing tasks, written in Go. I'm building it to learn Go backend development, one feature at a time.

## <img src="https://raw.githubusercontent.com/egonelbre/gophers/master/icon/emoji/gopher-heart-eyes.png" width="32" alt=""> Stack

- [Go](https://go.dev/) 1.27
- [Gin](https://github.com/gin-gonic/gin) for HTTP
- [GORM](https://gorm.io/) with PostgreSQL
- [golang-migrate](https://github.com/golang-migrate/migrate) for database migrations
- [Air](https://github.com/air-verse/air) for live reload

## <img src="https://raw.githubusercontent.com/egonelbre/gophers/master/icon/emoji/gopher-thinking.png" width="32" alt=""> Project structure

```text
cmd/api/            application entry point
internal/config/    database connection
internal/handler/   HTTP handlers and request types
internal/model/     data models
internal/routes/    route registration
migrations/         SQL migrations
```

## <img src="https://raw.githubusercontent.com/egonelbre/gophers/master/icon/emoji/gopher-trying-hard.png" width="32" alt=""> Getting started

You need Go and PostgreSQL installed. The commands below are for PowerShell.

1. Clone the repository.

   ```powershell
   git clone https://github.com/Mohand-Hatem/Go-First.git
   cd Go-First
   ```

2. Create the database.

   ```powershell
   createdb -U postgres task_management
   ```

3. Create your `.env` file, then put your database password in it.

   ```powershell
   Copy-Item .env.example .env
   ```

4. Install the tools.

   ```powershell
   go install github.com/air-verse/air@latest
   go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   ```

5. Run the migrations.

   ```powershell
   $db = (Get-Content .env | Select-String '^DATABASE_URL=').Line.Substring(13)
   migrate -path migrations -database $db up
   ```

6. Start the server.

   ```powershell
   air
   ```

🎉 The API runs on `http://localhost:8080`. Air loads `.env` for you. If you use `go run ./cmd/api` instead, set `DATABASE_URL` in your shell first.

## <img src="https://raw.githubusercontent.com/egonelbre/gophers/master/icon/emoji/gopher-mind-blown.png" width="32" alt=""> Endpoints

| Method | Path         | Description                  |
| ------ | ------------ | ---------------------------- |
| GET    | `/health`    | Check that the API is up     |
| GET    | `/tasks`     | List all tasks               |
| GET    | `/tasks/:id` | Get one task                 |
| POST   | `/tasks`     | Create a task                |
| PUT    | `/tasks/:id` | Replace a task               |
| PATCH  | `/tasks/:id` | Update only the fields sent  |
| DELETE | `/tasks/:id` | Delete a task                |

### Request body

| Field         | Type    | POST     | PUT      | PATCH    |
| ------------- | ------- | -------- | -------- | -------- |
| `title`       | string  | required | required | optional, not empty |
| `description` | string  | optional | optional | optional |
| `completed`   | boolean | ignored  | optional, defaults to `false` | optional |

### Example

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/tasks -ContentType "application/json" -Body '{"title":"Learn Go","description":"Read about interfaces"}'
```

Response (`201 Created`):

```json
{
  "success": true,
  "data": {
    "id": 1,
    "title": "Learn Go",
    "description": "Read about interfaces",
    "completed": false
  }
}
```

<img src="https://raw.githubusercontent.com/egonelbre/gophers/master/icon/emoji/gopher-confused.png" width="32" alt=""> **Sent something silly?** Errors return `success: false` with a `message`, using status `400`, `404` or `500`.

## <img src="https://raw.githubusercontent.com/egonelbre/gophers/master/icon/emoji/gopher-facepalm.png" width="32" alt=""> Not done yet

- Automated tests
- Authentication (JWT and bcrypt)
- Docker Compose setup

---

<p align="center"><img src="https://raw.githubusercontent.com/egonelbre/gophers/master/.thumb/animation/gopher-dance-long-3x.gif" width="160" alt="Dancing gopher"></p>

<p align="center">Made with ☕ and a lot of <code>if err != nil</code></p>

<p align="center"><sub>Gophers by <a href="https://github.com/egonelbre/gophers">egonelbre/gophers</a> (CC0). The Go gopher was designed by Renee French.</sub></p>
