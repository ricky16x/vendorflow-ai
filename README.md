# VendorFlow AI

VendorFlow AI is a vendor onboarding workflow application for the Zamp AI Solutions Analyst take-home case study (PS-2: Vendor Onboarding). It collects vendor details and supporting PDF documents, executes an 8-stage deterministic validation workflow in Go, uses the Google Gemini Developer API (backend-only) for structured PDF extraction, and persists every run, stage, and audit event in Supabase PostgreSQL.

## Architecture

- **Frontend (`frontend/`)**: Next.js (App Router), TypeScript, Tailwind CSS
- **Backend (`backend/`)**: Go + Gin REST API (`pgx/v5`, `net/http` Gemini integration, Supabase Storage REST client with local disk fallback)
- **Database (`database/`)**: Supabase PostgreSQL migrations (`001_initial_schema.sql`, `002_ai_extractions.sql`) and fictional seed data
- **Demo Samples (`demo-samples/`)**: Fictional PDFs (`northstar-company-registration.pdf`, `northstar-tax-certificate.pdf`)

## Prerequisites

- Go 1.24+
- Node.js 20+ and npm
- A Supabase project (PostgreSQL + private Storage bucket `vendor-documents`)
- A Google AI Studio API key (`GEMINI_API_KEY`) and model ID (`GEMINI_MODEL`, e.g. `gemini-2.5-flash`)

## Local Setup

### 1. Database & Storage (Supabase)
1. Create a Supabase project.
2. In the Supabase SQL Editor, run:
   - `database/migrations/001_initial_schema.sql`
   - `database/migrations/002_ai_extractions.sql`
   - `database/migrations/003_storage_security.sql`
3. Verify in Supabase Storage that the `vendor-documents` bucket is **private** (PDF only, 10 MB limit).

### 2. Environment Variables
Copy `.env.example` to `.env` at the repository root and fill in your credentials:
- `DATABASE_URL`: Supabase PostgreSQL connection string
- `SUPABASE_URL` and `SUPABASE_SERVICE_ROLE_KEY`: for private PDF storage (if omitted in local dev, the backend falls back to `./storage`)
- `GEMINI_API_KEY` and `GEMINI_MODEL`: backend-only Gemini configuration
- `ALLOWED_ORIGINS`: e.g. `http://localhost:3000`

For the frontend, copy `frontend/.env.example` to `frontend/.env.local` and set `NEXT_PUBLIC_API_BASE_URL=http://localhost:8080/api/v1`.

### 3. Run the Go Backend
```bash
cd backend
go run ./cmd/api
```
Health check: `GET http://localhost:8080/health` -> `{"status":"ok"}`.

### 4. Run the Next.js Frontend
```bash
cd frontend
npm install
npm run dev
```
Open `http://localhost:3000`.

## Running Tests

Run all Go unit and API tests (validation, country tax ID formats, name matching, decision engine, Gemini fallback/parsing, end-to-end edge cases, and HTTP handlers):
```bash
cd backend
go test -v ./...
```

Build the frontend for production verification:
```bash
cd frontend
npm run build
```

## Deployment

- **Backend (Render)**: Deploy using `render.yaml` and `backend/Dockerfile`. Set `DATABASE_URL`, `SUPABASE_URL`, `SUPABASE_SERVICE_ROLE_KEY`, `ALLOWED_ORIGINS`, `GEMINI_API_KEY`, and `GEMINI_MODEL` in Render's dashboard.
- **Frontend (Vercel)**: Import the repo with root directory `frontend` and set `NEXT_PUBLIC_API_BASE_URL` to your Render API URL (`/api/v1`).

## Important Scope Note
This MVP validates submitted data, configured tax ID formats, document presence, and AI-extracted field consistency. It does not perform live government registry lookups, bank account ownership verification, or sanctions screening. Uncertain or discrepant cases are marked `PENDING` for human review.
