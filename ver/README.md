# go-kit/ver

[![Go Reference][ref1]][ref2]
 [![GitHub Release][gr1]][gr2]
 [![GitHub license][gl1]][gl2]

[ref1]: https://pkg.go.dev/badge/github.com/LeKovr/go-kit/ver.svg
[ref2]: https://pkg.go.dev/github.com/LeKovr/go-kit/ver
[gr1]: https://img.shields.io/github/v/tag/Lekovr/go-kit?filter=ver/*
[gr2]: https://github.com/LeKovr/go-kit/releases?q=ver&expanded=true
[gl1]: https://img.shields.io/github/license/LeKovr/go-kit.svg
[gl2]: https://github.com/LeKovr/go-kit/blob/master/LICENSE

## Назначение

Пакет сравнивает версию приложения с заголовком первой записи в ленте
`releases.atom` репозитория. При несовпадении версий он пишет сообщение
в лог на уровне INFO, при ошибке проверки — на уровне WARN.

## Использование

Для фоновой проверки достаточно вызвать `go ver.Check(repo, version)`.
Поддерживаются HTTP(S) и адреса вида `git@github.com:org/app.git`.

Чтобы получить результат и управлять временем ожидания, передайте контекст.

```go
ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
defer cancel()
ok, err := ver.CheckContext(ctx, repo, version)
```

| Результат | Значение |
|---|---|
| `true, nil` | Версии совпадают или лента пуста |
| `false, nil` | Версии различаются |
| `false, err` | Запрос завершился с ошибкой, HTTP-статус отличается от 200 или не удалось разобрать ленту |

`ver.IsCheckOk(repo, version)` выполняет ту же проверку с фоновым контекстом.
Для собственного HTTP-клиента используйте `ver.CheckWithClient(ctx, client, repo, version)`.
По умолчанию используется `http.DefaultClient`. Если у клиента не задан таймаут,
проверка ограничена 10 секундами. Более ранний срок завершения контекста сохраняется.
