# Вариант A: Совместимость с Socket.IO

Цель: сохранить существующих клиентов (socket.io) и поведение кластеризации через Redis/rooms, при этом основной бизнес остаётся в Go.

## Архитектура

- Node gateway (`socket.io` сервер) ⇄ NATS ⇄ Go backend (publisher/subscriber).
- Авторизация: Bearer/JWT как в HTTP.
- Rooms: маппятся на субъекты/темы NATS.

## Запуск (скелет)

- Отдельный репозиторий/пакет `socket-gw` (Node 18+).
- Подписки на NATS (subjects: события домена), ретрансляция в socket.io rooms.
- Обратные события от клиента → NATS → Go обработчики.

## E2E тесты

- `socket.io-client` сценарии: авторизация, подписка на события form-payment, получение обновлений, broadcast.

## Примечания

- Gateway stateless; горизонтальное масштабирование через NATS/Redis adapter.

