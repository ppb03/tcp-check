# TCP Port Check
*Тестовое задание*

Утилита для проверка статуса TCP-порта на указанном IP-адресе. Программа предоставляет HTTP-сервер, который принимает POST-запросы с указанными IP и портом и возвращает результат проверки в формате JSON.

# Установка и запуск

1. Склонируйте исходники программы:
```bash
git clone https://github.com/ppb03/tcp-check.git && cd tcp-check
```

2. Соберите и программу:
```bash
go build -o tcp-check main.go && ./tcp-check
```

3. Пример запроса (посредством curl):
```bash
# Linux / MacOS
curl -X POST http://localhost:8080/tcp-check \
	-H "Content-Type: application/json" \
	-d '{"ip": "google.com", "port":80}'
```

```powershell
# Windows
curl.exe -X POST http://localhost:8080/tcp-check ` 
   -H "Content-Type: application/json" `  
   -d '{\"ip\":\"google.com\",\"port\":80}' 
```
   