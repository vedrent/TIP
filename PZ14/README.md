# ПЗ 14. Оптимизация SQL

Windows, PowerShell, Go 1.25.5 с автоматическим выбором версии по go.mod, curl.exe 7.82+. Для локального стенда нужен Docker Compose v2.

Для первого измерения используйте пустую учебную БД. Затем остановите API, примените indexes.sql, задайте BASELINE=0 и POOL=8 и повторите запуск. В первом режиме сравнивайте offset=40000 и ids, во втором before=10001 и те же ids. Поиск по слову доступен через q.

## Запуск

```powershell
go mod download
$env:PGPASS = [guid]::NewGuid().ToString("N")
$env:DATABASE_URL = "postgres://postgres:$($env:PGPASS)@127.0.0.1:15414/tip14_test?sslmode=disable"
docker compose up -d --wait
Get-Content schema.sql | docker compose exec -T db psql -U postgres -d tip14_test
Get-Content seed.sql | docker compose exec -T db psql -U postgres -d tip14_test
$env:POOL="2"
$env:BASELINE="1"
go run ./cmd/server
```

## Проверка

Для проверки кода выполните go fmt ./..., go vet ./..., go build ./... и `go test ./...`. Для остановки стенда выполните docker compose down. Сохраните параметры подключения для следующего запуска.

```powershell
curl.exe -i http://127.0.0.1:8080/api/v1/notes?offset=40000
curl.exe -i http://127.0.0.1:8080/api/v1/notes?before=10001
curl.exe -i http://127.0.0.1:8080/api/v1/notes?ids=1,2,3
```

Нагрузочный тест требует Python 3. После запуска приложения выполните python load.py before, затем после оптимизации python load.py after. В каждом режиме используются восемь клиентов, 32 запроса для разогрева и 240 для замера. Вывод содержит RPS, p95 и p99 в мс и процент ошибок.
