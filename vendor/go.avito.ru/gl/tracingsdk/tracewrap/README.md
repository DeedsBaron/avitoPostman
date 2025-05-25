# Tracing

Модуль для упрощенной инициализации трейсинга в Go репозиториях.

Используется как замена
[gl/observability/v2/tracing](https://stash.msk.avito.ru/projects/GL/repos/observability/browse/v2/tracing).

## Инициализация

Заменяем инициализацию OpenTracing-клиента из бойлерплейта на новую в `main.go`:

```go
import "go.avito.ru/gl/tracingsdk/tracewrap"

func main() {
    // ...
    tracerCloser, err := tracewrap.Init(
        tracewrap.WithLogger(ctx, log), // опционально, добавит логирование ошибок OpenTracing'а
        tracewrap.WithMetrics(stats),   // опционально, добавит стандартные метрики OpenTracing'а
    )
    if err != nil {
        log.Error(log.WithError(ctx, err), "unable to init tracing")
        return failExitCode
    }

    defer func() { _ = tracerCloser.Close() }() // сохранит события при завершении программы
}
```
