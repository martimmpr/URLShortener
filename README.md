# URL Shortener

Basic URL shortening service developed in Go with PostgreSQL.

## How to run
```bash
cp .env.example .env

docker-compose up -d

go run main.go
```

Access `http://localhost:8080`

## Tech Stack
- Go + Gin
- PostgreSQL + GORM
- HTML/CSS/JavaScript