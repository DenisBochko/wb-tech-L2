# Task L2.9

## Решение находится [здесь](pkg/unpacker/unpacker.go)
- Корректно распаковывает строку
- Обрабатывает escape-последовательности вида `\`
- Корректно обрабатывает ошибки
- Проходит статический анализ

## Запуск [тестов](pkg/unpacker/unpacker_test.go)
```bash
go test -v ./...
```

## Ручное тестирование [main.go](cmd/main.go)
```bash
go run ./cmd/main.go
```

## Запуск [линтера](.golangci-lint.yml)
```bash
golangci-lint run ./... --config=.golangci-lint.yml
```