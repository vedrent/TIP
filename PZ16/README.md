# ПЗ 16. Интеграционные тесты

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+. Для локального стенда нужен Docker Compose v2.

Только выделенный PostgreSQL на порту 15416. Тесты применяют schema.sql во временной схеме каждого соединения и удаляют данные при закрытии. Без TEST_DSN интеграционные тесты пропускаются.

## Запуск

```powershell
go mod download
$env:PGPASS = [guid]::NewGuid().ToString("N")
$env:DATABASE_URL = "postgres://postgres:$($env:PGPASS)@127.0.0.1:15416/tip16_test?sslmode=disable"
docker compose up -d --wait
Get-Content schema.sql | docker compose exec -T db psql -U postgres -d tip16_test
$env:TEST_DSN=$env:DATABASE_URL
go test -count=1 -v ./integration
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`. Для остановки стенда выполните docker compose down. Сохраните параметры подключения для следующего запуска.

```powershell
curl.exe -i http://127.0.0.1:8080/notes
curl.exe -i http://127.0.0.1:8080/notes/1
```
