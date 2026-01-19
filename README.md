# Resilient Scatter-Gather Gateway

API Gateway, который агрегирует данные из трёх внутренних сервисов c SLA 200 мс и стратегией деградации для не‑критичных зависимостей.

## Требования из ТЗ
1. **Параллельный fan-out** в User, Permissions и VectorMemory.
2. **Жёсткий SLA 200 мс** на ответ клиенту.
3. **Degradation Strategy** — если VectorMemory не успевает или падает, клиент получает `200 OK`, но без контекста (`degraded=true`).
4. **Критичные сервисы** (User, Permissions) при ошибке/таймауте приводят к `500`.

## Архитектура
```
internal/
├── domain/                 # Entities (User, Permissions, Summary)
├── gateway/                # Бизнес-логика агрегации
│   ├── aggregator.go       # SLA, fan-out, деградация
│   └── aggregator_test.go  # Табличные тесты (testify)
├── adapter/mock/           # Моки сервисов (time.Sleep + отказоустойчивость)
└── transport/http/
    ├── handler/summary.go  # HTTP handler (API Gateway)
    └── dto/summary.go      # DTO для ответа/ошибок
cmd/gateway/main.go         # Entrypoint c graceful shutdown
```

## Запуск
```bash
go run ./cmd/gateway
```
Endpoint:
```
curl http://localhost:8080/chat/summary | jq
```

## Тесты
```bash
go test ./...
```
`internal/gateway/aggregator_test.go` использует табличный набор кейсов + `testify` (`assert/require`).

## Настройка SLA
В `cmd/gateway/main.go` константа `sla` задаёт таймаут. В проде это может быть вынесено в конфиг.
