# 🌱 Spec-Driven Development Framework

## What is Spec-Driven Development?

**Spec-Driven Development** flips the script on traditional software development. Instead of code being king with specs as scaffolding, **specifications become executable and directly generate working implementations**.

This framework implements the methodology pioneered by [GitHub's Spec-Kit](https://github.com/github/spec-kit).

### Core Philosophy
- ✅ Specifications define the "what" and "why" before the "how"
- ✅ Rich specification creation using guardrails and principles
- ✅ Multi-step refinement rather than one-shot code generation
- ✅ Executable specs that drive implementation
- ✅ Heavy reliance on AI to interpret specifications

---

## 🔄 Five-Phase Workflow

```
┌─────────────────────────────────────────────────────┐
│  Phase 1: CONSTITUTION                              │
│  Define project vision, principles, standards       │
└────────────────────┬────────────────────────────────┘
                     ↓
┌─────────────────────────────────────────────────────┐
│  Phase 2: SPECIFY (What & Why)                      │
│  Define product scenarios, user stories, requirements
└────────────────────┬────────────────────────────────┘
                     ↓
┌─────────────────────────────────────────────────────┐
│  Phase 3: PLAN (How)                                │
│  Architecture, tech stack, API contracts, schema    │
└────────────────────┬────────────────────────────────┘
                     ↓
┌─────────────────────────────────────────────────────┐
│  Phase 4: TASKS (Breakdown)                         │
│  Convert plan into specific, implementable tasks    │
└────────────────────┬────────────────────────────────┘
                     ↓
┌─────────────────────────────────────────────────────┐
│  Phase 5: IMPLEMENT (Code)                          │
│  Write language-specific code following specs       │
└─────────────────────────────────────────────────────┘
```

---

## 📊 Framework Structure

```
.specs/
├── README.md                              ← You are here
├── CONSTITUTION.md                        ← Your project principles
│
├── templates/
│   ├── constitution.md                    # Template: Project governance
│   ├── feature-spec.md                    # Template: Product scenario (What & Why)
│   ├── api-spec.md                        # Template: API contracts (OpenAPI)
│   ├── implementation-plan.md             # Template: Architecture & stack (How)
│   ├── tasks.md                           # Template: Task breakdown
│   ├── python-spec.md                     # Template: Python implementation
│   └── go-spec.md                         # Template: Go implementation
│
├── examples/
│   └── budget-platform/                   ← Complete example!
│       ├── 00-README.md                   # Walkthrough guide
│       ├── 01-constitution.md             # Project principles
│       ├── 02-feature-spec.md             # System overview + APIs
│       ├── 03-api-spec.md                 # Endpoint contracts
│       ├── 04-implementation-plan.md      # Go + n8n architecture
│       └── 05-tasks.md                    # Specific work items
│
├── features/
│   └── [feature-name]/
│       ├── 01-spec.md                     # Feature specification
│       ├── 02-api.md                      # API definition
│       ├── 03-plan.md                     # Implementation plan
│       └── 04-tasks.md                    # Task breakdown
│
└── shared/
    ├── models.md                          # Shared domain models
    └── standards.md                       # Code standards
```

---

## 📖 Phase-by-Phase Guide

### 🎯 Phase 1: Constitution (Project Principles)

**Purpose**: Define project vision, principles, standards, and governance

**Template**: `templates/constitution.md`

**What you write**:
- Project vision statement
- Core principles (separation of concerns, tech choices, testing, deployment)
- Tech standards (languages, frameworks, style)
- Compliance and security requirements
- Development workflow

**Output**: `CONSTITUTION.md`

**Example**: See `examples/budget-platform/01-constitution.md`

---

### 🎯 Phase 2: Specify (Product Scenario)

**Purpose**: Define **what** you want to build and **why**, without tech details

**Template**: `templates/feature-spec.md`

**What you write**:
- Business requirements (functional + non-functional)
- User stories and use cases
- Data model (conceptual - what data exists)
- Acceptance criteria (how do we know it works)
- Edge cases and error scenarios
- Success metrics

**Key**: Focus on **behavior** and **value**, not implementation

**Output**: `features/[feature-name]/01-spec.md`

**Example**: See `examples/budget-platform/02-feature-spec.md`

---

### 🎯 Phase 3: Plan (Architecture & Tech)

**Purpose**: Define **how** you'll build it given the specification

**Templates**: 
- `templates/api-spec.md` (OpenAPI contracts)
- `templates/implementation-plan.md` (Architecture & tech stack)

**What you write**:
- Architecture diagram
- Technology stack choices with reasoning
- API endpoint structure
- Database schema
- Integration points (n8n, external services)
- Error handling strategy
- Deployment architecture

**Key**: This is where you make tech decisions **based on** the spec

**Outputs**: 
- `features/[feature-name]/02-api.md`
- `features/[feature-name]/03-plan.md`

**Example**: See `examples/budget-platform/03-api-spec.md` + `04-implementation-plan.md`

---

### 🎯 Phase 4: Tasks (Actionable Breakdown)

**Purpose**: Convert plan into specific, implementable tasks

**Template**: `templates/tasks.md`

**What you write**:
- Individual task list (implement endpoint X, create service Y, write test Z)
- Dependencies between tasks
- Estimated complexity (S/M/L)
- Testing strategy per task
- Success criteria

**Key**: Each task should be implementable by one person in 1-3 days

**Output**: `features/[feature-name]/04-tasks.md`

**Example**: See `examples/budget-platform/05-tasks.md`

---

### 🎯 Phase 5: Implement (Language-Specific Code)

**Purpose**: Write code following language-specific patterns

**Templates**: 
- `templates/python-spec.md`
- `templates/go-spec.md`

**What you write**:
- Implementation following the spec
- Unit tests
- Integration tests
- Code documentation

**Key**: Code is just the last phase - it should be straightforward if previous phases are solid

**Outputs**:
- Actual code repository
- Tests
- Deployment artifacts

---

## 🚀 Quick Start

### Option A: Create Your Own Feature

```bash
# 1. Create feature directory
mkdir -p .specs/features/my-awesome-feature

# 2. Copy templates
cp .specs/templates/feature-spec.md .specs/features/my-awesome-feature/01-spec.md
cp .specs/templates/api-spec.md .specs/features/my-awesome-feature/02-api.md
cp .specs/templates/implementation-plan.md .specs/features/my-awesome-feature/03-plan.md
cp .specs/templates/tasks.md .specs/features/my-awesome-feature/04-tasks.md

# 3. Fill in the specs
vim .specs/features/my-awesome-feature/01-spec.md
vim .specs/features/my-awesome-feature/02-api.md
vim .specs/features/my-awesome-feature/03-plan.md
vim .specs/features/my-awesome-feature/04-tasks.md

# 4. Start implementing!
```

### Option B: Learn from the Budget Platform Example

```bash
# Read the complete example
cat .specs/examples/budget-platform/00-README.md
cat .specs/examples/budget-platform/01-constitution.md
cat .specs/examples/budget-platform/02-feature-spec.md
cat .specs/examples/budget-platform/03-api-spec.md
cat .specs/examples/budget-platform/04-implementation-plan.md
cat .specs/examples/budget-platform/05-tasks.md

# Then copy the pattern for your feature
```

---

## 📝 Key Principles

| Principle | Meaning |
|-----------|---------|
| **Separate Concerns** | Specs define "what", plans define "how", code implements both |
| **Language Agnostic** | Feature specs should NOT mention Go/Python/tech - they describe behavior |
| **Progressive Refinement** | Each phase builds on previous; no backtracking |
| **Clarity Before Code** | Specs are reviewed and approved before coding starts |
| **Testable by Design** | Specs include acceptance criteria; tests verify them directly |
| **Reusable Templates** | Copy, customize, iterate; share patterns with team |

---

## ✅ Quality Gates

- ✅ **Constitution**: Team aligns on vision and standards
- ✅ **Spec**: Product and engineering agree on "what"
- ✅ **Plan**: Architecture reviewed and approved
- ✅ **Tasks**: All work items assigned and estimated
- ✅ **Code**: Implements spec, passes acceptance criteria

---

## 💡 Why This Matters

### For Portfolio/Interview
- ✅ Shows mature software engineering process
- ✅ Demonstrates clear thinking about architecture
- ✅ Proves ability to separate concerns
- ✅ Shows communication skills (writing clear specs)

### For Team
- ✅ Shared understanding of requirements
- ✅ Reduced back-and-forth during development
- ✅ Easier code review (just verify spec compliance)
- ✅ New team members can understand quickly

### For Quality
- ✅ Fewer surprises during implementation
- ✅ Natural place for edge case discussion
- ✅ Test cases already defined in spec
- ✅ Deterministic APIs and services

---

## 📚 Complete Example: Budget Estimation Platform

We provide a **complete, real-world example** showing how to use this framework:

### The System
- 3 Go APIs (Budget Estimation, Forms, Chat Logs)
- n8n orchestration
- SQLite storage
- Local-first design

### The Phases
1. **Constitution** → Project principles (tech stack, separation of concerns)
2. **Feature Spec** → What: 3 APIs for budget calculation and logging
3. **API Spec** → How: Endpoints, schemas, error handling
4. **Implementation Plan** → Architecture: service layers, database, n8n flow
5. **Tasks** → Breakdown: specific handlers, services, tests

**Start Here**:
```bash
cd .specs/examples/budget-platform/
cat 00-README.md
```

---

## 🔗 Helpful Resources

- [GitHub Spec-Kit](https://github.com/github/spec-kit) - Original framework
- [Specify CLI](https://github.com/github/spec-kit/blob/main/src/specify_cli) - Automation tool
- [OpenAPI 3.0 Spec](https://spec.openapis.org/oas/v3.0.0) - API standard
- [Domain-Driven Design](https://martinfowler.com/bliki/DomainDrivenDesign.html) - Architecture patterns
- [12 Factor App](https://12factor.net/) - Application design principles

---

## 🎓 Workflow Example

```
Day 1: Write Constitution + Feature Spec
  ↓
  Team reviews, gives feedback
  ↓
Day 2: Write API Spec + Implementation Plan
  ↓
  Architecture review with team leads
  ↓
Day 3: Write Task Breakdown
  ↓
  Assign tasks, estimate effort
  ↓
Day 4-10: Implement tasks following spec
  ↓
  Code review checks spec compliance
  ↓
Week 2: Deploy, gather feedback, iterate
```

---

## 📋 Checklist: Am I Ready to Code?

Before writing a single line of code, verify:

- [ ] Constitution is written and team-approved
- [ ] Feature spec clearly defines all requirements
- [ ] API spec has all endpoints with examples
- [ ] Implementation plan has architecture diagram
- [ ] All tasks are defined with dependencies
- [ ] Team knows what success looks like
- [ ] Tests are already written (TDD)
- [ ] Deployment plan is clear

If any box is unchecked → go back to specs!

---

**Build with clarity. Develop with confidence. Deliver with quality. 🚀**
