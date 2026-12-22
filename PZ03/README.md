# ПЗ 3. HTTP-сервер на net/http

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+.

PORT задаёт порт сервера. По умолчанию используется 8080. Состояние хранится в памяти.

## Запуск

```powershell
go mod download
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`.

```powershell
curl.exe -i -X GET "http://127.0.0.1:8080/health"
'{"title": "Go API"}' | curl.exe -i -X POST "http://127.0.0.1:8080/tasks" --json '@-'
curl.exe -i http://127.0.0.1:8080/tasks
curl.exe -i -X GET "http://127.0.0.1:8080/tasks?q=go"
curl.exe -i -X GET "http://127.0.0.1:8080/tasks/1"
'{}' | curl.exe -i -X POST "http://127.0.0.1:8080/tasks" --json '@-'
curl.exe -i -X GET "http://127.0.0.1:8080/tasks/abc"
curl.exe -i -X GET "http://127.0.0.1:8080/tasks/9999"
```
