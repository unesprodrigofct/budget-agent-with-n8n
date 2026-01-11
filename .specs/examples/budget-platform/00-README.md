# Budget Estimation Platform – Complete Example

## Overview

This example demonstrates the complete **Spec-Driven Development** workflow for a production-grade backend system.

### The System
A platform that:
- Calculates project budgets based on predefined business rules
- Stores form submissions for audit and analysis
- Logs chat interactions for training and analytics
- Orchestrates workflows using n8n
- Runs entirely locally with Go APIs and SQLite

### Why This Example?

This demonstrates **professional backend architecture** suitable for:
- ✅ Portfolio/interview projects
- ✅ Microservices design
- ✅ Clear separation of concerns
- ✅ Deterministic business logic
- ✅ Stateless, scalable APIs

---

## 📖 How to Read This Example

Follow these files in order:

### 1. **01-constitution.md**
Read this first. It defines:
- Project vision and principles
- Tech stack choices (Go, n8n, SQLite)
- Development standards
- Why we separate concerns

**Time**: 5 min

---

### 2. **02-feature-spec.md**
Describes WHAT we're building:
- 3 APIs (Budget, Forms, Chat Logs)
- Business rules for budget calculation
- Data flowing through the system

**Key**: No tech stack mentioned - just behavior and business logic

**Time**: 10 min

---

### 3. **03-api-spec.md**
Defines the API contracts:
- Exact endpoints (POST /estimate, GET /forms/{id}, etc.)
- Request/response schemas
- Error handling
- Example cURL requests

**Key**: This is what clients call - must be precise

**Time**: 15 min

---

### 4. **04-implementation-plan.md**
Explains HOW we'll build it:
- Go folder structure (handlers, services, repositories)
- Database schema and migrations
- n8n workflow diagram
- Error handling strategy

**Key**: Architecture decisions based on the spec

**Time**: 15 min

---

### 5. **05-tasks.md**
Breaks down work into specific tasks:
- "Implement POST /estimate handler"
- "Create budget_calculations table"
- "Write unit tests for calculation logic"
- Dependencies and complexity estimates

**Key**: Everything is now actionable

**Time**: 10 min

---

## 🚀 Quick Understanding

### What Makes This "Spec-Driven"?

1. **Spec (02) defines behavior** → What budget calculation rules?
2. **Plan (04) defines architecture** → Go handlers? Gin framework?
3. **API (03) defines contracts** → What endpoint? What schema?
4. **Tasks (05) define work** → Specific implementations
5. **Code is just implementation** → Following the spec

### Key Separation

- ✅ **Spec doesn't mention Go** → Could be Python/Node/Rust
- ✅ **Plan explains tech choices** → WHY Go? WHY Gin?
- ✅ **API is contract** → What systems communicate
- ✅ **Tasks are granular** → One dev, 1-2 days per task

---

## 💡 How to Use This as Template

### Copy the Structure
```bash
# Copy this entire example
cp -r .specs/examples/budget-platform .specs/features/my-feature

# Rename files
cd .specs/features/my-feature
mv 01-constitution.md 01-spec.md
mv 02-feature-spec.md 02-spec.md
mv 03-api-spec.md 03-api.md
mv 04-implementation-plan.md 04-plan.md
mv 05-tasks.md 05-tasks.md
```

### Customize
1. Edit constitution with your principles
2. Edit feature spec with your requirements
3. Edit API spec with your endpoints
4. Edit plan with your architecture
5. Edit tasks with your work breakdown

---

## 🎯 Key Takeaways

### This Example Shows:
- ✅ Clear separation of concerns
- ✅ Business logic as spec, not code
- ✅ Deterministic, testable APIs
- ✅ How to think before coding
- ✅ How to document decisions

### Portfolio Value:
- ✅ Demonstrates mature engineering
- ✅ Shows system design thinking
- ✅ Proves ability to plan at scale
- ✅ Clear communication of intent

### Real-World Application:
- ✅ Microservices architecture pattern
- ✅ n8n orchestration strategy
- ✅ Stateless, horizontally scalable
- ✅ Suitable for production deployment

---

## 📋 Files in This Directory

| File | Purpose | Time |
|------|---------|------|
| `00-README.md` | This file - your guide | 2 min |
| `01-constitution.md` | Project principles | 5 min |
| `02-feature-spec.md` | What we're building | 10 min |
| `03-api-spec.md` | API contracts | 15 min |
| `04-implementation-plan.md` | How we'll build it | 15 min |
| `05-tasks.md` | Work breakdown | 10 min |

**Total Reading Time**: ~60 minutes (well-invested!)

---

## 🔗 Connections

### How Each File Relates

```
Constitution (01)
├─ Defines principles that guide all decisions
│
├─ Specification (02)
│  ├─ What we're building (based on principles)
│  │
│  ├─ API Spec (03)
│  │  ├─ Contract for each endpoint (based on spec requirements)
│  │  │
│  │  └─ Implementation Plan (04)
│  │     ├─ How to build it (based on API contracts)
│  │     │
│  │     └─ Tasks (05)
│  │        ├─ Specific work items (based on plan)
│  │        │
│  │        └─ Code
│  │           └─ Implementation (follows spec exactly)
```

### Quality Gates

Each document builds on the previous and must be approved:

1. ✅ **Constitution** → Team agrees on principles
2. ✅ **Feature Spec** → Product agrees on "what"
3. ✅ **API Spec** → API design review approved
4. ✅ **Implementation Plan** → Architecture review approved
5. ✅ **Tasks** → All work items assigned
6. ✅ **Code** → Implements specs, passes tests

---

## 🎓 Study Tips

### Read for Understanding (Not Memorization)
- Focus on HOW each phase connects
- Notice what's decided at each stage
- Understand WHY decisions are made

### Interactive Reading
- For each phase, ask: "What would I write?"
- For each endpoint in API spec, ask: "What code implements this?"
- For each task, ask: "How long would this take?"

### Apply to Your Project
After reading, try:
1. Write YOUR constitution
2. Write YOUR feature spec
3. Define YOUR API
4. Plan YOUR architecture
5. Break down YOUR tasks

---

## 🚀 Next Steps

1. **Read Phase 1**: `cat 01-constitution.md`
2. **Read Phase 2**: `cat 02-feature-spec.md`
3. **Read Phase 3**: `cat 03-api-spec.md`
4. **Read Phase 4**: `cat 04-implementation-plan.md`
5. **Read Phase 5**: `cat 05-tasks.md`
6. **Create Your Own**: Copy this structure for your feature

---

**Start Reading**: `cat 01-constitution.md` 📖
