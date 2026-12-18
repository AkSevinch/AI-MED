# Разработка и проверки

## Локальный запуск

Для запуска без Docker нужны Node.js 18 или новее, Go 1.26, PostgreSQL и `pdftoppm` из `poppler-utils`

### Backend API

Создайте базу данных, например `medical_db`, затем выполните:

```bash
cd backend
cp .env.example .env
# укажите DATABASE_URL и SECRET_KEY
# для OCR также укажите GIGACHAT_AUTH_KEY
go run ./cmd/server
```

Миграции PostgreSQL применяются при старте сервера
По умолчанию Backend API слушает порт `5001`

### Frontend

В отдельном терминале выполните:

```bash
cd frontend
npm install
npm run dev
```

Откройте `http://localhost:3000`
В режиме разработки Next.js проксирует `/api/*` на `http://localhost:5001`

## Проверка запуска

```bash
curl http://localhost:5001/api/healthz
```

Ожидаемый ответ содержит `status: ok` и имя активного AI-провайдера

## Проверки перед изменением

```bash
cd backend
gofmt -l .
go vet ./...
go test ./...

cd ../frontend
npx tsc --noEmit
npm run build

cd ..
docker compose config
```

## Docker Compose

Для полного запуска используется `make up`
Compose создаёт контейнеры PostgreSQL, Backend API и Frontend, а также named volumes `pgdata` и `uploads`

`make down` останавливает контейнеры и сохраняет volumes
`make clean` удаляет контейнеры и volumes без возможности восстановления

## Ограничение текущей обработки OCR

OCR запускается фоновой goroutine в Backend API
При перезапуске Backend API незавершённые документы переводятся в ошибочный статус, поэтому обработка пока не имеет устойчивой очереди, повторов и идемпотентности
Это известное ограничение MVP, указанное в [бэклоге](backlog.md)
