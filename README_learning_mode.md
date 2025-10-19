# Режим обучения - API документация

## Обзор

Режим обучения добавляет в семейное приложение полноценную систему обучения с возможностью создания учебных материалов, отслеживания прогресса и получения статистики.

## Основные компоненты

### 1. Режимы обучения (Learning Modes)
- Категоризированные учебные программы
- Поддержка возрастных групп
- Уровни сложности (beginner, intermediate, advanced)

### 2. Учебные материалы (Learning Materials)
- Различные типы контента (text, video, quiz, game, exercise)
- Система баллов и оценки времени
- Упорядоченная последовательность изучения

### 3. Прогресс обучения (Learning Progress)
- Отслеживание прогресса по каждому материалу
- Статистика и аналитика
- Система достижений

## API Endpoints

### Режимы обучения

#### Создать режим обучения
```bash
POST /learning-modes
Content-Type: application/json

{
  "name": "Математика для начинающих",
  "description": "Основы математики для детей 6-8 лет",
  "category": "математика",
  "age_group": "6-8",
  "difficulty": "beginner"
}
```

#### Получить все режимы обучения
```bash
GET /learning-modes?category=математика&age_group=6-8&is_active=true&page=1&limit=10
```

#### Получить режим обучения с прогрессом пользователя
```bash
GET /learning-modes/1/with-progress?user_id=1
```

#### Получить режимы по категории
```bash
GET /learning-modes/category/математика
```

#### Получить режимы по возрастной группе
```bash
GET /learning-modes/age-group/6-8
```

### Учебные материалы

#### Создать учебный материал
```bash
POST /learning-materials
Content-Type: application/json

{
  "learning_mode_id": 1,
  "title": "Сложение чисел до 10",
  "description": "Изучаем основы сложения",
  "content": "Содержимое урока...",
  "material_type": "quiz",
  "difficulty": 1,
  "estimated_time": 15,
  "points": 100,
  "order_index": 1
}
```

#### Получить материалы для режима обучения
```bash
GET /learning-materials/mode/1?include_inactive=false
```

#### Получить следующий материал
```bash
GET /learning-materials/1/next
```

#### Изменить порядок материалов
```bash
PUT /learning-materials/mode/1/reorder
Content-Type: application/json

{
  "material_ids": [3, 1, 2, 4]
}
```

### Прогресс обучения

#### Начать изучение режима обучения
```bash
POST /learning-progress/start-mode
Content-Type: application/json

{
  "user_id": 1,
  "learning_mode_id": 1
}
```

#### Начать изучение материала
```bash
POST /learning-progress/start-material
Content-Type: application/json

{
  "user_id": 1,
  "material_id": 1
}
```

#### Обновить прогресс
```bash
PUT /learning-progress/update
Content-Type: application/json

{
  "user_id": 1,
  "material_id": 1,
  "score": 85,
  "time_spent": 12,
  "status": "in_progress"
}
```

#### Завершить материал
```bash
PUT /learning-progress/complete
Content-Type: application/json

{
  "user_id": 1,
  "material_id": 1,
  "score": 95,
  "time_spent": 15
}
```

#### Получить статистику пользователя
```bash
GET /learning-progress/user/1/stats
```

#### Получить рекомендуемый материал
```bash
GET /learning-progress/mode/1/recommended?user_id=1
```

## Структура данных

### Режим обучения
```json
{
  "id": 1,
  "name": "Математика для начинающих",
  "description": "Основы математики для детей 6-8 лет",
  "category": "математика",
  "age_group": "6-8",
  "difficulty": "beginner",
  "is_active": true,
  "created_at": "2024-01-01T10:00:00Z",
  "updated_at": "2024-01-01T10:00:00Z"
}
```

### Учебный материал
```json
{
  "id": 1,
  "learning_mode_id": 1,
  "title": "Сложение чисел до 10",
  "description": "Изучаем основы сложения",
  "content": "Содержимое урока...",
  "material_type": "quiz",
  "difficulty": 1,
  "estimated_time": 15,
  "points": 100,
  "order_index": 1,
  "is_active": true,
  "media_url": "",
  "created_at": "2024-01-01T10:00:00Z",
  "updated_at": "2024-01-01T10:00:00Z"
}
```

### Прогресс обучения
```json
{
  "id": 1,
  "user_id": 1,
  "learning_mode_id": 1,
  "material_id": 1,
  "status": "completed",
  "score": 95,
  "max_score": 100,
  "time_spent": 15,
  "attempts_count": 2,
  "last_attempt_at": "2024-01-01T10:15:00Z",
  "completed_at": "2024-01-01T10:15:00Z",
  "notes": "Отличная работа!",
  "created_at": "2024-01-01T10:00:00Z",
  "updated_at": "2024-01-01T10:15:00Z"
}
```

## Статистика пользователя

```json
{
  "total_materials": 25,
  "completed_materials": 18,
  "total_score": 1650,
  "total_time_spent": 320,
  "active_modes": 3,
  "completion_rate": 72.0
}
```

## Типы материалов

- **text** - Текстовые уроки
- **video** - Видео материалы
- **quiz** - Викторины и тесты
- **game** - Обучающие игры
- **exercise** - Практические упражнения

## Статусы прогресса

- **not_started** - Не начато
- **in_progress** - В процессе
- **completed** - Завершено
- **failed** - Не пройдено

## Уровни сложности

### Режимы обучения
- **beginner** - Начинающий
- **intermediate** - Средний
- **advanced** - Продвинутый

### Материалы
- **1** - Очень легко
- **2** - Легко
- **3** - Средне
- **4** - Сложно
- **5** - Очень сложно

## Запуск приложения

```bash
# Установить зависимости
go mod tidy

# Собрать приложение
go build -o bin/api cmd/api/main.go

# Запустить (убедитесь, что PostgreSQL запущен)
./bin/api
```

## Переменные окружения

```bash
DATABASE_URL=postgresql://username:password@localhost:5432/dbname?sslmode=disable
SERVER_PORT=8080
```

## Примеры использования

### 1. Создание учебной программы по математике

```bash
# Создать режим обучения
curl -X POST http://localhost:8080/learning-modes \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Математика 1 класс",
    "description": "Основы математики для первоклассников",
    "category": "математика",
    "age_group": "6-7",
    "difficulty": "beginner"
  }'

# Добавить материалы
curl -X POST http://localhost:8080/learning-materials \
  -H "Content-Type: application/json" \
  -d '{
    "learning_mode_id": 1,
    "title": "Счет до 10",
    "description": "Учимся считать от 1 до 10",
    "material_type": "text",
    "difficulty": 1,
    "points": 50,
    "order_index": 1
  }'
```

### 2. Отслеживание прогресса ребенка

```bash
# Начать изучение
curl -X POST http://localhost:8080/learning-progress/start-material \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "material_id": 1
  }'

# Завершить материал
curl -X PUT http://localhost:8080/learning-progress/complete \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "material_id": 1,
    "score": 45,
    "time_spent": 10
  }'

# Получить статистику
curl http://localhost:8080/learning-progress/user/1/stats
```

Режим обучения теперь полностью интегрирован в ваше семейное приложение и готов к использованию!