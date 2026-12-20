# Paper Compliance Assistant

A web application for checking scientific papers against conference requirements and generating evidence-based recommendations.

Astana IT University · Software Engineering

## Status

PA2 design and proof-of-concept stage: standalone UX demo, basic PDF/DOCX intake validation in Go, offline Go evaluation adapter, PDF text extraction PoC, and rule-based/mock semantic evaluation. These are tested separately; the integrated Vue/Go/FastAPI application, SQLite persistence and live OpenAI integration are still planned.

## Planned stack

Vue 3, TypeScript, Tailwind CSS, Pinia, Go, SQLite, Python, FastAPI, REST/JSON, OpenAI API and Docker Compose. SQLite is selected for the local single-user MVP. The parser library and AI model remain provisional.

## Structure

| Directory | Purpose |
| --- | --- |
| `frontend/` | Vue application |
| `backend/` | Go API and application logic |
| `ai/` | Internal Python/FastAPI service |
| `docs/` | Technical specifications |
| `diagrams/` | Editable architecture diagrams |
| `prototype/` | Standalone UX demo |
| `tests/` | Prototype regression tests |

## Run and test

Open `prototype/index.html` in a browser. It requires no API key or installation.

```bash
node tests/prototype_smoke.cjs
cd backend
go test ./...
```

Use Node.js 22+ and Go 1.23+. The prototype tests use a simulated DOM; the Go tests cover document intake and the offline evaluation adapter, not the complete application. Python PoC reproduction: [Extraction](ai/poc/extraction/README.md) · [Hybrid evaluation](ai/poc/hybrid/README.md).

## Documentation

[Requirements](docs/06_requirements.md) · [Architecture](docs/07_architecture.md) · [API contract](docs/API_CONTRACT.md) · [Evaluation plan](docs/09_evaluation.md) · [Project plan](docs/08_project_plan.md)

## Team

- [Saylaubekov Talgat Yerkhanuly](https://github.com/sajltaha) — Frontend, Backend, Integration
- [Nuryshev Kaisar Serikuly](https://github.com/stqnlee) — UI/UX, AI, Document Processing

Supervisor: Soltan Gulzhan Zheksenbayevna.

[YouTrack board](https://paper-compliance-assistant.youtrack.cloud/agiles/204-1/current) · [First checkpoint archive](https://github.com/sajltaha/paper-compliance-assistant/tree/prob-period-1)
