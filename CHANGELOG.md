# История изменений go-kit

## Невыпущенные изменения

- В [logger](logger/CHANGELOG.md) добавлены недостающие контрольные суммы в `go.sum`.
- В рабочем пространстве используется Go 1.27.5. Команда
  [`make check`](README.md#проверка-проекта) проверяет модули вместе и по отдельности.

## Релизы от 2026-12-20

- **[config/v0.9.1](config/CHANGELOG.md)**. Генератор `mk` оставляет в комментариях
  числовые параметры без значения по умолчанию. Пересоздайте `Makefile.env`,
  если в нём есть пустые присваивания таким параметрам.
- **[server/http/v0.3.0](server/http/CHANGELOG.md)**. Лимит чтения тела POST
  в байтах задаётся через `--http.max_body_bytes` или `HTTP_MAX_BODY_BYTES`.
  По умолчанию лимит отключён. При превышении обработчик получает
  `*http.MaxBytesError` и может вернуть HTTP 413 в формате своего API.

## Релизы от 2026-12-19

- **[config/v0.9.0](config/CHANGELOG.md)**. Если приложение передаёт в `Open`
  пустой срез аргументов, флаги процесса больше не читаются. Чтобы читать
  `os.Args[1:]`, вызовите `Open(&cfg)`. Новая функция `ExitCode` и функция
  `Close` учитывают ошибки завершения, объединённые через `errors.Join`.
- **[slogger/v0.18.0](slogger/CHANGELOG.md)**. Для независимого логгера
  используйте `New` и вызывайте возвращённую функцию закрытия. Для логгера
  по умолчанию добавлен `Close`. Повторный `Setup` закрывает предыдущий
  файл журнала. Исправлены паники при обработке атрибутов.

## Релизы от 2026-12-14

При обновлении проверьте, как приложение использует эти функции.

- **[config/v0.8.0](config/CHANGELOG.md)**. `Defaults` сохраняет заданные значения
  и заполняет группы по указателю. Генератор учитывает повторные `default`
  и группы с `nil`-указателем. В `ItemDef` появились поля `Defaults` и `EnvDelim`.
  Если создаёте `ItemDef` в коде, указывайте имена полей.
- **[server/http/v0.2.1](server/http/CHANGELOG.md)**. При включённом ETag первая
  запись фиксирует заголовки. Попытка записать тело после статуса 101, 204
  или 304 сразу возвращает `http.ErrBodyNotAllowed`.
- **[server/grpc/v0.1.2](server/grpc/CHANGELOG.md)**. Обновлены зависимости
  `golang.org/x/net`, `x/sys` и `x/text`.
- **[observability/v0.4.2](observability/CHANGELOG.md)**. Обновлены зависимости
  NATS, `compress`, `x/net` и `x/crypto`. Изменения в коде приложения не требуются.
- **config/v0.7.0**. Если нужны значения из окружения, используйте `Open`. Функция
  `Defaults` теперь применяет только теги `default` к нулевым полям.
  Перегенерируйте шаблоны Makefile и Markdown для вложенных групп.
  При перезаписи файла `SaveJSON` создаёт новый файл с правами `0600`.
- **server/v0.18.1**. Если остановка воркера сопровождается другой ошибкой,
  `IsExpectedShutdown` вернёт `false`. Проверьте обработку таких ошибок при выходе.
- **server/http/v0.2.0**. Удалены поле `TLSConfig.NoCheckCertificate` и флаг
  `--http.tls.no-check`. Уберите их из кода и параметров запуска. Для настройки
  HTTPS и mTLS можно передать `*tls.Config` через `WithTLSConfig`.
  При включённом ETag задавайте статус до первого `Write`.
  Даже пустая запись фиксирует статус 200, если код ещё не задан.
- **ver/v0.11.0**. Проверяйте `err` перед результатом сравнения версий. Например,
  ответ HTTP 503 теперь вернёт ошибку даже при корректной пустой ленте.

## История по модулям

У каждого модуля своя нумерация версий. Например, тег `server/v0.18.0`
относится к `server`. Для HTTP и gRPC используются отдельные теги.

| История модуля | Формат тега |
|---|---|
| [config](config/CHANGELOG.md) | `config/vX.Y.Z` |
| [server](server/CHANGELOG.md) | `server/vX.Y.Z` |
| [server/http](server/http/CHANGELOG.md) | `server/http/vX.Y.Z` |
| [server/grpc](server/grpc/CHANGELOG.md) | `server/grpc/vX.Y.Z` |
| [slogger](slogger/CHANGELOG.md) | `slogger/vX.Y.Z` |
| [observability](observability/CHANGELOG.md) | `observability/vX.Y.Z` |
| [ver](ver/CHANGELOG.md) | `ver/vX.Y.Z` |
| [logger](logger/CHANGELOG.md) (устарел) | `logger/vX.Y.Z` |
