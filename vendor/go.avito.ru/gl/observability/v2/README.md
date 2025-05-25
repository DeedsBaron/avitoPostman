# go.avito.ru/gl/observability/v2

Библиотека для работы со сквозным, кросс-сервисным контекстом.

Используя middleware ServerMW и ClientMW, контекст пробрасывается прозрачно.

Используйте Observer для получения значений из context.Context.

## X-Affinity

Для добавления заголовка в вызов клиента добавьте значение в контекст

```go
ID := "some string with ID"
ctx = observability.ContextWithAffinity(ctx, ID) // включает stickySession по ключу ID
res, err := cl.Count(ctx, &wordcounter.CountIn{Input: ID})
```

Полный пример см в [example/main.go](./example/main.go)