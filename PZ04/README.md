# ПЗ 4. CRUD задач с chi

Петров Павел Константинович, ЭФМО-01-26, 23.12.2026.

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+.

Данные хранятся в памяти. При перезапуске список очищается.

## Запуск

```powershell
go mod download
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`.

```powershell
curl.exe -i -X GET "http://127.0.0.1:8080/health"
'{"title": "Go"}' | curl.exe -i -X POST "http://127.0.0.1:8080/api/tasks" --json '@-'
curl.exe -i -X GET "http://127.0.0.1:8080/api/tasks"
curl.exe -i -X GET "http://127.0.0.1:8080/api/tasks/1"
'{"title": "SQL", "done": true}' | curl.exe -i -X PUT "http://127.0.0.1:8080/api/tasks/1" --json '@-'
curl.exe -i -X DELETE "http://127.0.0.1:8080/api/tasks/1"
curl.exe -i -X GET "http://127.0.0.1:8080/api/tasks/1"
curl.exe -i -X GET "http://127.0.0.1:8080/api/tasks/x"
'{}' | curl.exe -i -X POST "http://127.0.0.1:8080/api/tasks" --json '@-'
```
