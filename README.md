# go-loglint

Линтер для проверки лог‑сообщений в `log/slog` и `go.uber.org/zap`, совместимый с golangci-lint через плагин.

## Правила
- Сообщения начинаются со строчной буквы.
- Сообщения только на английском языке.
- Сообщения без спецсимволов и эмодзи (разрешены только буквы, цифры и пробелы).
- Сообщения не содержат потенциально чувствительные данные (по ключевым словам и простым признакам).

## Сборка плагина

```bash
go build -buildmode=plugin -o loglint.so ./plugin
```

## Подключение к golangci-lint

Пример `.golangci.yml`:

```yaml
linters:
  disable-all: true
  enable:
    - loglint

linters-settings:
  custom:
    loglint:
      path: ./loglint.so
      description: "Log message rules"
      settings:
        check-lowercase: true
        check-english: true
        check-symbols: true
        check-sensitive: true
        sensitive-patterns:
          - password
          - token
          - api_key
```

Запуск:

```bash
golangci-lint run
```

## Тесты

```bash
go test ./...
```
