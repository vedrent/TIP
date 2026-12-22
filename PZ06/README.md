# ПЗ 6. Связи моделей в GORM

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+. Для локального стенда нужен Docker Compose v2.

AutoMigrate создаёт пользователей, заметки, теги и таблицу связей.

## Запуск

```powershell
go mod download
$env:PGPASS = [guid]::NewGuid().ToString("N")
$env:DB_DSN = "postgres://postgres:$($env:PGPASS)@127.0.0.1:15406/tip6_test?sslmode=disable"
docker compose up -d --wait
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`. Для остановки стенда выполните docker compose down. Сохраните параметры подключения для следующего запуска.

```powershell
'{"name": "Demo", "email": "demo@example.com"}' | curl.exe -i -X POST "http://127.0.0.1:8080/users" --json '@-'
'{"title": "Go", "content": "API", "userId": 1, "tags": ["go", "sql"]}' | curl.exe -i -X POST "http://127.0.0.1:8080/notes" --json '@-'
curl.exe -i -X GET "http://127.0.0.1:8080/notes/1"
```
