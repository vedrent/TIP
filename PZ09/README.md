# ПЗ 9. Регистрация и вход с bcrypt

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+. Для локального стенда нужен Docker Compose v2.

APP_ADDR по умолчанию 127.0.0.1:8080. BCRYPT_COST от 10 до 16, по умолчанию 12. Схема создаётся при запуске.

## Запуск

```powershell
go mod download
$env:PGPASS = [guid]::NewGuid().ToString("N")
$env:DB_DSN = "postgres://postgres:$($env:PGPASS)@127.0.0.1:15409/tip9_test?sslmode=disable"
docker compose up -d --wait
$env:DEMO_PASSWORD=[guid]::NewGuid().ToString("N")
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`. Для остановки стенда выполните docker compose down. Сохраните параметры подключения для следующего запуска.

```powershell
$body=@{email="demo@example.com";password=[guid]::NewGuid().ToString("N")} | ConvertTo-Json
$body | curl.exe -i http://127.0.0.1:8080/auth/register --json '@-'
$body | curl.exe -i http://127.0.0.1:8080/auth/login --json '@-'
```
