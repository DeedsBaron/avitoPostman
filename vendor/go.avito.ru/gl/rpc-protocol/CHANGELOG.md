# Changelog

[log format](https://keepachangelog.com/en/1.0.0/)

## [1.3.0] - 2021-01-12

### Added

- `IsTimeout(err error) bool` function to check if the provided error is a timeout

## [1.2.0] - 2020-06-20

### Added

- `Client` interface's `Method` function now accepts `nfr interface{}`
  parameter for non-functional requirements
- More documentation
- Go module

## [1.1.0] - 2019-12-26

### Removed

- Вынесены в gl/observability функции для работы с контекстом.

## [1.0.1] - 2019-12-26

### Added

- Возможность добавить в контекст заголовки для opentracing'а
