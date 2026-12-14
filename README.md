# AI MED

AI MED собирает разрозненные данные о здоровье в одну личную сводку. Бланки анализов загружаются в сервис, показатели распознаются через ИИ, но попадают в сводку только после ручного подтверждения пользователем.

Сервис не ставит диагнозы, не назначает лечение, не интерпретирует снимки и не заменяет консультацию врача.

## Что умеет сервис

- Регистрация, вход, выход и согласие на обработку данных.
- Анкета здоровья: пол, дата рождения, анамнез, факторы риска.
- Списки диагнозов и лекарств, которые указал пользователь.
- Домашние измерения: давление, пульс, вес.
- Загрузка бланков в форматах PDF, JPG, JPEG, PNG и DOCX.
- Распознавание показателей через GigaChat. Mock-режим доступен только для тестов и локальной разработки.
- Ручная проверка, правка и удаление распознанных показателей.
- Личная сводка с отклонениями от референса.
- Короткий ИИ обзор и чат по подтвержденным данным.

## Чего сервис не делает

- Не ставит диагнозы.
- Не назначает и не отменяет лекарства, не подбирает дозировки.
- Не анализирует снимки УЗИ, КТ, МРТ, ЭКГ и рентген.
- Не дает рекомендаций по лечению.
- Не добавляет показатели в сводку без подтверждения.
- Не является медицинским заключением.

## Что реализовано

| Требование | Состояние | Где в проекте |
| --- | --- | --- |
| FR1, регистрация и вход | Готово | `backend/internal/app/auth.go`, `backend/internal/app/app.go`, `frontend/app/login`, `frontend/app/register`, `frontend/app/consent` |
| FR2, анкета здоровья | Готово | `backend/internal/app/profile.go`, `frontend/app/profile` |
| FR3, диагнозы и лекарства | Готово | `backend/internal/app/profile.go`, `frontend/app/profile` |
| FR4, домашние измерения | Готово | `backend/internal/app/measurements.go`, `frontend/app/profile` |
| FR5, загрузка бланков | Готово | `backend/internal/app/documents.go`, `backend/internal/docparse`, `backend/internal/storage`, `frontend/app/analysis` |
| FR6, распознавание показателей | Готово | `backend/internal/ai`, `backend/internal/docparse/pdf.go`, `backend/internal/app/documents.go` |
| FR7, ручная проверка показателей | Готово | `backend/internal/app/documents.go`, `frontend/app/analysis` |
| FR8, отклонения от референса | Готово | `backend/internal/app/summary.go`, `frontend/app/summary` |
| FR10, личная сводка | Готово | `backend/internal/app/summary.go`, `frontend/app/summary` |
| FR15, ИИ обзор и чат | Готово | `backend/internal/app/summary.go`, `frontend/components/custom/AiOverviewCard.tsx`, `frontend/components/custom/AiChat.tsx` |
| FR9, ручной ввод показателя | В плане | Отдельная форма и endpoint пока не реализованы |
| FR11, графики динамики | В плане | Ряды значений и графики пока не реализованы |
| FR12, рекомендации врача | В плане | CRUD и отображение пока не реализованы |
| FR13, сводка для врача | В плане | PDF и HTML форма пока не реализованы |
| FR14, пустые состояния и подсказки | В плане | Тексты подсказок пока не добавлены |

## Технологии

- Frontend: Next.js 15.4.5, React 19.1.0, TypeScript 5, Tailwind CSS 4, Recharts.
- Backend: Go 1.26, chi v5, pgx v5.
- Хранилище: PostgreSQL. Оригиналы загруженных файлов лежат в локальном каталоге `backend/uploads`.
- Сессии: cookie через `gorilla/sessions`, пароли через bcrypt.
- ИИ: GigaChat (распознавание бланков и чат). Mock-режим используется только для тестов и локальной разработки.
- PDF: страницы растеризуются через poppler `pdftoppm` перед отправкой в vision-модель.

## Структура проекта

- `frontend/app` страницы входа, регистрации, согласия, профиля, анализов и сводки.
- `frontend/components/custom` общие компоненты интерфейса, ИИ обзор и чат.
- `frontend/lib/api.ts` запросы к backend.
- `backend/cmd/server/main.go` точка входа сервера.
- `backend/internal/app` HTTP обработчики и маршруты.
- `backend/internal/ai` провайдер GigaChat, mock-режим для тестов и ограничения на ответы.
- `backend/internal/db` подключение к PostgreSQL и SQL миграция.
- `backend/internal/docparse` проверка форматов, чтение DOCX и растеризация PDF.
- `backend/internal/storage` сохранение оригиналов файлов.
- `backend/internal/config` чтение переменных окружения.
- `backend/internal/httpx` helpers для JSON ответов.
- `design-system/ai-med/MASTER.md` описание визуальных токенов и стиля интерфейса.

## Запуск через Docker

Нужны Docker и Docker Compose. Локальные Go, Node.js, PostgreSQL и poppler не требуются: всё работает внутри контейнеров.

```bash
cp .env.example .env
# укажите GIGACHAT_AUTH_KEY в .env
make up
```

Откройте `http://localhost:3000`. Frontend проксирует `/api/*` на контейнер `backend`, проверка backend: `http://localhost:5001/api/healthz`.

Полезные команды:

```bash
make logs     # логи всех сервисов
make ps       # статус контейнеров
make restart  # перезапуск
make down     # остановить и удалить контейнеры
make clean    # удалить контейнеры, БД и загруженные файлы
```

Данные PostgreSQL и загруженные оригиналы хранятся в Docker volumes `pgdata` и `uploads` и переживают `make down`. Команда `make clean` удаляет их безвозвратно. Если volume БД был создан с другим паролем, `make clean` пересоздаст его. Ключ GigaChat передаётся через `.env` и не попадает в git. В образ backend уже установлены сертификаты Минцифры (`backend/certs`), необходимые для TLS-соединения с GigaChat.

## Запуск локально

Нужны Node.js 18 или новее, Go 1.26, PostgreSQL и `pdftoppm` из состава poppler-utils.

### Backend

Создайте базу, например `medical_db`. Затем запустите сервер:

```bash
cd backend
cp .env.example .env
go run ./cmd/server
```

В `.env` нужно указать `DATABASE_URL` и `SECRET_KEY`. Миграция применяется при старте сервера. Порт по умолчанию: 5001.

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Откройте `http://localhost:3000`. Запросы к `/api/*` проксируются на backend `http://localhost:5001`, это настроено в `frontend/next.config.ts`.

### Проверка запуска

```bash
curl http://localhost:5001/api/healthz
```

Ожидаемый ответ содержит `status: ok` и имя текущего ИИ провайдера. При настроенном ключе это `gigachat`. Если ключ не задан, сервис запустится, но OCR будет недоступен.

Для распознавания задайте `AI_PROVIDER=gigachat` и `GIGACHAT_AUTH_KEY` в `.env`. Ключ — это `base64(client_id:client_secret)` из личного кабинета GigaChat. Для ключа из физического лица используется scope `GIGACHAT_API_PERS`; для юридического лица нужен соответствующий B2B/CORP scope. Mock-режим (`AI_PROVIDER=mock`) предназначен только для тестов.

В Docker-образ сертификаты Минцифры уже добавлены. При локальном запуске установите их в системное хранилище или задайте `SSL_CERT_FILE=certs/russian_trusted_ca_bundle.pem` (из каталога `backend`).

## Переменные окружения

| Переменная | Назначение |
| --- | --- |
| `DATABASE_URL` | Полный DSN PostgreSQL |
| `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, `DB_SSLMODE` | Параметры БД, если `DATABASE_URL` не задан |
| `SECRET_KEY` | Ключ подписи cookie сессий |
| `PORT` | Порт backend, по умолчанию 5001 |
| `CORS_ORIGINS` | Разрешенные адреса frontend |
| `UPLOAD_DIR` | Каталог для оригиналов файлов |
| `AI_PROVIDER` | `gigachat` (основной) или `mock` (только для тестов) |
| `GIGACHAT_AUTH_KEY` | `base64(client_id:client_secret)` из личного кабинета GigaChat |
| `GIGACHAT_SCOPE` | `GIGACHAT_API_PERS`, `GIGACHAT_API_B2B` или `GIGACHAT_API_CORP` |
| `GIGACHAT_MODEL` | Модель GigaChat, по умолчанию `GigaChat-2-Max` |
| `GIGACHAT_BASE_URL` | Базовый адрес API, по умолчанию `https://api.giga.chat/v1` |
| `GIGACHAT_AUTH_URL` | OAuth endpoint, по умолчанию `https://ngw.devices.sberbank.ru:9443/api/v2/oauth` |
| `GIGACHAT_TIMEOUT_SECONDS` | Таймаут OCR-запроса, по умолчанию 180 секунд |

Файл `.env` в git не хранится. Шаблоны лежат в корневом `.env.example` и `backend/.env.example`.

## API

| Метод | Путь | Назначение |
| --- | --- | --- |
| `GET` | `/api/healthz` | Проверка работы сервера |
| `POST` | `/api/auth/register` | Регистрация |
| `POST` | `/api/auth/login` | Вход |
| `POST` | `/api/auth/logout` | Выход |
| `GET` | `/api/auth/me` | Текущий пользователь |
| `GET`, `POST` | `/api/consent` | Согласие на обработку данных |
| `GET`, `PUT` | `/api/profile/questionnaire` | Анкета здоровья |
| `GET`, `POST` | `/api/diagnoses` | Список диагнозов и добавление |
| `PUT`, `DELETE` | `/api/diagnoses/{id}` | Правка и удаление диагноза |
| `GET`, `POST` | `/api/medications` | Список лекарств и добавление |
| `PUT`, `DELETE` | `/api/medications/{id}` | Правка и удаление лекарства |
| `GET`, `POST` | `/api/measurements` | Измерения и добавление |
| `PUT`, `DELETE` | `/api/measurements/{id}` | Правка и удаление измерения |
| `GET`, `POST` | `/api/documents` | Документы и загрузка файла |
| `GET`, `DELETE` | `/api/documents/{id}` | Документ и удаление |
| `GET` | `/api/documents/{id}/file` | Оригинал файла |
| `GET` | `/api/documents/{id}/status` | Статус обработки |
| `GET` | `/api/documents/{id}/indicators` | Распознанные показатели |
| `POST` | `/api/documents/{id}/confirm-all` | Подтвердить все показатели документа |
| `PUT`, `DELETE` | `/api/indicators/{id}` | Правка и удаление показателя |
| `POST` | `/api/indicators/{id}/confirm` | Подтвердить показатель |
| `POST` | `/api/indicators/{id}/needs-review` | Вернуть показатель на проверку |
| `GET` | `/api/summary` | Личная сводка |
| `POST` | `/api/summary/overview` | ИИ обзор сводки |
| `POST` | `/api/chat` | Чат по подтвержденным данным |

Все записи привязаны к пользователю. Чужие данные недоступны.

## Безопасность

- Пароли хранятся как bcrypt-хеш.
- Доступ к данным идет через подписанную cookie сессию.
- Основные данные доступны только после согласия на обработку.
- Все записи привязаны к `user_id`.
- Распознанные показатели получают статус `needs_review`.
- В сводку попадают только показатели со статусом `confirmed` или `manual`.
- Prompt инструкции и серверная проверка не допускают диагнозов, назначений и советов по лечению в ответах ИИ.
- Сервис не является медицинским изделием.

## План и беклог

План работ на 13 недель подготовлен в файле `AI_MED_plan_Gantt.xlsx`. Сейчас он находится вне репозитория, его нужно перенести в каталог `docs`.

Беклог пока не лежит в репозитории. В нем должны быть FR9, FR11, FR12, FR13, FR14, автотесты backend, проверка точности OCR, деплой, проверка интерфейса и демо-сценарий. Для каждой задачи нужны исполнитель, оценка часов, приоритет RICE и ссылка на результат.

## Проверки

```bash
cd backend
gofmt -l .
go vet ./...
go test ./...

cd frontend
npx tsc --noEmit
npm run build
```
