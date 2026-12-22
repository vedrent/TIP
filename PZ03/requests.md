```powershell
curl.exe -i -X GET "http://127.0.0.1:8080/health"
'{"title": "Go API"}' | curl.exe -i -X POST "http://127.0.0.1:8080/tasks" --json '@-'
curl.exe -i http://127.0.0.1:8080/tasks
curl.exe -i -X GET "http://127.0.0.1:8080/tasks?q=go"
curl.exe -i -X GET "http://127.0.0.1:8080/tasks/1"
'{}' | curl.exe -i -X POST "http://127.0.0.1:8080/tasks" --json '@-'
curl.exe -i -X GET "http://127.0.0.1:8080/tasks/abc"
curl.exe -i -X GET "http://127.0.0.1:8080/tasks/9999"
```
