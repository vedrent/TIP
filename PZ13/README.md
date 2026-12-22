# ПЗ 13. Профилирование Go

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+.

Параметр fast=1 выбирает итеративный алгоритм. При записи CPU-профиля отправляйте запросы /work из второго окна.

## Запуск

```powershell
go mod download
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`.

```powershell
go test -bench=. -benchmem ./internal/work
curl.exe http://127.0.0.1:8080/work
curl.exe http://127.0.0.1:8080/work?fast=1
curl.exe -o cpu.prof http://127.0.0.1:8080/debug/pprof/profile?seconds=6
curl.exe -o heap.prof http://127.0.0.1:8080/debug/pprof/heap
go tool pprof -top cpu.prof
go tool pprof -top -alloc_space heap.prof
```
