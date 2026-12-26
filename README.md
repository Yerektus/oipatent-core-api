# OiPatent Backend Application

Этот проект представляет собой REST API для работы с патентами. Реализованы JWT-авторизация пользователей с ротацией refresh-токенов и CRUD-операции над объектами интеллектуальной собственности с пагинацией и проверкой прав доступа. Приложение разработано на Go c использованием библиотеки Gin для обработки HTTP-запросов.

## Быстрый старт через Docker

```
docker compose up --build
```

Поднимутся Postgres, миграции и приложение на http://localhost:8080. Документация API доступна на http://localhost:8080/swagger.

Секреты задаются переменными окружения `DB_PASSWORD`, `JWT_ACCESS_SECRET` и `JWT_REFRESH_SECRET`. Значения по умолчанию в `docker-compose.yml` подходят только для локальной разработки.

## Локальная установка

1. Клонирование репозитория
```
git clone https://github.com/Feesder/oipatent-core-api.git
cd oipatent-core-api
```
2. Настройка конфигурации
Создайте конфигурационный файл на основе шаблона и укажите необходимые параметры. Обязательны `token.access_secret`, `token.refresh_secret`, `token.access_ttl`, `token.refresh_ttl` и `token.issuer`:
```
cp config/local.example.yaml config/local.yaml
```
3. Применение миграций базы данных
Установите утилиту: https://github.com/golang-migrate/migrate
После установки выполните миграцию:
```
make migrate-up DATABASE_URL=<DATABASE_URL>
```
4. Запуск приложения
```
make run
```

Любой параметр подключения к базе и JWT-секреты можно переопределить переменными окружения: `APP_ENV`, `HTTP_ADDRESS`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE`, `JWT_ACCESS_SECRET`, `JWT_REFRESH_SECRET`.

## API

Полная спецификация: `api/openapi.yaml`, Swagger UI: `/swagger`.

| Метод | Путь | Описание |
|---|---|---|
| GET | `/health` | Состояние сервиса и базы данных |
| POST | `/auth/sign-up` | Регистрация |
| POST | `/auth/sign-in` | Вход |
| POST | `/auth/refresh` | Ротация refresh-токена из cookie и выдача нового access-токена |
| POST | `/auth/logout` | Отзыв refresh-токена |
| GET | `/me` | Текущий пользователь |
| POST | `/ip-objects` | Создание объекта (статус `draft`) |
| GET | `/ip-objects?status=filed&limit=20&offset=0` | Все объекты, очередь на рассмотрение (moderator, admin) |
| GET | `/ip-objects/user/:id?status=&limit=20&offset=0` | Список объектов пользователя |
| GET | `/ip-objects/:id` | Объект по ID |
| PATCH | `/ip-objects/:id` | Изменение объекта, только в `draft` (владелец или admin) |
| DELETE | `/ip-objects/:id` | Удаление объекта: владелец только в `draft`, admin в любом статусе |
| POST | `/ip-objects/:id/status` | Смена статуса заявки |
| GET | `/ip-objects/:id/history` | История смены статусов |

### Жизненный цикл заявки

| Переход | Кто может | Комментарий |
|---|---|---|
| draft → filed | владелец | — |
| filed → examination | модератор | — |
| examination → granted | модератор | — |
| examination → rejected | модератор | обязателен |
| examination → draft (на доработку) | модератор | обязателен |
| draft, filed, examination → withdrawn | владелец | — |

Admin может выполнять любой разрешённый переход. Модератор не может рассматривать собственную заявку. Каждая смена статуса записывается в историю: кто, когда и с каким комментарием.

Роль модератора или админа через API не выдаётся. Для локальной проверки назначьте её в базе:
```
docker compose exec postgres psql -U oipatent -c "UPDATE users SET role = 'moderator' WHERE username = 'aigerim'"
```
После смены роли войдите заново: роль хранится в access-токене.

## Разработка

| Команда | Что делает |
|---|---|
| `make test` | Unit-тесты |
| `make test-integration` | Интеграционные тесты репозиториев на Postgres в testcontainers (нужен запущенный Docker) |
| `make lint` | golangci-lint |
| `make mocks` | Перегенерация моков репозиториев |
| `make docker-up` / `make docker-down` | Запуск и остановка окружения в Docker |

CI на GitHub Actions запускает линтер, unit- и интеграционные тесты и сборку Docker-образа.

## Структура проекта
Проект следует классической многослойной архитектуре
```
oipatent-core-api/
├── api/                           # OpenAPI-спецификация
├── cmd/
│   └── main.go                    # Точка входа приложения
├── config/
│   ├── local.example.yaml         # Пример конфигурации для локальной разработки
│   └── docker.yaml                # Конфигурация для docker compose
├── internal/
│   ├── common/                    # Общие компоненты и утилиты
│   │   ├── dto/                   # Data Transfer Objects (DTO) для передачи данных
│   │   ├── entity/                # Модели данных (Entity)
│   │   ├── errs/                  # Общие ошибки приложения
│   │   ├── lib/                   # Общие библиотеки и утилиты
│   │   └── mapper/                # Мапперы для преобразования данных между слоями
│   ├── config/                    # Загрузка и управление конфигурацией
│   └── modules/
│       ├── handler/               # HTTP обработчики, middleware, rate limiting
│       ├── repository/            # Доступ к данным и моки репозиториев
│       └── service/               # Бизнес-логика
├── schema/                        # Миграции базы данных
├── .github/workflows/ci.yml       # CI
├── Dockerfile
├── docker-compose.yml
└── Makefile
```
