# tracingapi

Данная библиотека содержит в себе интерфейс для использования распределенного трейсинга в Авито.

Данный репозиторий появился как форк [opentracing-go](https://github.com/opentracing/opentracing-go),
и на данный момент функции набор предоставляемых функций полностью идентичен оригинальному
репозиторию. Данное изменение поможет стандартизовать работу с трейсингом на уровне клиентов.

Стандартная реализация для данного интерфейса находится в репозитории 
[gl/tracingsdk](https://stash.msk.avito.ru/projects/GL/repos/tracingsdk/browse).

## Использование

Для корректной работы в начале необходимо зарегистрировать глобальную реализацию трейсера:
```go
import "go.avito.ru/gl/tracingapi"
import "go.avito.ru/gl/tracingsdk/config"

func main() {
    // Создание реализации трейсера. Обработка ошибок опущена.
    tracerConfig, _ := config.FromEnv()
    tracer, tracerCloser, _ := tracerConfig.NewTracer()
	defer func() { _ = tracerCloser.Close() }()

    // Далее методы пакета tracingapi будут обращаться к глобальному трейсеру.
    // В нем содержится логика по отправке телеметрии в точки приема данных.
	tracingapi.SetGlobalTracer(tracer)
}
```

Далее в программе необходимо создавать спаны из контекста:
```go
// Важно сохранить контекст, переданный при вызове API / async handler'а, если таковой имеется.
func handler(ctx context.Context, ...) {
    ...
    span, ctx := opentracing.StartSpanFromContext(ctx, "RemoveItem")
    defer span.Finish()

    span.SetTag("item_id", itemID)
    ...
}
```