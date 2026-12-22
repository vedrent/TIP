# ПЗ 10. Авторизация с JWT

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+.

APP_PORT по умолчанию 8080. Для двух демонстрационных ролей используется один временный пароль. Пара JWT действует 15 минут и 7 суток соответственно. Повторный refresh отклоняется до перезапуска процесса.

## Запуск

```powershell
go mod download
$env:JWT_SECRET=[guid]::NewGuid().ToString("N")
$env:DEMO_PASSWORD=[guid]::NewGuid().ToString("N")
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`.

```powershell
$base = 'http://127.0.0.1:8080/api/v1'
foreach ($role in 'admin','user') {
 $body = @{email="$role@example.com";password=$env:DEMO_PASSWORD} | ConvertTo-Json
 $pair = $body | curl.exe -s "$base/login" --json '@-' | ConvertFrom-Json
 $h = "Authorization: Bearer $($pair.access)"
 curl.exe -i "$base/me" -H $h
 curl.exe -i "$base/admin/stats" -H $h
 curl.exe -i "$base/users/1" -H $h
 @{refresh=$pair.refresh} | ConvertTo-Json | curl.exe -s "$base/refresh" --json '@-' | ConvertFrom-Json | Out-Null
}
```
