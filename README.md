
# VigilantDemo

Демонстрационная система для отслеживания подозрительных транзакций и управления данными, необходимыми для их проверки.

## Назначение

VigilantDemo предоставляет API и веб-интерфейс для работы с клиентами, картами, попытками авторизации, наборами правил и журналом аудита. Система позволяет просматривать поступившие попытки транзакций и управлять данными, используемыми при мониторинге.

## Технологии

- **Backend:** Go, Gin, GORM.
- **База данных:** PostgreSQL; схема и начальные данные устанавливаются SQL-миграциями.
- **Авторизация:** JWT (Bearer-токен), bcrypt-хеширование паролей, разграничение доступа по ролям.
- **Frontend:** статические HTML/CSS/JavaScript-страницы, раздаваемые Nginx.

## Установка и запуск

Команды ниже выполняются из корня проекта. Требуются Go версии, совместимой с `go.mod`, PostgreSQL и Nginx.

### 1. Зависимости Go

```sh
go mod download
```

### 2. Создание базы PostgreSQL

Создайте пользователя и базу (замените пароль на свой):

```sh
psql -U postgres
```

```sql
CREATE USER vigilant WITH PASSWORD 'change_this_password';
CREATE DATABASE vigilant OWNER vigilant;
\q
```

Скопируйте содержимое `.env.example` в файл `.env` и укажите параметры подключения и ключ подписи JWT. Ключ должен содержать не менее 32 байт; для генерации используйте `openssl rand -hex 32`. Директория миграций по умолчанию установлена `VigilantDemo/migrations`.

Примерное содержание `.env` файла:

```dotenv
DATABASE_URL=postgres://vigilant:change_this_password@localhost:5432/vigilant?sslmode=disable

# HTTP server listen address
HTTP_ADDR=:8080

# Gin mode: debug, release, or test
GIN_MODE=debug

MIGRATIONS_DIR=migrations

JWT_KEY=вставьте_сгенерированный_ключ
```

Примените миграции. Они создадут таблицы, роли и тестовую учетную запись администратора:

```sh
go run ./cmd -cmd=up
```

### 3. Запуск backend

```sh
go run ./cmd
```

API будет доступен на `http://localhost:8080`; проверка состояния — `http://localhost:8080/health`. Backend загружает настройки из `.env`.

### 4. Запуск frontend через Nginx

Настройте Nginx так, чтобы он раздавал каталог `frontend` на порту `3000` (в `root` укажите полный путь к каталогу проекта):

```nginx
server {
    listen 3000;
    server_name localhost;
    root /полный/путь/к/VigilantDemo/frontend;
    index index.html;

    location / {
        try_files $uri $uri/ =404;
    }
}
```

Проверьте и перезагрузите конфигурацию Nginx, затем откройте **http://localhost:3000**. Backend должен быть запущен отдельно на порту `8080`.

## Тестовая учетная запись

- **Логин:** `admin`
- **Пароль:** `ChangeMe-At-First-Password-2026!`

Это демонстрационные учетные данные. Замените пароль перед использованием вне локальной среды.

Перейдите на **http://localhost:3000/login.html** для авторизации и последующей работы с системой.

## Основные функции

- Вход пользователя и выпуск JWT-токена; управление учетными записями и просмотр доступных ролей.
- Создание, просмотр, изменение и удаление карточек клиентов; просмотр и управление картами.
- Регистрация и просмотр попыток авторизации по картам и клиентам.
- Создание и просмотр версий наборов правил.
- Просмотр и запись журнала аудита действий.
- Проверка доступности приложения и подключения к БД через `/health`; доступ к защищенным API контролируется токеном и ролью.

## Ядро антифрода

В `internal/antifraud` находится модуль оценки риска без зависимости от БД и HTTP. Он принимает транзакцию и контекст (статусы карты/клиента/продавца, страны и предыдущие попытки) и возвращает `ALLOW`, `REVIEW` или `BLOCK`, суммарный балл 0–1000 и список сработавших правил.

Стартовый порог ручной проверки - 10 000 000 копеек (100 000 ₽), жёсткой блокировки - 50 000 000 копеек (500 000 ₽). Ядро отклоняет транзакции в валюте, отличной от `Config.AmountCurrency`.

Также проверяются неактивная карта или клиент, заблокированный, с высоким риском продавец, частота попыток по карте за 10 минут, необычная сумма относительно истории карты в той же валюте. Баллы непройденных правил суммируются.

Пример использования:

```go
import (
    "fmt"
    "time"

    "vigilant/internal/antifraud"
)

func main() {
    engine := antifraud.NewDefaultEngine()
    decision, err := engine.Evaluate(antifraud.Transaction{
        CustomerID: "customer-id", CardID: "card-id",
        OccurredAt: time.Now(), AmountMinor: 2500, Currency: "RUB", // 25 ₽
    }, antifraud.Context{
        CardStatus: "ACTIVE", CustomerStatus: "ACTIVE",
        MerchantRiskStatus: "VERIFIED",
    })
    if err != nil {
        panic(err)
    }
    fmt.Println(decision.Verdict, decision.Score)
}
```

Из корня проекта тесты выполняются командой `go test ./...`; модуль покрыт unit-тестами, не требующими PostgreSQL.

## Структура проекта

```
VigilantDemo
├─ cmd
│  ├─ audit_middleware.go
│  ├─ main.go
│  ├─ migrate.go
│  └─ role_middleware.go
├─ frontend
│  ├─ audit-logs.html
│  ├─ authorization-attempts.html
│  ├─ customer.html
│  ├─ customers.html
│  ├─ index.html
│  ├─ login.html
│  ├─ reports.html
│  ├─ ruleset.html
│  ├─ settings.html
│  └─ styles.css
├─ go.mod
├─ go.sum
├─ .env
├─ .env.example
├─ internal
│  ├─ antifraud
│  │  ├─ engine.go
│  │  └─ engine_test.go
│  ├─ auth
│  │  └─ token.go
│  ├─ database
│  │  └─ postgres.go
│  ├─ domain
│  │  └─ dto.go
│  ├─ handler
│  │  ├─ audit_log_handler.go
│  │  ├─ authorization_attempt_handler.go
│  │  ├─ card_handler.go
│  │  ├─ customer_handler.go
│  │  ├─ response.go
│  │  ├─ role_handler.go
│  │  ├─ ruleset_handler.go
│  │  └─ user_handler.go
│  ├─ migrations
│  │  └─ migrate.go
│  ├─ models
│  │  ├─ audit_log.go
│  │  ├─ authorization_attempt.go
│  │  ├─ card.go
│  │  ├─ customer.go
│  │  ├─ role.go
│  │  ├─ ruleset.go
│  │  └─ user.go
│  ├─ repository
│  │  ├─ interface.go
│  │  └─ postgres.go
│  └─ service
│     ├─ audit_log_service.go
│     ├─ authorization_attempt_service.go
│     ├─ card_service.go
│     ├─ customer_service.go
│     ├─ interface.go
│     ├─ role_service.go
│     ├─ ruleset_service.go
│     └─ user_service.go
├─ migrations
│  ├─ 000001_tables.down.sql
│  ├─ 000001_tables.up.sql
│  ├─ 000002_seed_roles.down.sql
│  ├─ 000002_seed_roles.up.sql
│  ├─ 000003_bootstrap_admin.down.sql
│  └─ 000003_bootstrap_admin.up.sql
└─ README.md
```