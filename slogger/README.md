# go-kit/slogger

[![Go Reference][ref1]][ref2]
 [![GitHub Release][gr1]][gr2]
 [![GitHub license][gl1]][gl2]

[ref1]: https://pkg.go.dev/badge/github.com/LeKovr/go-kit/slogger.svg
[ref2]: https://pkg.go.dev/github.com/LeKovr/go-kit/slogger
[gr1]: https://img.shields.io/github/v/tag/Lekovr/go-kit?filter=slogger/*
[gr2]: https://github.com/LeKovr/go-kit/releases?q=slogger&expanded=true
[gl1]: https://img.shields.io/github/license/LeKovr/go-kit.svg
[gl2]: https://github.com/LeKovr/go-kit/blob/master/LICENSE

## Глобальный логгер

`Setup` настраивает `slog.Default()`. При пустом `Format` по умолчанию
используется JSON, а при `Debug: true` включается текстовый формат.

```go
if err := slogger.Setup(slogger.Config{Destination: "app.log"}, nil); err != nil {
    return err
}
defer slogger.Close()

slog.Info("service started", "source", "api")
```

Если передать `io.Writer` вторым аргументом, он имеет приоритет над
`Destination` и остаётся у вызывающего кода. Если оба параметра пусты,
логгер пишет в stderr.

При повторном `Setup` пакет закрывает ранее открытый им файл. Если новый
файл открыть не удалось, прежний логгер и его уровень сохраняются.
`Close` закрывает файл и переключает вывод на stderr, если этот логгер
по-прежнему установлен глобально. Завершите работу с сохранёнными ссылками
на файловый логгер до его замены или закрытия.

`LogLevelSet` задаёт уровень глобального логгера. Если отладочные записи
уже включены, `LogLevelSwitch` устанавливает INFO. Иначе он включает DEBUG.

## Независимый логгер

`New` возвращает `*slog.Logger` с собственным уровнем и функцию закрытия.
Вызовы `Setup`, `LogLevelSet` и `LogLevelSwitch` на него не влияют.

```go
logger, closeLog, err := slogger.New(slogger.Config{
    Format:      "text",
    TimeFormat:  "15:04:05",
    Destination: "worker.log",
}, nil)
if err != nil {
    return err
}
defer closeLog()

logger.Info("worker started", "id", 42)
```

Функцию `closeLog` можно вызывать повторно. Она закрывает только файл,
который открыл сам `New`. Для тестов можно передать `&bytes.Buffer{}`.

`TimeFormat` задаёт формат времени для текстовых записей в терминале,
файле и буфере. JSON сохраняет стандартный формат времени `slog`.
Для отключения времени в обоих форматах используйте `slogger.TimeDisableKey`.
`slogger.ErrAttr(nil)` возвращает пустой атрибут, который `slog` пропускает.

## Scope логов

Для [OpenTelemetry instrumentation scope](https://opentelemetry.io/docs/specs/otel/common/mapping-to-non-otlp/#instrumentationscope)
передайте в `WithScope` глобальный или независимый логгер.

```go
logger := slogger.WithScope(slog.Default(), "module")

logger.DebugContext(ctx, "request sent")
```
