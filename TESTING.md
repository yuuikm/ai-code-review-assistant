# AI Code Review Assistant - Test Script

## Quick Test Commands

### 1. Health Check
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "healthy",
  "time": "...",
  "version": "1.0.0"
}
```

### 2. Metrics API
```bash
curl http://localhost:8080/api/v1/metrics
```

Expected response:
```json
{
  "total_mrs_reviewed": 0,
  "total_issues_found": 0,
  "issues_by_category": {},
  "issues_by_severity": {},
  "average_review_time_seconds": 0,
  "hours_saved": 0,
  "money_saved_usd": 0,
  "uptime_seconds": ...
}
```

### 3. Manual Review Request (requires GitLab setup)
```bash
curl -X POST http://localhost:8080/api/v1/review \
  -H "Content-Type: application/json" \
  -d '{
    "project_id": 123,
    "mr_iid": 1
  }'
```

### 4. GitLab Webhook Test
Create a webhook in GitLab pointing to:
```
http://your-server:8080/webhook/gitlab
```

Events to subscribe:
- Merge Request events
- Note events (for chat)

## Environment Setup

Create `.env` file:
```env
# GitLab
GITLAB_URL=https://gitlab.com
GITLAB_TOKEN=your-token-here
GITLAB_WEBHOOK_SECRET=your-secret

# LLM - Option 1: Claude (рекомендуется для code review)
LLM_PROVIDER=claude
LLM_API_KEY=your-anthropic-key
LLM_MODEL=claude-3-5-sonnet-20241022

# LLM - Option 2: OpenAI
# LLM_PROVIDER=openai
# LLM_API_KEY=your-openai-key
# LLM_MODEL=gpt-4

# LLM - Option 3: DeepSeek
# LLM_PROVIDER=openai
# LLM_API_KEY=your-deepseek-key
# LLM_MODEL=deepseek-chat
# LLM_BASE_URL=https://api.deepseek.com

# LLM - Option 4: Groq
# LLM_PROVIDER=openai
# LLM_API_KEY=your-groq-key
# LLM_MODEL=llama-3.1-70b-versatile
# LLM_BASE_URL=https://api.groq.com/openai/v1

# LLM параметры (опционально)
LLM_TEMPERATURE=0.3
LLM_MAX_TOKENS=4096

# Server
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Logging
LOG_LEVEL=info
LOG_FORMAT=json

# Review Configuration
REVIEW_MAX_COMMENTS=20
REVIEW_MIN_CONFIDENCE=0.7
```

## Running the Application

### Option 1: Direct Run
```bash
go run cmd/server/main.go
```

### Option 2: Build and Run
```bash
go build -o bin/ai-code-review.exe cmd/server/main.go
./bin/ai-code-review.exe
```

### Option 3: Docker
```bash
docker-compose up --build
```

## Docker Testing

### Full Stack (Backend + Frontend)
```bash
# Запуск обоих сервисов
docker-compose up --build

# Backend API: http://localhost:8080
# Frontend Dashboard: http://localhost:3000
```

### Backend Only
```bash
docker build -t ai-code-review-assistant .
docker run -p 8080:8080 --env-file .env ai-code-review-assistant
```

### Makefile Commands
```bash
make docker-build  # Build Docker image
make docker-run    # Run Docker container
```

## Frontend Testing

```bash
cd frontend
npm install
npm run dev
```

Then open http://localhost:3000 in browser.

## Testing Flow

1. **Start backend server**
   ```bash
   go run cmd/server/main.go
   # или
   make run
   ```

2. **Start frontend** (optional)
   ```bash
   cd frontend
   npm install
   npm run dev
   # Откроется на http://localhost:3000
   ```

3. **Test health endpoint**
   ```bash
   curl http://localhost:8080/health
   ```

4. **Test metrics endpoint**
   ```bash
   curl http://localhost:8080/api/v1/metrics
   ```

5. **Configure GitLab webhook**
   - URL: `http://your-server:8080/webhook/gitlab`
   - Secret: значение из `GITLAB_WEBHOOK_SECRET`
   - Events: Merge Request events, Note events

6. **Create/Update a Merge Request** в GitLab

7. **Check bot comments** в MR

8. **Test chat feature**
   - Reply to bot comment с вопросом
   - Проверьте ответ AI бота

9. **Check dashboard metrics**
   - Откройте http://localhost:3000
   - Проверьте обновление метрик
