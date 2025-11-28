# AI Code Review Assistant

AI-агент для автоматизации code review в GitLab, помогающий сеньор-разработчикам проверять Merge Request'ы на соответствие стандартам и выявлять потенциальные ошибки.

## 📋 Описание

Система автоматически анализирует изменения в Merge Request'ах, проверяет соответствие стандартам разработки, выявляет потенциальные ошибки и формирует рекомендации по улучшению кода.

## 🎯 Основные функции

- ✅ Анализ изменений кода (diff) при создании/обновлении MR
- ✅ Оценка корректности реализации относительно описанного функционала
- ✅ Автоматическое комментирование с предложениями по улучшению
- ✅ Формирование резюме с рекомендацией: `merge` / `needs fixes` / `reject`
- ✅ Управление метками MR: `ready-for-merge`, `needs-review`, `changes-requested`
- ✅ Интерактивный чат с AI ботом в комментариях MR
- ✅ Система метрик и мониторинга производительности

## 🏗️ Архитектура проекта

```
ai-code-review-assistant/
├── cmd/
│   └── server/          # Основное приложение
├── internal/
│   ├── config/          # Конфигурация
│   ├── gitlab/          # GitLab API клиент
│   ├── analyzer/        # Анализ кода
│   ├── llm/             # Интеграция с LLM
│   ├── chat/            # Чат с AI ботом
│   ├── metrics/         # Система метрик
│   ├── prompts/         # Промпты для LLM
│   ├── reviewer/        # Генерация review
│   └── handler/         # HTTP handlers
├── frontend/            # React dashboard
├── pkg/                 # Публичные библиотеки
├── configs/             # Конфигурационные файлы
├── scripts/             # Утилиты и скрипты
├── docs/                # Документация
└── tests/               # Интеграционные тесты
```

## 🚀 Быстрый старт

### Требования

- Go 1.23+
- GitLab instance с API access
- API ключ для LLM (OpenAI, Claude, DeepSeek, Groq или др.)

### Установка

```bash
# Клонирование репозитория
git clone https://github.com/fortebank/ai-code-review-assistant.git
cd ai-code-review-assistant

# Установка зависимостей
go mod download

# Создание .env файла
cp .env.example .env
# Отредактируйте .env с вашими настройками
```

### Конфигурация

Создайте файл `.env` со следующими параметрами:

```env
# GitLab
GITLAB_URL=https://gitlab.example.com
GITLAB_TOKEN=your-gitlab-token
GITLAB_WEBHOOK_SECRET=your-webhook-secret

# LLM Provider (openai, claude, или кастомные OpenAI-совместимые)
LLM_PROVIDER=openai
LLM_API_KEY=your-llm-api-key
LLM_MODEL=gpt-4

# Для кастомных провайдеров (DeepSeek, Groq, и др.)
# LLM_BASE_URL=https://api.deepseek.com  # Для DeepSeek
# LLM_BASE_URL=https://api.groq.com/openai/v1  # Для Groq

# LLM параметры
LLM_TEMPERATURE=0.3
LLM_MAX_TOKENS=4096

# Server
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Logging
LOG_LEVEL=info
LOG_FORMAT=json
```

### Запуск

```bash
# Запуск сервера
go run cmd/server/main.go

# Или сборка и запуск
go build -o bin/ai-code-review cmd/server/main.go
./bin/ai-code-review

# Или используя Makefile
make run
```

### Docker

```bash
# Запуск с Docker Compose (backend + frontend)
docker-compose up --build

# Backend будет доступен на http://localhost:8080
# Frontend dashboard на http://localhost:3000

# Только backend
docker build -t ai-code-review-assistant .
docker run -p 8080:8080 --env-file .env ai-code-review-assistant

# Или используя Makefile
make docker-run
```

## 📊 Метрики успеха

| Категория | Метрика | Целевое значение |
|-----------|---------|------------------|
| **Performance** | Время анализа MR | ≤ 5 минут |
| **Performance** | Доля релевантных рекомендаций | ≥ 80% |
| **Business** | Снижение времени на review | ≥ 30% |
| **Usability** | Использование без обучения | ≥ 85% |

## 🛠️ Разработка

### Структура кода

- `cmd/server/` - точка входа приложения
- `internal/` - внутренняя бизнес-логика
  - `config/` - управление конфигурацией
  - `gitlab/` - интеграция с GitLab API
  - `llm/` - клиенты для LLM провайдеров
  - `analyzer/` - анализ кода
  - `reviewer/` - генерация review
  - `chat/` - обработка чата с ботом
  - `metrics/` - сбор метрик
  - `handler/` - HTTP обработчики
- `frontend/` - React dashboard с метриками
- `pkg/` - переиспользуемые библиотеки
- `configs/` - конфигурационные файлы
- `tests/` - тесты

### Makefile команды

```bash
make help          # Показать все доступные команды
make build         # Собрать приложение
make run           # Запустить приложение
make test          # Запустить тесты
make test-cover    # Тесты с покрытием
make clean         # Очистить артефакты сборки
make format        # Форматировать код
make lint          # Запустить линтер
make docker-build  # Собрать Docker образ
make docker-run    # Запустить Docker контейнер
```

### Запуск тестов

```bash
# Юнит-тесты
go test ./...
# или
make test

# Тесты с покрытием
go test -cover ./...
# или
make test-cover

# Интеграционные тесты
go test ./tests/integration/...
```

## 📝 Roadmap

### Phase 1: MVP ✅
- [x] Базовая структура проекта
- [ ] GitLab API интеграция
- [ ] LLM клиент
- [ ] Базовый анализ и комментирование
- [ ] Формирование резюме

### Phase 2: Enhanced Features
- [ ] Rules Engine
- [ ] Поддержка множества языков
- [ ] Метрики и мониторинг
- [ ] Dashboard

### Phase 3: Advanced
- [ ] Обучение на исторических данных
- [ ] Интеграция с Issue Tracker
- [ ] A/B тестирование

## 🤝 Contributing

1. Fork the project
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License.

## 📞 Контакты

Forte Bank - AI Development Team

Project Link: [https://github.com/fortebank/ai-code-review-assistant](https://github.com/fortebank/ai-code-review-assistant)
