# ПЗ 7. Кэширование в Redis

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+. Для локального стенда нужен Docker Compose v2.

Ключ живёт 10 секунд. Повторите /get через 11 секунд для проверки 404. Redis доступен только на 127.0.0.1:16379.

## Запуск

```powershell
go mod download
docker compose up -d --wait
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`. Для остановки стенда выполните docker compose down. Сохраните параметры подключения для следующего запуска.

```powershell
curl.exe -i -X GET "http://127.0.0.1:8080/set?key=test&value=hello"
curl.exe -i -X GET "http://127.0.0.1:8080/get?key=test"
curl.exe -i -X GET "http://127.0.0.1:8080/ttl?key=test"
curl.exe -i -X GET "http://127.0.0.1:8080/get?key=test"
curl.exe -i -X GET "http://127.0.0.1:8080/ttl?key=test"
```
