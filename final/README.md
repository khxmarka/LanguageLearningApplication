# Language Learning Web Application

Веб-приложение для изучения иностранных языков с backend на Golang (Gin) и frontend на React.

## Технологии

### Backend
- **Golang** 1.21+
- **Gin** - веб-фреймворк
- **PostgreSQL** - база данных
- **JWT** - аутентификация
- **bcrypt** - хеширование паролей

### Frontend
- **React** 18
- **React Router** - маршрутизация
- **Axios** - HTTP клиент

## Функциональность

### Для пользователей:
- Регистрация и вход
- Просмотр доступных курсов
- Запись на курсы
- Прохождение уроков
- Отслеживание прогресса обучения

### Для администраторов:
- Управление курсами (создание, редактирование, удаление)
- Управление уроками (создание, редактирование, удаление)
- Полный доступ ко всем функциям

## Установка и запуск

### Требования
- Go 1.21 или выше
- PostgreSQL
- Node.js 16+ и npm

### Backend

1. Перейдите в директорию backend:
```bash
cd backend
```

2. Установите зависимости:
```bash
go mod download
```

3. Создайте файл `.env` на основе `.env.example`:
```bash
cp .env.example .env
```

Затем отредактируйте `.env` и укажите:
- Настройки PostgreSQL (DB_HOST, DB_PORT, DB_USER, DB_PASSWORD)
- **Важно:** Сгенерируйте безопасный JWT_SECRET:
  ```bash
  go run cmd/generate-jwt-secret/main.go
  ```
  Или используйте длинную случайную строку (минимум 32 символа).

Пример `.env`:
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=langdata
JWT_SECRET=your-generated-secret-key-min-32-chars-long
PORT=8080
```

**Примечание о JWT_SECRET:**
- Это секретный ключ для подписи JWT токенов
- Должен быть уникальным и случайным для каждого приложения
- Минимум 32 символа, рекомендуется 64+ символа
- В production используйте только сгенерированные криптографически стойкие ключи
- Никогда не коммитьте реальный JWT_SECRET в репозиторий!

4. Создайте базу данных PostgreSQL:
```sql
CREATE DATABASE langdata;
```

5. Создайте администратора (опционально):
```bash
go run scripts/create-admin.go admin admin@example.com admin123
```

6. Запустите сервер:
```bash
go run main.go
```

Сервер будет доступен на `http://localhost:8080`

### Frontend

1. Перейдите в директорию frontend:
```bash
cd frontend
```

2. Установите зависимости:
```bash
npm install
```

3. Запустите приложение:
```bash
npm start
```

Приложение будет доступно на `http://localhost:3000`

## API Endpoints

### Публичные
- `POST /api/auth/register` - Регистрация
- `POST /api/auth/login` - Вход

### Защищенные (требуют JWT токен)
- `GET /api/auth/profile` - Профиль пользователя
- `GET /api/courses` - Список всех курсов
- `GET /api/courses/:id` - Детали курса
- `POST /api/courses/:id/enroll` - Записаться на курс
- `GET /api/my-courses` - Мои курсы
- `POST /api/lessons/:id/complete` - Отметить урок как пройденный
- `GET /api/courses/:id/progress` - Прогресс по курсу
- `GET /api/progress` - Весь прогресс пользователя

### Админские (требуют роль admin)
- `POST /api/admin/courses` - Создать курс
- `PUT /api/admin/courses/:id` - Обновить курс
- `DELETE /api/admin/courses/:id` - Удалить курс
- `GET /api/admin/lessons` - Список уроков (с параметром course_id)
- `GET /api/admin/lessons/:id` - Детали урока
- `POST /api/admin/lessons` - Создать урок
- `PUT /api/admin/lessons/:id` - Обновить урок
- `DELETE /api/admin/lessons/:id` - Удалить урок

## Структура базы данных

- **users** - пользователи системы
- **courses** - курсы
- **lessons** - уроки в курсах
- **user_courses** - запись пользователей на курсы
- **user_progress** - прогресс пользователей по урокам

## Создание администратора

Для создания администратора используйте скрипт:
```bash
cd backend
go run scripts/create-admin.go admin admin@example.com admin123
```

Или зарегистрируйтесь через API и вручную измените роль пользователя на `admin` в базе данных.

**Важно:** Измените пароль администратора после первого входа!

## Лицензия

MIT

