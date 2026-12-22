# ПЗ 15. Модульные тесты

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+.

Проверяйте границы диапазонов, ошибки, независимость случаев и покрытие от 70%. Сервис использует тестовую реализацию UserRepo.

## Запуск

```powershell
go mod download
go test ./...
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`.

```powershell
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```
