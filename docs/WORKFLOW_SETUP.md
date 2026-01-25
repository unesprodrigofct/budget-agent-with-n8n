# Budget Estimation Workflow Setup

## Workflow Overview

The "Budget Estimation Workflow" automates the entire budget estimation process:

1. **Webhook** - Receives HTTP requests with project data
2. **Transform to Form Data** - Formats data to API standard
3. **Save to Database via API** - Sends data to Go API (POST /api/forms/submissions)
4. **Extract Budget Data** - Extracts estimated budget information
5. **Send Email with Budget** - Sends formatted email with budget
6. **Return Success Response** - Returns confirmation to client

## How to Import the Workflow

### Option 1: Import via JSON file (RECOMMENDED)

1. Open n8n at `http://localhost:5678`
2. Click on **"Workflows"** in the top menu
3. Click on **"Import"** button (top right corner)
4. Copy the content of `budget-estimation-workflow.json`
5. Paste it in the text field and click **"Import"**
6. The workflow will be created and ready to use!

### Option 2: Create Manually

If you prefer to create it manually, follow these steps:

#### Step 1: Webhook (Receive data)
- Add "Webhook" node
- Configure:
  - Path: `budget-estimation`
  - Response Mode: "When last node finishes"

#### Step 2: Transform to Form Data
- Add "Set" node
- Map JSON fields to API standard:
  ```json
  {
    "What is your name": "{{ $json.name }}",
    "What is your email address": "{{ $json.email }}",
    "What type of project do you want to build": "{{ $json.project_type }}",
    "Briefly describe your project goal": "{{ $json.description }}",
    "How complex is the project": "{{ $json.complexity }}",
    "Do you already have clear requirements defined": "{{ $json.requirements_status }}",
    "Desired timeline for delivery": "{{ $json.timeline }}",
    "Any additional notes or constraints": "{{ $json.notes }}",
    "has_integrations": "{{ $json.has_integrations }}"
  }
  ```

#### Step 3: Save to Database via API
- Add "HTTP Request" node
- Configure:
  - Method: POST
  - URL: `http://budget-api:8000/api/forms/submissions`
  - Send Body: ✓ (marked)
  - Body Parameters: Pass all transformed fields

#### Step 4: Extract Budget Data
- Add "Set" node
- Extract relevant data from response:
  ```json
  {
    "submission_id": "{{ $json.id }}",
    "email": "{{ $nodes['Transform to Form Data'].json['What is your email address'] }}",
    "estimated_budget": "{{ $json.estimated_budget }}",
    "currency": "{{ $json.currency }}",
    "project_type": "{{ $json.project_type }}"
  }
  ```

#### Step 5: Send Email with Budget
- Add "Send Email" node
- Configure:
  - To Email: `{{ $json.email }}`
  - Subject: `Your Project Budget Estimation - {{ $json.project_type }}`
  - HTML Message: Use HTML template (see below)

#### Step 6: Return Success Response
- Add "Respond to Webhook" node
- Configure success response in JSON

## Example Payload (Request)

```json
{
  "name": "John Smith",
  "email": "john@example.com",
  "project_type": "Internal tool",
  "description": "Inventory management system",
  "complexity": "Medium",
  "requirements_status": "Partially",
  "timeline": "1 Month",
  "notes": "Needs Stripe integration",
  "has_integrations": true
}
```

## Accepted Values for Fields

### project_type
- Internal tool
- Automation
- Data pipeline
- AI application
- Dashboard

### complexity
- Very simple
- Simple
- Medium
- Complex
- Very Complex

### requirements_status
- Yes
- Partially
- No, I need help defining them

### timeline
- ASAP
- 1-2 Weeks
- 1 Month
- 1-3 Months
- More than 3 Months

### integrations
- Yes / No (or true/false)

## Success Response

```json
{
  "success": true,
  "message": "Budget estimation completed and email sent",
  "submission_id": "54cb1a21-2fa1-4bee-918d-fcf238136da0",
  "estimated_budget": 13000
}
```

## Testing the Workflow

### Via cURL

```bash
curl -X POST http://localhost:5678/webhook/budget-estimation \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "project_type": "Internal tool",
    "description": "Test project",
    "complexity": "Medium",
    "requirements_status": "Partially",
    "timeline": "1 Month",
    "notes": "Test notes",
    "has_integrations": true
  }'
```

### Via Postman

1. Create a new POST request
2. URL: `http://localhost:5678/webhook/budget-estimation`
3. Headers: `Content-Type: application/json`
4. Body (raw JSON): Use the example payload above
5. Click "Send"

## Required Environment Variables

For the Email node to work, you need to configure:

In n8n Settings > Credentials, add email credentials:
- **SMTP Server**: your SMTP server (e.g., smtp.gmail.com)
- **Port**: SMTP port (usually 587 or 465)
- **Username**: your email
- **Password**: password or app password

Or set as environment variables in docker-compose:
```yaml
environment:
  - N8N_SMTP_HOST=smtp.gmail.com
  - N8N_SMTP_PORT=587
  - N8N_SMTP_USER=your-email@gmail.com
  - N8N_SMTP_PASS=your-password
```

## Complete Workflow Flow

```
┌─────────┐
│ Webhook │ (Receives project data)
└────┬────┘
     │
     ▼
┌──────────────────────┐
│ Transform to Form    │ (Maps to API format)
│      Data            │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Save to Database     │ (POST /api/forms/submissions)
│      via API         │ (Stores in SQLite)
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Extract Budget       │ (Extracts response data)
│      Data            │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Send Email with      │ (Formatted email with budget)
│      Budget          │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Return Success       │ (Webhook response)
│    Response          │
└──────────────────────┘
```

## Troubleshooting

### Email is not being sent
- Check email credentials in n8n
- Confirm SMTP server is accessible
- Check n8n logs: `docker logs budget-agent-n8n`

### Error calling Budget API
- Verify Go API is running: `docker ps | grep budget-api`
- Test the endpoint manually: `curl http://localhost:8000/health`
- Check API logs: `docker logs budget-api`

### Webhook URL doesn't work
- Make sure workflow is **ACTIVE** (blue toggle)
- Correct URL: `http://localhost:5678/webhook/budget-estimation`
- For external access, use the configured N8N_HOST

## Next Steps

1. ✅ Workflow created and ready to use
2. Configure email credentials
3. Activate the workflow (blue toggle)
4. Test with example payload
5. Integrate with your frontend/form
