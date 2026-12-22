# ПЗ 2. Структура проекта Go

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+.

В cmd/myapp запускается internal/app. Пакет utils пишет метод, путь и адрес клиента.

## Запуск

```powershell
go mod download
go run ./cmd/myapp
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`.

```powershell
curl.exe -i -X GET "http://127.0.0.1:8080/"
curl.exe -i -X GET "http://127.0.0.1:8080/ping"
```
