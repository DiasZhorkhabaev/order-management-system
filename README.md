# Order Management System

Backend-сервис для управления заказами, разработанный на Go.

## Функциональность

* Регистрация пользователей
* Авторизация через JWT
* Создание заказов
* Получение списка заказов
* Получение заказа по ID
* Изменение статуса заказа
* Удаление заказов
* История изменений статусов заказов
* Логирование действий пользователей
* Асинхронная обработка заказов через Worker Pool
* Graceful Shutdown
* Контейнеризация с помощью Docker и Docker Compose

## Технологии

* Go
* PostgreSQL
* JWT
* REST API
* Middleware
* Repository Pattern
* Service Layer
* Transactions
* Goroutines
* Channels
* Worker Pool
* Logging
* Docker
* Docker Compose
* Git

## Архитектура проекта

```text
cmd/
config/
database/
internal/
├── auth/
├── handlers/
├── middleware/
├── models/
├── repository/
├── service/
├── worker/
├── logger/
logs/
```

## Запуск проекта

### Через Docker Compose

```bash
docker compose up --build
```

### Локальный запуск

```bash
go run cmd/main.go
```

## API Endpoints

### Authentication

```http
POST /register
POST /login
```

### Orders

```http
POST   /orders
GET    /orders
GET    /orders/{id}
PUT    /orders/{id}/status
DELETE /orders/{id}
```

## Пример создания заказа

```json
{
  "customer_name": "Dias",
  "product_name": "iPhone 17",
  "quantity": 2
}
```

## Реализованные возможности

* JWT Authentication
* CRUD операции
* История изменения статусов заказов
* Транзакции PostgreSQL
* Retry подключения к базе данных
* Worker Pool для асинхронной обработки заказов
* Graceful Shutdown
* Docker контейнеризация

## Автор

Dias Zhorkhabaev
