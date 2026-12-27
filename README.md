# sitewatch

![CI](https://github.com/k0t1K228/sitewatch/actions/workflows/ci.yml/badge.svg)

Учебный проект на Go: проверяет доступность сайтов, время ответа и срок действия TLS-сертификата. Результаты выводит в терминал или отдаёт метриками для Prometheus.

## Установка

```bash
go install github.com/k0t1K228/sitewatch@latest
```

## Использование

Разовая проверка:

```bash
sitewatch archlinux.org go.dev
sitewatch -f sites.txt
```

Режим экспортера:

```bash
sitewatch -listen 127.0.0.1:9900 -f sites.txt
curl localhost:9900/metrics
```

| Флаг | По умолчанию | Назначение |
|---|---|---|
| `-f` | | файл со списком сайтов: по одному в строке, `#` начинает комментарий |
| `-timeout` | `5s` | таймаут одной проверки |
| `-listen` | | адрес для `/metrics`; без него программа проверяет один раз и выходит |
| `-interval` | `30s` | пауза между проверками в режиме экспортера |

Адрес без схемы получает `https://`.

## Метрики

У каждой метрики есть метка `url`.

| Метрика | Значение |
|---|---|
| `sitewatch_up` | 1, если статус ниже 400, иначе 0 |
| `sitewatch_status_code` | HTTP-статус |
| `sitewatch_response_seconds` | время ответа |
| `sitewatch_cert_expiry_timestamp_seconds` | когда истекает сертификат (Unix-время) |

Сколько дней осталось до конца сертификата:

```promql
(sitewatch_cert_expiry_timestamp_seconds - time()) / 86400
```

## Docker

```bash
docker run --rm -p 127.0.0.1:9900:9900 ghcr.io/k0t1k228/sitewatch:latest
```

Свой список сайтов: `-v "$PWD/sites.txt:/sites.txt:ro"`.

Готовые бинарники лежат в [релизах](https://github.com/k0t1K228/sitewatch/releases). Релиз и образ создаются по тегу `vX.Y.Z`.

## Мониторинг

```bash
docker compose up -d
```

Prometheus открывается на http://localhost:9095, алерты на странице `/alerts`.

| Алерт | Когда срабатывает |
|---|---|
| `SiteDown` | сайт не отвечает 2 минуты |
| `CertificateExpiresSoon` | до конца сертификата меньше 30 дней |
| `SitewatchDown` | Prometheus не может опросить экспортер |

Отправка уведомлений (Alertmanager) не настроена.

Проверка правил:

```bash
docker compose run --rm --no-deps --entrypoint promtool prometheus test rules /etc/prometheus/alerts_test.yml
```

## Разработка

```bash
go run . -f sites.txt
go test -race -cover ./...
go vet ./...
```