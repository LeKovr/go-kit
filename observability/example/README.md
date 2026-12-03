# observability example

Демо связывает HTTP → gRPC → NATS → PostgreSQL и отправляет traces, логи и метрики
через OpenTelemetry Collector в OpenObserve.

`DB_STARTUP_TIMEOUT` ограничивает стартовую проверку PostgreSQL (по умолчанию 10s),
`DB_TIMEOUT` — запросы воркера (по умолчанию 3s, значение должно быть положительным). Настройки пула описаны в [postgres](../../postgres/README.md).

## Запуск

```sh
make up
make requests
```

Первый `make up` создаёт `.env` и запускает стенд. `make requests` отправляет
запрос через всю цепочку; ожидаемый ответ — `200 OK`, тело `ok`.

## Проверка и остановка

Откройте [OpenObserve](http://localhost:5080), логин и пароль находятся в `.env`.
Проверьте trace всей цепочки, логи и метрики: HTTP-ответ сам по себе не подтверждает
доставку telemetry.

```sh
make logs       # логи Collector
make down       # остановить стенд
make full-down  # остановить и удалить локальные данные OpenObserve
```

`GRPC_LISTEN` / `--grpc.listen` (default `:9090`) задаёт адрес gRPC-сервера,
`GRPC_ADDRESS` / `--grpc.address` (default `127.0.0.1:9090`) задаёт адрес исходящего RPC.
`SERVER_GRACE` / `--server.grace` и `NATS_GRACE` / `--nats.grace` задают время ожидания
завершения запросов (default `10s`). Ноль означает немедленную остановку.
Обработчики, игнорирующие отмену контекста, могут задержать завершение.

Пример совместного запуска HTTP и gRPC: [example](../../example).
