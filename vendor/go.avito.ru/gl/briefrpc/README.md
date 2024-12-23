# briefrpc

Библиотека для создания инстансов клиента и сервера Brief.

## Установка

```shell
go get go.avito.ru/gl/briefrpc@latest
```

## Использование

### Базовое

Клиент:

```go
// go 1.21+
client, err := briefrpc.ClientFor[someservice.Service]()

// go 1.20 и ниже
client, err := briefrpc.ClientFor[someservice.Service, someservice.Client]()
```

Сервер:

```go
srv, err := briefrpc.NewServer(
    briefrpc.WithHandler(server.Method, methodHandler),	 // для каждого Brief API вашего приложения
)
```

### Рекомендуемое

Использование опций `WithRecommendedClientSettings` и `WithRecommendedServerSettings`
позволяет всегда инициализировать клиент или сервер в соответствии с текущими требованиями
платформы. Эти методы описывают обязательные зависимости клиента/сервера и устанавливают внутри
необходимые опции.

Клиент:

```go
settings := briefrpc.RecommendedClientSettings{
	// pass all fields here
}

client, err := briefrpc.ClientFor[someservice.Service](briefrpc.WithRecommendedClientSettings(settings))
```

Сервер:

```go
settings := briefrpc.RecommendedServerSettings{
    // pass all fields here
}

srv, err := briefrpc.NewServer(
    briefrpc.WithRecommendedServerSettings(settings),
    briefrpc.WithHandler(server.Method, methodHandler),	 // для каждого Brief API вашего приложения
)
```

### Примеры

См. примеры использования в директории [`example/`](./example). 

### Детали

Кодогенрация через `avito codegen` добавляет для каждого Brief клиента дополнительное описание,
называемое `Service`, например `wordcounter.Service`.

