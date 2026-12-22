# ПЗ 5. PostgreSQL и database/sql

Петров Павел Константинович, ЭФМО-01-26, 23.12.2026.

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+. Для локального стенда нужен Docker Compose v2.

Пул ограничен десятью соединениями. Скрипт создаёт таблицу задач.

## Запуск

```powershell
go mod download
$env:PGPASS = [guid]::NewGuid().ToString("N")
$env:DATABASE_URL = "postgres://postgres:$($env:PGPASS)@127.0.0.1:15405/tip5_test?sslmode=disable"
docker compose up -d --wait
Get-Content schema.sql | docker compose exec -T db psql -U postgres -d tip5_test
go run .
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`. Для остановки стенда выполните docker compose down. Сохраните параметры подключения для следующего запуска.

```powershell
docker compose exec db psql -U postgres -d tip5_test -c "SELECT * FROM tasks;"
```
