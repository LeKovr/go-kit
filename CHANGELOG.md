# История изменений go-kit

## Невыпущенные изменения

- [config](config/CHANGELOG.md) сохраняет заданные значения при применении
  `Defaults` и учитывает повторные значения при генерации конфигурации.
- [server/http](server/http/CHANGELOG.md) фиксирует заголовки при первой
  записи с ETag и сразу сообщает о запрете тела ответа.
- Обновлены зависимости [server/grpc](server/grpc/CHANGELOG.md) и
  контрольные суммы [logger](logger/CHANGELOG.md).
- В рабочем пространстве используется Go 1.27.5. Команда
  [`make check`](README.md#проверка-проекта) проверяет модули вместе и по отдельности.

## Релизы от 2026-12-14

При обновлении проверьте, как приложение использует эти функции.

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
