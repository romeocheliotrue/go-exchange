# Смоук‑чеклист (FEA360 Go)

## Предусловия
- Сервисы подняты (`docker compose up -d` или `go run cmd/server/main.go`)
- Созданы тестовые аккаунты (USER / ADMIN / MANAGER и т.д.)
- Переменные окружения настроены: `OPEX_API_KEY`, `CRYPTO360_API_KEY`, `JWT_SECRET`, `SECRET_KEY`, `BALANCE_PROVIDER` (по умолчанию `MOCK`)

## Форматы
- Базовый URL: http://localhost:30001
- Все ответы JSON, XLSX — binary

## Currency (если подключены внешние API)
- GET `/api/1.0/currency/rates?base=USD` → 200, `rates` содержит RUB/EUR
- GET `/api/1.0/currency/rate?base=RUB&symbol=USD` → 200, `rate` > 0
- GET `/api/1.0/currency/convert?base=USD&from=USD&to=RUB&amount=10` → 200, `amount` > 0

## FormPayment (Site)
- GET `/api/1.0/form-payment` (c токеном USER) → 200
- POST `/api/1.0/form-payment` (минимальный DTO) → 201/200, создана заявка
- POST `/api/1.0/file-store/upload/invoice` → 201, загрузка инвойса в формате PDF/DOC/DOCX/XLS/XLSX
- GET `/api/1.0/file-store/preview/private/:id` → 200, предпросмотр приватного файла

### HS Codes
- PATCH `/api/1.0/form-payment/:id/invoice/:uuid/hs-codes` (USER) → 200, коды сохранены
- GET   `/api/1.0/form-payment/:id/hs-codes` (USER) → 200, агрегаты по кодам
- GET   `/api/1.0/form-payment/:id/suggested-providers` (USER) → 200, список провайдеров (может быть пуст)

### Excel Import
- POST `/api/1.0/form-payment/import` (USER) с `{ formPaymentId, fileId }` → 200, поля формы обновлены

## FormPayment (Admin)
- GET `/api/1.0/admin/form-payment` (ADMIN) → 200
- GET `/api/1.0/admin/form-payment/xlsx` (ADMIN) → 200, скачивается XLSX
- GET `/api/1.0/admin/form-payment/:id/xlsx` (ADMIN) → 200, XLSX

### Pricing Policies
- PUT `/admin/pricing-policies/:accountId` (ADMIN) → 200, сохранена политика
- GET `/admin/pricing-policies/:accountId` (ADMIN) → 200, возвращена политика
- DELETE `/admin/pricing-policies/:accountId` (ADMIN) → 204

### Documents
- GET `/admin/manager/form-payment/:id/archive-documents` (MANAGER/ADMIN) → 200, zip архив

### Smoke-скрипт
- Запустить автоматический smoke прогон: `make smoke`

## Roles
- Проверьте 401 без токена, 403 при недостаточных ролях

## Логи
- Запросы без ошибок (Zap), периодические обновления курсов от cron

## Balance (Site)
- GET `/api/1.0/balance` (USER) → 200, возврат списка валют/балансов


