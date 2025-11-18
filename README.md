# WB Delayed Notifier

Сервис для отложенной отправки уведомлений через Telegram с использованием RabbitMQ и Redis.

## Функционал

Сервис поддерживает:
- **POST /notify** — создание уведомлений с датой и временем отправки
- **GET /notify/{id}** — получение статуса уведомления
- **DELETE /notify/{id}** — отмена запланированного уведомления
- **GET /notifications** — получение всех уведомлений

### Фоновая обработка
- Уведомления отправляются в указанное время через RabbitMQ на Ваш telegram аккаунт.
- В случае ошибки отправка повторяется с экспоненциальной задержкой. После исчерпания всех попыток статус уведомления меняется на failed и повторные попытки прекращаются.
- Используется Redis для кэширования и быстрой проверки статуса

## Установка и запуск проекта

### 1. Клонирование репозитория
```bash
git clone https://github.com/kstsm/wb-delayed-notifier
```

### 2. Настройка переменных окружения
Создайте `.env` файл, скопировав в него значения из `env.example`:
```bash
cp .env.example .env
```

Отредактируйте `.env` файл и укажите необходимые параметры:
- `TELEGRAM_BOT_TOKEN` - токен бота, полученный у `@BotFather`

### 3. Запуск зависимостей (Docker)
```bash
make docker-up
```

### 4. Миграция базы данных
```bash
make goose-up
```

### 5. Запуск сервиса
```bash
make run
```

Сервис будет доступен по адресу: http://localhost:8080

## Веб интерфейс

Откройте в браузере: http://localhost:8080

### Создание уведомления
1. В поле **Telegram ID** введите ID вашего Telegram аккаунта (можно узнать через бота `@userinfobot`)
2. В поле **Сообщение** введите текст уведомления
3. Выберите **дату и время отправки**
4. Нажмите **"Создать уведомление"** <img width="776" height="495" alt="image" src="https://github.com/user-attachments/assets/cc8a8faa-769b-453b-aae2-b530be8d83f6" />
5. По истечении указанного времени вам придет уведомление в Telegram. 
<img width="317" height="84" alt="image" src="https://github.com/user-attachments/assets/57f6d9d6-fd9b-4196-a3c8-d9c68b20e6d3" />


6. После статус уведомления сменится на `sent` <img width="787" height="276" alt="image" src="https://github.com/user-attachments/assets/da6167f3-d1d1-4902-bb7c-5fa9fc15b9b7" />
   

### Проверка статуса
Вывод:`{"result": "состояние уведомления"}`

- `scheduled` - уведомление запланировано
- `sent` - уведомление отправлено успешно
- `cancelled` - уведомление отменено
- `failed` - уведомление не удалось отправить после максимального количества попыток

### Отмена уведомления
<img width="775" height="212" alt="image" src="https://github.com/user-attachments/assets/8f853023-d75e-4b7c-84dd-d42f55338304" />

### Все уведомления
<img width="418" height="639" alt="image" src="https://github.com/user-attachments/assets/44c5d4ab-fbaa-4b36-8784-f8bfb52ac170" />

## API запросов

### Создание уведомления
```bash
curl -X POST http://localhost:8080/notify \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 123456789,
    "payload": "{\"text\": \"Тестовое уведомление!\"}",
    "send_at": "2025-10-10T12:00:00Z"
  }'
```

### Получение статуса уведомления
```bash
curl http://localhost:8080/notify/{notification_id}
```

### Отмена уведомления
```bash
curl -X DELETE http://localhost:8080/notify/{notification_id}
```

### Получение всех уведомлений
```bash
curl http://localhost:8080/notifications
```
## Экспоненциальная задержка

При повторных попытках используется экспоненциальная задержка:
- 1-я попытка: 2 секунды
- 2-я попытка: 4 секунды
- 3-я попытка: 8 секунд
- 4-я попытка: 16 секунд
- 5-я попытка: 32 секунды

После исчерпания всех попыток (для удобства тестирования установлен лимит в 5 попыток) статус уведомления меняется на failed, в базу записывается текст ошибки, и повторные попытки прекращаются.
<img width="1828" height="71" alt="image" src="https://github.com/user-attachments/assets/76781d22-63f9-493b-b0f7-545dfbe9707e" />


