# ПЗ 1. Установка и настройка окружения Go

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+.

В cmd/server находится точка входа. APP_PORT по умолчанию равен 8080. Для сборки выполните go build -o helloapi.exe ./cmd/server и запустите .\helloapi.exe.

## Запуск

```powershell
go mod download
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`.

```powershell
curl.exe -i -X GET "http://127.0.0.1:8080/hello"
curl.exe -i -X GET "http://127.0.0.1:8080/user"
curl.exe -i -X GET "http://127.0.0.1:8080/user"
curl.exe -i -X GET "http://127.0.0.1:8080/health"
```
