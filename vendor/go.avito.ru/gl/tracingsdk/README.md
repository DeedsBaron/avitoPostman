# tracingsdk

Данная библиотека хранит в себе имплементацию трейсера, соответствующую интерфейсу библиотеки 
[gl/tracingapi](https://stash.msk.avito.ru/projects/GL/repos/tracingapi/browse).

gl/tracingsdk появилась как форк [jaeger-client-go](https://github.com/jaegertracing/jaeger-client-go/tree/master), 
откуда мы будем постепенно удалять неиспользуемые и deprecated функции.

В данной библиотеке сосредоточена внутренняя работа со спанами: их хранение в памяти, работа
с протоколом отправки и конфигурация приемника спанов.

## Использование

Подключение трейсера выглядит следующим образом:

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
