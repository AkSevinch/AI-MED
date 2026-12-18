# Конфигурация

Создайте `.env` на основе корневого `.env.example` для Docker Compose или `backend/.env.example` для локального запуска Backend API
Файлы `.env` не должны попадать в git

## Основные переменные

| Переменная | Назначение |
|---|---|
| `DATABASE_URL` | Полный DSN PostgreSQL |
| `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, `DB_SSLMODE` | Параметры БД, если `DATABASE_URL` не задан |
| `SECRET_KEY` | Секрет для подписи cookie сессий |
| `PORT` | Порт Backend API, по умолчанию `5001` |
| `CORS_ORIGINS` | Разрешённые адреса frontend через запятую |
| `UPLOAD_DIR` | Каталог хранения оригиналов файлов |

## GigaChat и OCR

| Переменная | Назначение |
|---|---|
| `AI_PROVIDER` | `gigachat` для рабочего провайдера или `mock` для тестов |
| `ALLOW_MOCK_AI` | Только `true` разрешает использовать `mock` |
| `GIGACHAT_AUTH_KEY` | Значение `base64(client_id:client_secret)` из кабинета GigaChat |
| `GIGACHAT_SCOPE` | Scope GigaChat, по умолчанию `GIGACHAT_API_PERS` |
| `GIGACHAT_MODEL` | Модель GigaChat, по умолчанию `GigaChat-2-Max` |
| `GIGACHAT_BASE_URL` | Базовый URL API, по умолчанию `https://api.giga.chat/v1` |
| `GIGACHAT_AUTH_URL` | OAuth URL, по умолчанию `https://ngw.devices.sberbank.ru:9443/api/v2/oauth` |
| `GIGACHAT_TIMEOUT_SECONDS` | HTTP-таймаут обращения к GigaChat, по умолчанию `20` |
| `OCR_TIMEOUT_SECONDS` | Общий бюджет обработки одного документа, по умолчанию `20` |
| `PDF_RASTER_DPI` | Разрешение PDF-растеризации, по умолчанию `150` |

Для PDF обрабатываются максимум первые пять страниц
Без ключа GigaChat сервис стартует, но распознавание и AI-функции недоступны

## Безопасность и лимиты

| Переменная | Назначение |
|---|---|
| `REQUIRE_HTTPS` | Включает HTTPS-редирект, HSTS и `Secure` cookie |
| `RATE_LIMIT_ENABLED` | Включает in-memory ограничение частоты запросов |

В production используйте уникальный криптографически стойкий `SECRET_KEY` и включайте `REQUIRE_HTTPS=true` только за корректно настроенным TLS-прокси

В Docker-образ Backend API добавлены сертификаты из `backend/certs` для TLS-соединения с GigaChat
При локальном запуске установите нужные сертификаты в системное хранилище или укажите `SSL_CERT_FILE=certs/russian_trusted_ca_bundle.pem` из каталога `backend`
