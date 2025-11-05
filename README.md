## Использование

1. Поднять окружение
2. docker-compose up -d --build (все должно быть в статусе UP, перезапускать при ошибках)
3. Зайти на `https://localhost:3000`
4. Взять креды `paige.gonzales`:`bionicpro123`
5. MFA по FreeOTP (предложит отсканировать QR)
6. См. отчёт
7. Посмотреть Airflow: `http://localhost:8083`. Креды `admin`:`admin`


## Обзор системы

Система BionicPRO была переработана для повышения безопасности и включает в себя:

1. **OAuth 2.0 с PKCE** - защищенная аутентификация
2. **LDAP интеграция** - для международных представительств
3. **MFA (TOTP)** - двухфакторная аутентификация
4. **Яндекс ID** - внешний провайдер аутентификации
5. **Сервис отчетов** - с кешированием в S3 и CDN
6. **CDC с Debezium** - для реального времени данных
7. **Предзагруженные отчеты** - тестовые данные для трех CRM пользователей


## Доступные сервисы

| Сервис | URL | Описание |
|--------|-----|----------|
| Frontend | http://localhost:3000 | React приложение |
| BionicPRO Auth | http://localhost:5001 | Go сервис аутентификации |
| Reports API | http://localhost:5003 | Go сервис отчетов |
| Keycloak | http://localhost:8080 | Identity Provider |
| Airflow UI | http://localhost:8083 | ETL процессы |
| ClickHouse | http://localhost:8123 | OLAP база данных |
| MinIO | http://localhost:9001 | S3 совместимое хранилище |
| Nginx CDN | http://localhost:8888 | CDN для отчетов |
| Kafka UI | http://localhost:8082 | Kafka управление |
| Debezium | http://localhost:8084 | CDC коннектор |

### Тестирование предзагруженных отчетов

При первом запуске системы автоматически создаются тестовые данные отчетов:

```bash
# Проверка отчета для alexis.moore (CRM ID: 1)
curl -s http://localhost:5003/api/v1/reports -H "X-User-ID: 1" | jq .

# Проверка отчета для paige.gonzales (CRM ID: 2)
curl -s http://localhost:5003/api/v1/reports -H "X-User-ID: 2" | jq .

# Проверка отчета для theresa.kelly (CRM ID: 3)
curl -s http://localhost:5003/api/v1/reports -H "X-User-ID: 3" | jq .
```

Пример ответа:
```json
{
  "user_id": 2,
  "username": "",
  "email": "",
  "total_sessions": 7,
  "total_usage_time": 23800,
  "average_session_time": 3400,
  "last_activity": "2024-01-19T00:00:00Z",
  "report_generated_at": "2025-10-19T18:41:04.791552671Z",
  "has_data": true
}
```
