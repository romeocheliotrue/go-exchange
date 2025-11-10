# Вариант B: Gorilla WebSocket + унификация событий

Цель: оставить текущий `websocket` хаб на Go, унифицировать контракт событий и клиентский SDK.

## Контракт событий

- Типовые события: `form_payment.updated`, `form_payment.status_changed`, `account.impersonation.started/ended`.
- Формат: JSON { "type": string, "payload": any, "ts": number }.

## Масштабирование

- Broadcast между инстансами через NATS: публикация событий домена → подписка хаба → рассылка в локальные соединения.

## Клиентский SDK (TS)

- Лёгкий SDK (WS, reconnect, auth, resubscribe). Публиковать как npm-пакет.

## E2E тесты

- Тест на авторизацию, подписку на события заявки, получение broadcast.

