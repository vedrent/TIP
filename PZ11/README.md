# ПЗ 11. Проектирование Notes API

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+.

Обработчики передают данные сервису core. Репозиторий хранит заметки в памяти.

## Запуск

```powershell
go mod download
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`.

```powershell
'{"title": "first", "content": "Go"}' | curl.exe -i -X POST "http://127.0.0.1:8080/api/v1/notes" --json '@-'
curl.exe -i -X GET "http://127.0.0.1:8080/api/v1/notes?limit=5&skip=0&q=first"
curl.exe -i -X GET "http://127.0.0.1:8080/api/v1/notes/1"
'{"title": "edited"}' | curl.exe -i -X PATCH "http://127.0.0.1:8080/api/v1/notes/1" --json '@-'
curl.exe -i -X DELETE "http://127.0.0.1:8080/api/v1/notes/1"
curl.exe -i -X GET "http://127.0.0.1:8080/api/v1/notes/1"
```
