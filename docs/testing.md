# Тестирование ядра (API)

## Подготовка окружения

1. Поднимите зависимости и Go-сервис:

```
docker compose up --build -d
```

2. Убедитесь, что сервис доступен на `http://localhost:30001`.

## Прогон API (Postman/Newman)

Коллекция и окружение: `docs/postman_collection.json`, `docs/postman_environment.json` (опционально).

1. Установите CLI: `npm install -g newman`.
2. Для автоматического smoke-прогона используйте цель Makefile:

   ```bash
   make smoke
   ```

   Цель вызывает `scripts/run_smoke.sh`, который проверяет наличие `newman` и коллекции.

3. Ручной запуск `newman` (пример):

   ```bash
   newman run docs/postman_collection.json \
     --env-var baseUrl=http://localhost:30001 \
     --delay-request 100
   ```

4. Альтернатива через Docker:

   ```bash
   docker run --rm -v $(pwd)/docs/postman_collection.json:/etc/newman/collection.json \
     postman/newman:alpine \
     run /etc/newman/collection.json --env-var baseUrl=http://host.docker.internal:30001 --delay-request 100
   ```

## Юнит/интеграционные тесты Go

Покрытие будет добавляться постепенно. Запуск:

```
go test ./...
```


