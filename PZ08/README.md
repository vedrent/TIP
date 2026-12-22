# ПЗ 8. Документы MongoDB

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+. Для локального стенда нужен Docker Compose v2.

Параметры MONGO_URI, MONGO_DB и HTTP_ADDR задайте через окружение. Значения по умолчанию приведены в .env.example. Если подключение отклонено, проверьте docker compose ps и порт 27018. При 409 измените заголовок, он уникален. Для чтения, изменения и удаления используйте id из ответа POST.

## Запуск

```powershell
go mod download
docker compose up -d --wait
go run ./cmd/api
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`. Для остановки стенда выполните docker compose down. Сохраните параметры подключения для следующего запуска.

Ожидаемые ответы по порядку — 201 с id, 200 со списком, 200 с документом, 200 с изменениями, 204 без тела и 404 после удаления.

```powershell
'{"title": "first", "content": "Go"}' | curl.exe -i -X POST "http://127.0.0.1:8080/api/v1/notes" --json '@-'
$id = Read-Host 'ObjectID из POST'
curl.exe -i -X GET "http://127.0.0.1:8080/api/v1/notes?limit=5&skip=0&q=first"
curl.exe -i -X GET "http://127.0.0.1:8080/api/v1/notes/$id"
'{"title": "edited"}' | curl.exe -i -X PATCH "http://127.0.0.1:8080/api/v1/notes/$id" --json '@-'
curl.exe -i -X DELETE "http://127.0.0.1:8080/api/v1/notes/$id"
curl.exe -i -X GET "http://127.0.0.1:8080/api/v1/notes/$id"
```
