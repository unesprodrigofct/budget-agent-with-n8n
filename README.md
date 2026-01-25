# Budget Agent with N8N

Budget estimation system integrated with N8N for form automation, budget calculation, and email notification workflow.

## System Architecture

```
User/Client
    |
    v
+-------------------+
|  N8N Form Trigger |
|   (Collect form   |
|   submission)     |
+--------+----------+
         |
         v
+-----------------------+
| Transform Form Data   |
| (Remap labels to     |
| expected field names)|
+---------+------------+
          |
          v
+---------------------------+
| API: POST /api/forms/     |
| submissions              |
| (Save form to database)  |
+----------+----------------+
           |
           v
+---------------------------+
| API: POST /api/budget/    |
| save                      |
| (Calculate + save budget) |
+----------+----------------+
           |
           v
+---------------------------+
| Extract Final Budget Data |
| (ID, amount, type)        |
+----------+----------------+
           |
           v
+---------------------------+
| Send Email with Budget    |
| (Gmail SMTP delivery)     |
+----------+----------------+
           |
           v
+---------------------------+
| Display Success Page      |
+---------------------------+
```

## Purpose

This project provides:

1. **Budget Calculation API**: REST API to calculate project budgets based on scope, complexity, urgency, and integrations
2. **Form Automation**: N8N workflow with native form trigger for collecting project details
3. **Data Persistence**: SQLite database storing form submissions and budget estimations
4. **Email Delivery**: Automated email notifications with budget estimates via Gmail SMTP
5. **Business Logic**: Configurable pricing rules and project type classifications

## Components

### Go API (Port 8000)

REST API for managing budgets and form submissions.

**Endpoints:**

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/api/forms/submissions` | Save form submission |
| GET | `/api/forms/submissions/:id` | Get submission by ID |
| GET | `/api/forms/submissions` | List submissions (paginated) |
| POST | `/api/budget/estimate` | Calculate budget (no save) |
| POST | `/api/budget/save` | Calculate and save budget |

**Directory Structure:**
```
apis/
├── main.go                 (API entrypoint)
├── go.mod / go.sum        (Dependencies)
├── Dockerfile.api
├── api/
│   ├── budget/            (Budget calculation and persistence)
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── models.go
│   ├── forms/             (Form submission management)
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── transformer.go
│   │   └── models.go
│   ├── config/            (Pricing and form configuration)
│   ├── routes/            (Route registration)
│   ├── shared/            (Logger, middleware, database)
│   └── migrations/        (SQL migrations)
```

### N8N (Port 5678)

Workflow automation platform.

**Workflow:** `n8n/workflows/budget-estimation-workflow-complete.json`

Workflow nodes:
1. Budget Estimation Form (Trigger)
2. Transform Form Data (Set node)
3. Save Form to Database (HTTP POST)
4. Calculate Budget with Rules (HTTP POST)
5. Extract Final Data (Set node)
6. Send Email (Email node)
7. Success Response (End page)

### SQLite Database

Three tables:

**form_submissions**
```
id (UUID)
form_data (JSON)
created_at (timestamp)
```

**budget_estimations**
```
id (UUID)
project_type (string)
project_scope (string)
team_size (int)
urgency (string)
has_integrations (bool)
estimated_budget (float)
created_at (timestamp)
```

**chat_logs**
```
(For future conversation tracking)
```

## Installation

### Prerequisites

- Docker and Docker Compose
- Port 8000 available (API)
- Port 5678 available (N8N)
- Gmail App Password (for email delivery)

### Setup Steps

```bash
# Clone and navigate
cd /home/rsilva/projects/budget-agent-with-n8n

# Configure Gmail credentials in docker-compose.yml
# SMTP_USER=your-email@gmail.com
# SMTP_PASS=your-app-password-16-chars
```

### Start Services

```bash
# Build and start all containers
docker-compose up -d --build

# Or start without rebuild
docker-compose up -d

# Check status
docker-compose ps
```

### Access Services

- N8N: http://localhost:5678 (admin / admin)
- API: http://localhost:8000
- Health: curl http://localhost:8000/health

### Import Workflow

1. Open N8N at http://localhost:5678
2. Create new workflow
3. Import: `n8n/workflows/budget-estimation-workflow-complete.json`
4. Configure Gmail SMTP credentials
5. Activate workflow (blue toggle)

## Project Types (Form)

The form offers these project type options:

- Internal tool
- Automation
- Data pipeline
- AI application
- Dashboard

**Complexity Levels:**
- Very simple
- Simple
- Medium
- Complex
- Very Complex

**Timeline Options:**
- ASAP
- 1-2 Weeks
- 1 Month
- 1-3 Months
- More than 3 Months

**Requirements Status:**
- Yes
- Partially
- No, I need help defining them

## Data Flow Details

### Step 1: User Fills Form

User accesses the N8N form and submits:
- Name
- Email
- Project type
- Description
- Complexity level
- Requirements status
- Desired timeline
- Additional notes
- Integration requirements (Yes/No)

### Step 2: N8N Transforms Data

The workflow transforms form data from format:
```json
{
  "What is your name": "John Doe",
  "What is your email address": "john@example.com",
  ...
}
```

To API format:
```json
{
  "What is your name": "John Doe",
  "What is your email address": "john@example.com",
  "What type of project": "Internal tool",
  ...
  "has_integrations": true
}
```

### Step 3: API Saves Form

Endpoint: `POST /api/forms/submissions`

The API:
1. Validates received data
2. Transforms form values to internal codes
3. Saves to `form_submissions` table
4. Returns submission ID

### Step 4: API Calculates and Saves Budget

Endpoint: `POST /api/budget/save`

The API:
1. Receives project data
2. Applies pricing rules (base + adjustments)
3. Calculates final budget
4. Saves to `budget_estimations` with UUID
5. Returns budget ID and estimated amount

**Price Calculation:**
```
Final Price = Base Price + Scope Adjustment + Urgency Fee + Integration Fee

Base Price (by type):
  - Internal tool: $12,000
  - Automation: $8,000
  - Data pipeline: $10,000
  - AI application: $20,000
  - Dashboard: $12,000

Scope Adjustment (multiplier):
  - Small: +0%
  - Medium: +0%
  - Large: +25%

Urgency Fee:
  - Low: +$0
  - Normal: +$1,500
  - High: +$3,900

Integration Fee:
  - No integrations: +$0
  - With integrations: +$1,000
```

### Step 5: N8N Extracts and Sends Email

N8N:
1. Extracts budget ID, amount, type, etc.
2. Prepares HTML email template
3. Sends via Gmail SMTP
4. Displays success page in form

### Step 6: Client Receives Email

Client receives email with:
- Estimated budget
- Project type
- Submission ID
- Disclaimer that this is initial estimate
- Contact information for discussion

## Environment Variables

**docker-compose.yml:**
```
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASS=your-16-char-app-password
SMTP_FROM=your-email@gmail.com
```

## Manual Testing

### 1. Test API Directly

```bash
# Health check
curl http://localhost:8000/health

# Calculate budget (no save)
curl -X POST http://localhost:8000/api/budget/estimate \
  -H "Content-Type: application/json" \
  -d '{
    "project_type": "web_app",
    "project_scope": "medium",
    "team_size": 3,
    "urgency": "high",
    "has_integrations": true
  }'

# Save budget
curl -X POST http://localhost:8000/api/budget/save \
  -H "Content-Type: application/json" \
  -d '{
    "project_type": "web_app",
    "project_scope": "medium",
    "team_size": 3,
    "urgency": "high",
    "has_integrations": true
  }'
```

### 2. Test via N8N

1. Open N8N
2. Activate workflow (blue toggle)
3. Click form link
4. Fill and submit data
5. Check email inbox

### 3. Check Database

```bash
# Enter container
docker exec -it budget-api sqlite3 /app/data/budget.db

# List form submissions
SELECT * FROM form_submissions;

# List saved budgets
SELECT * FROM budget_estimations;
```

## Troubleshooting

**Issue: Failed to connect to API**
- Check if API is running: `docker-compose ps`
- View logs: `docker logs budget-api`

**Issue: Email not sent**
- Verify SMTP credentials in docker-compose.yml
- Check if Gmail App Password is correct (16 characters)
- May need to enable "Less secure apps" in Gmail

**Issue: Form validation fails**
- Open browser console (F12)
- Check N8N logs

**Issue: Budget calculation incorrect**
- Check pricing file: `apis/config/pricing.yaml`
- Verify type mapping: `apis/config/forms.yaml`

## Documentation

- API Documentation: `docs/APIs.md`
- Database Architecture: `docs/DATABASE_ARCHITECTURE.md`
- N8N Setup: `n8n/README.md`
- Code Fixes Roadmap: `ROADMAP_CODE_FIXES.md`
- Testing Guide: `docs/TESTING_DOCUMENTATION_INDEX.md`

## Directory Structure

```
budget-agent-with-n8n/
├── apis/                        (Go API)
│   ├── main.go
│   ├── go.mod
│   ├── Dockerfile.api
│   ├── api/
│   │   ├── budget/
│   │   ├── forms/
│   │   ├── config/
│   │   ├── routes/
│   │   ├── shared/
│   │   └── migrations/
│   └── config/
│       ├── pricing.yaml        (Pricing rules)
│       └── forms.yaml          (Form configuration)
│
├── n8n/                         (Workflows)
│   ├── workflows/
│   │   ├── budget-estimation-workflow-complete.json
│   │   └── README.md
│   └── README.md
│
├── docker-compose.yml           (Container orchestration)
├── Dockerfile                   (N8N image)
├── Dockerfile.api              (Go API image)
│
├── email-template.html         (Email template)
├── form.html                   (Form HTML)
│
├── README.md                   (This file)
├── ROADMAP_CODE_FIXES.md       (Quality improvements roadmap)
├── postman_collection.json     (Postman tests)
└── requirements.txt            (Python dependencies)
```

## Code Standards

When modifying code:

1. Follow Go best practices from `.agents/go/code_review/rules.md`
2. No emojis in code or technical documentation
3. Comments in English
4. Test manually before commit
5. Update ROADMAP_CODE_FIXES.md if applicable

## Current Status

Date: January 25, 2026

Implemented:
- Go API with budget calculation and form endpoints
- SQLite database with 3 tables
- Complete N8N workflow with form trigger
- Email template and SMTP configuration
- Type conversion handling (BooleanOrString)
- Code review and quality roadmap

Pending:
- Unit tests
- Integration tests
- OpenAPI/Swagger documentation
- CI/CD pipeline

## Support

For issues, check:
- Container logs: `docker logs [service-name]`
- API documentation: `docs/APIs.md`
- Database schema: `docs/DATABASE_ARCHITECTURE.md`
- Workflow setup: `n8n/README.md`

