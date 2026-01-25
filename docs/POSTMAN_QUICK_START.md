# 🚀 Quick Start - Postman Testing

## 3-Minute Setup

### Step 1: Start the API
```bash
cd /home/rsilva/projects/budget-agent-with-n8n
docker-compose up budget-api
```

Wait for message: `API running on port 8000` ✓

### Step 2: Import Postman Collection
1. Open Postman
2. Click **Import** (top-left)
3. Choose `postman_collection.json` from the project root
4. Click **Import** button

### Step 3: Verify Base URL
1. Click collection name: **Budget Agent API**
2. Go to **Variables** tab
3. Verify `base_url` = `http://ttp://localhost:8000`:8000`
4. Click **Save**

### Step 4: Test Health Endpoint
1. Expand **Health Check**
2. Click **GET /health**
3. Click **Send**
4. Should see ✓ **200 OK**

## Test All Endpoints (5 minutes)

### Budget API Tests
1. **Small Web App** → Click Send → ✓ 200 OK
2. **Large Mobile App** → Click Send → ✓ 200 OK
3. **Data Project** → Click Send → ✓ 200 OK
4. **Small Automation** → Click Send → ✓ 200 OK
5. **Large AI App** → Click Send → ✓ 200 OK

### Error Handling Tests
1. **Invalid Project Type** → Click Send → ✗ 400 Bad Request
2. **Invalid Scope** → Click Send → ✗ 400 Bad Request

### Forms API Tests
1. **Submit Web Project** → Click Send → ✓ 201 Created
   - **Note the submission_id returned**
2. **Set Variable**
   - Click **Variables** tab
   - Find `submission_id`
   - Paste the ID from response
3. **Get Form** → Click Send → ✓ 200 OK
4. **List Forms** → Click Send → ✓ 200 OK

## Expected Results

### Budget Estimates
| Project Type | Scope | Urgency | Budget |
|--|--|--|--|
| Web App | Small | Normal | $9,600 |
| Mobile | Large | High | $30,250 |
| Data | Medium | Normal | $11,000 |
| Automation | Small | Low | $5,760 |
| AI App | Large | High | $40,000 |

### Error Tests
- Invalid type → `400 Bad Request`
- Invalid scope → `400 Bad Request`
- Missing field → `400 Bad Request`

## Collection Structure

```
📮 Budget Agent API
├── 🏥 Health Check
│   └── GET /health
├── 💰 Budget Estimation API
│   ├── Small Web App
│   ├── Large Mobile App
│   ├── Medium Data Project
│   ├── Small Automation
│   ├── Large AI App
│   ├── Error Test - Invalid Type
│   └── Error Test - Invalid Scope
└── 📋 Forms API
    ├── Submit Web Development
    ├── Submit Mobile App
    ├── Submit Data Pipeline
    ├── Get Form Submission
    └── List Form Submissions
```

## What Each Test Does

### ✅ Health Check
- Verifies API is running
- Should return status "ok"
- Takes <5ms

### ✅ Budget Estimation
- Calculates project budgets
- Tests all 5 project types
- Tests all 3 scopes
- Tests urgency multipliers
- Tests integration costs
- Takes 10-20ms per request

### ✅ Forms Submission
- Stores form data in database
- Maps form fields to budget parameters
- Calculates estimated budget
- Returns submission ID
- Takes 30-50ms

### ✅ Forms Retrieval
- Gets single form by ID
- Lists all forms with pagination
- Takes 20-30ms

### ✅ Error Handling
- Invalid project types rejected
- Invalid scopes rejected
- Missing fields rejected
- Clear error messages

## Database Verification

After running tests, verify data was stored:

```bash
# Check tables created
sqlite3 budget.db ".tables"

# Count form submissions
sqlite3 budget.db "SELECT COUNT(*) FROM form_submissions;"

# View sample submission
sqlite3 budget.db "SELECT id, estimated_budget FROM form_submissions LIMIT 5;"

# View budget estimations
sqlite3 budget.db "SELECT id, project_type, estimated_budget FROM budget_estimations LIMIT 5;"
```

## Troubleshooting

**API not responding?**
```bash
# Check if running
docker ps | grep budget-api

# View logs
docker logs budget-api

# Restart
docker-compose restart budget-api
```

**Wrong base URL?**
- Click collection → Variables tab
- Change `base_url` to your API location
- Save and retry

**Database not found?**
```bash
# Check if migrations ran
sqlite3 budget.db ".schema form_submissions"

# Manually run migrations
./apis/run-migrations.sh
```

## What's Next?

✅ All endpoints tested and working
✅ Database populated with test data
✅ Error handling verified

Next phases:
- [ ] Phase 4: Chat Logs Service
- [ ] Phase 5: n8n Integration
- [ ] Phase 6: Performance Testing

## Files Included

- `postman_collection.json` - Complete Postman collection
- `POSTMAN_TESTING_GUIDE.md` - Detailed testing guide
- `APIs.md` - Full API documentation
- `DATABASE_ARCHITECTURE.md` - Database schema docs

---

**You're ready to test! 🎉**

Start the API and import the collection into Postman.
