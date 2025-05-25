# DEPRECATED

Данный модуль находится в состоянии deprecated. 

Используйте [tracingsdk/tracewrap](https://stash.msk.avito.ru/projects/GL/repos/tracingsdk/browse).

## Инициализация

Заменяем инициализацию OpenTracing-клиента из бойлерплейта на новую в `main.go`:

```go
// Opentracing by Jaeger
tracerCloser, err := tracing.Init(
 tracing.WithLogger(ctx, log), // опционально, добавит логирование ошибок OpenTracing'а
 tracing.WithMetrics(stats),   // опционально, добавит стандартные метрики OpenTracing'а
)
if err != nil {
 log.Error(log.WithError(ctx, err), "Unable to init opentracing")
 return failExitCode
}
defer func() { _ = tracerCloser.Close() }()
```

## Создание спанов

### Кастомные спаны в любых функциях в коде

```go
func DoSomething(ctx context.Context, ...) (*SomeResult, error) {
 // можно создать имя спана через хэлпер
 spanName := tracing.BuildSpanName("some-package", "DoSomething")
 span, ctx := tracing.StartSpanFromContext(ctx, spanName)

 // или просто прокинуть название спана или его части в вызов создания спана
 span, ctx := tracing.StartSpanFromContext(ctx, "some-package", "DoSomething")

 // или вообще ничего не передавать и брать имя из рантайма по названию вызова
 span, ctx := tracing.StartSpanFromContext(ctx)

 // не забываем завершить его в конце исполнения функции
 defer span.Finish()

 // можно к спану добавлять свои теги
 span.SetTag("someTag", "someValue")

 // ваш код здесь
}
```

### RPC-ручки

```go
func (c *client) DoSomething(ctx context.Context, ...) (*SomeResult, error) {
 spanName := tracing.BuildSpanName("service-some-client", "DoSomething")
 span, ctx := tracing.StartSpanFromContext(ctx, spanName)
 defer span.Finish()

 // ваш код здесь
}
```

### Стандартные HTTP-запросы

```go
func (c *client) DoSomething(ctx context.Context, req *http.Request, ...) (*http.Response, error) {
 span, ctx := tracing.StartSpanFromHTTPRequest(ctx, req)
 defer span.Finish()

 // ваш код здесь
}
```

### Взаимодействие с Observer

```go
func (c *client) DoSomething(ctx context.Context, ...) (*SomeResult, error) {
 o := observability.New()
 // забираем готовый спан из контекста, если его нет - будет автоматом создан новый
 span := o.Span(ctx)
 defer span.Finish()

 // ваш код здесь
}
```
