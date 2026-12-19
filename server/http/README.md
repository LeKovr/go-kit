# go-kit/server/http

[![Go Reference][ref1]][ref2]
 [![GitHub Release][gr1]][gr2]
 [![GitHub license][gl1]][gl2]

[ref1]: https://pkg.go.dev/badge/github.com/LeKovr/go-kit/server/http.svg
[ref2]: https://pkg.go.dev/github.com/LeKovr/go-kit/server/http
[gr1]: https://img.shields.io/github/v/tag/Lekovr/go-kit?filter=server/http/*
[gr2]: https://github.com/LeKovr/go-kit/releases?q=server/http&expanded=true
[gl1]: https://img.shields.io/github/license/LeKovr/go-kit.svg
[gl2]: https://github.com/LeKovr/go-kit/blob/master/LICENSE

Пакет для сборки HTTP-сервера.

## Использование

```go
import httpserver "github.com/LeKovr/go-kit/server/http"

srv := httpserver.New(cfg.HTTP).WithStatic(files).WithVersion(version)
srv.Use(middleware)
err := srv.Run(ctx)
```

Defaults применяет `config.Open`. `Run` допускает один запуск и закрывает listener.
Для обработки SIGINT/SIGTERM используйте [server](../../server)
с `WithShutdown(srv.Shutdown)`, как в [примере](../../example).

При отмене контекста `Run` или ошибке обслуживания соединения закрываются принудительно.
`Shutdown(ctx)` ждёт завершения активных запросов до истечения переданного контекста,
затем принудительно закрывает соединения.
Обработчик, игнорирующий отмену контекста, может продолжить работу после возврата `Run`.

Для HTTPS или mTLS с готовым `*tls.Config` используйте
`httpserver.New(cfg.HTTP).WithTLSConfig(tlsCfg)`. Сервер сам откроет порт.
Если заданы `cert` и `key`, стандартный `http.Server.ServeTLS` загружает пару из файлов.
Так можно оставить сертификат в файле, а проверку клиентов для mTLS задать в `tlsCfg`.
Без путей к файлам сертификат предоставляет сам `tlsCfg`.

### Размер тела POST

`Config.MaxBodyBytes` ограничивает чтение тела POST в `Run` и
`ServeMuxWithHandlers()`, включая обработчики из `Use`. По умолчанию
лимит отключён (`0`). Отрицательное значение приводит к ошибке запуска.
При прямом вызове `ServeMux()` middleware не применяются.

Лимит действует и без `Content-Length`. При чтении сверх лимита
`r.Body` возвращает `*http.MaxBytesError`. Обработчик сам формирует
ответ HTTP 413 в формате своего API. Чтобы обнаружить лишние данные
после первого объекта JSON, проверьте, что следующее чтение возвращает
`io.EOF`.

### Настройки

Использование пакета добавляет в сервис следующие опции:

```
HTTP Options:
      --http.listen=              Addr and port which server listens at (default: :8080) [$HTTP_LISTEN]
      --http.maxheader=           MaxHeaderBytes
      --http.max_body_bytes=      POST request body limit in bytes (0 disables the limit) [$HTTP_MAX_BODY_BYTES]
      --http.rto=                 HTTP read timeout (default: 10s)
      --http.wto=                 HTTP write timeout, '0' means disable (default: 60s)
      --http.rhto=                HTTP read header timeout (default: 10s)
      --http.ito=                 HTTP idle timeout (default: 10s)
      --http.ip_header=           HTTP Request Header for remote IP (default: X-Real-IP) [$HTTP_IP_HEADER]
      --http.user_header=         HTTP Request Header for username (default: X-Username) [$HTTP_USER_HEADER]
      --http.access_log=          HTTP access log filename (default: STDOUT, '-' means disable) [$HTTP_ACCESS_LOG]
      --http.etag                 Add ETAG in HTTP response [$HTTP_ETAG]
      --http.etag_max_body_bytes= Maximum response body size buffered for ETag; non-positive means 1 MiB (default: 1048576) [$HTTP_ETAG_MAX_BODY_BYTES]

HTTPS Options:
      --http.tls.cert=            CertFile for serving HTTPS instead HTTP [$HTTP_TLS_CERT]
      --http.tls.key=             KeyFile for serving HTTPS instead HTTP [$HTTP_TLS_KEY]

Version response Options:
      --http.vr.prefix=           URL for version response (default: /js/version.js)
      --http.vr.format=           Format string for version response (default: "document.addEventListener('DOMContentLoaded', () => { appVersion.innerText = '%s'; });\n")
      --http.vr.ctype=            js code Content-Type header (default: text/javascript)

Help Options:
  -h, --help                     Show this help message

```
