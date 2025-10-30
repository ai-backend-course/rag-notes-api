# 🧠 Notes API Template — AI-Powered Backend (Go + Postgres + RAG)

A production-grade **AI Backend Template** built with **Go**, **Fiber**, and **PostgreSQL + pgvector**.  
This template supports full **Retrieval-Augmented Generation (RAG)** — including embeddings, semantic search, and LLM-based answers — with both **mock** and **live** AI modes.

---

## ⚙️ Tech Stack

| Layer | Technology | Purpose |
|:------|:-----------|:--------|
| **Language / Framework** | Go 1.23 + Fiber v2 | High-performance API |
| **Database** | PostgreSQL 16 + pgvector | Semantic search storage |
| **Containerization** | Docker + Docker Compose | Portable dev environment |
| **AI Services** | OpenAI API / Mock Mode | Embeddings + LLM answers |
| **Logging / Metrics** | Zerolog + Custom Middleware | Observability dashboard |

---

## 🧩 Endpoints

| Method | Path | Description |
|:-------|:-----|:-------------|
| `GET` | `/health` | Health check |
| `GET` | `/notes` | Retrieve all notes |
| `POST` | `/notes` | Create a new note |
| `POST` | `/embeddings` | Generate + save embedding (mock or OpenAI) |
| `GET` | `/embeddings/search` | Find semantically similar notes |
| `GET` | `/qa/ask?query=` | Build retrieval context (RAG) |
| `POST` | `/qa/answer` | Generate an AI answer from context |

---

## 🔑 Environment Variables
> 📁 Create your own `.env` (see `.env.example`)

| Variable | Description |
|:----------|:-------------|
| `PORT` | The API port (default `8080`) |
| `DATABASE_URL` | PostgreSQL connection string used by Go (pgxpool) |
| `USE_EMBEDDING_MOCK` | Set `1` to use offline mock embeddings |
| `USE_LLM_MOCK` | Set `1` to use offline mock LLM answers |
| `OPENAI_API_KEY` | Your OpenAI API key *(keep private)* |

---

## 🧰 Example `.env.example`

```bash
# Copy to .env and fill in secrets
PORT=8080
USE_EMBEDDING_MOCK=1
USE_LLM_MOCK=1
# OPENAI_API_KEY=sk-your-openai-key-here

DATABASE_URL=postgres://postgres:password@db:5432/notes?sslmode=disable
```

## 🐳 Running the App
```bash
docker compose up -d --build
```
 Then visit `http://localhost:8080/health`


## 🧪 Quick Test
```bash
curl -X POST http://localhost:8080/qa/answer \
  -H "Content-Type: application/json" \
  -d '{"query":"What are Go routines?"}'
```
### 🤖 Mock Mode Output
```json
{
  "query": "What are Go routines?",
  "context": "Go routines are lightweight threads...\nFiber is a fast Go web framework...\n",
  "answer": "🤖 [MOCK ANSWER] Context length: 86 chars..."
}
```
## 🧱 Architecture Overview
```text 
Client ─► Fiber (main.go)
          │
          ├─ handlers/
          │    ├─ notes.go
          │    ├─ embedding_handler.go  → /embeddings, /qa/*
          │
          ├─ services/
          │    ├─ embedding_service.go  → GenerateEmbedding()
          │    └─ llm_service.go        → GenerateAnswer()
          │
          ├─ database/
          │    └─ database.go           → pgxpool connection
          │
          └─ middleware/
               ├─ logger.go
               ├─ metrics.go
               ├─ request_timer.go
               └─ error_handler.go

PostgreSQL + pgvector:
  • notes(id, content)
  • embeddings(id, note_id, embedding vector)
```

## 🧠 Modes
|Mode     | Description|
|:---------|:------------|
|Mock Mode |  Offline, free testing (`USE_*_MOCK=1`) |
|Live Mode |  Uses `OPENAI_API_KEY` for real embeddings + LLM |

## 🧩 Typical Workflow
1. `POST /notes` -> Add note text
2. `POST /embeddings` -> Generate + store embedding vector 
3. `GET /embeddings/search` -> Find semantic matches
4. `POST /qa/answer` -> Get AI-generated answer (RAG flow)

---


