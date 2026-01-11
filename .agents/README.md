# N8N Agent Framework

A comprehensive set of specialized agents designed to enhance code quality, security, observability, and system reliability through N8N workflows.

## 📋 Overview

This framework provides LLM-ready agents organized by language and specialty, each with detailed role definitions and assessment criteria to ensure consistent, high-quality guidance.

## 🎯 Agent Categories

### Python Agents

#### 1. **Code Review Agent** (`python/code_review/`)
Comprehensive code analysis for quality and best practices.

- **Role**: Senior Code Review Specialist
- **Expertise**: Code quality, design patterns, security, performance, testing
- **Focus**: PEP 8, SOLID principles, OWASP Top 10
- **Files**: `rules.md`, `README.md`

**Use Cases:**
- Automated PR code review
- Code quality gate enforcement
- Knowledge sharing through feedback

#### 2. **Observability Agent** (`python/observability/`)
System monitoring and visibility implementation.

- **Role**: Senior Observability Architect
- **Expertise**: Logs, metrics, traces, health checks
- **Focus**: OpenTelemetry, Prometheus, ELK, SLO/SLI
- **Files**: `rules.md`, `README.md`

**Use Cases:**
- Design observability for new services
- Audit existing monitoring
- Improve incident response

#### 3. **Traceability Agent** (`python/traceability/`)
Distributed tracing and audit trail implementation.

- **Role**: Senior Traceability & Compliance Architect
- **Expertise**: Distributed tracing, audit logs, data lineage, compliance
- **Focus**: W3C Trace Context, GDPR, HIPAA, PCI-DSS
- **Files**: `rules.md`, `README.md`

**Use Cases:**
- Design trace instrumentation
- Compliance audit preparation
- Root cause analysis guidance

#### 4. **Refactor Agent** (`python/refactor/`)
Technical debt management and code improvement.

- **Role**: Senior Software Architect & Refactoring Specialist
- **Expertise**: Refactoring patterns, architecture, technical debt
- **Focus**: SOLID, design patterns, performance
- **Files**: `rules.md`, `README.md`

**Use Cases:**
- Identify refactoring opportunities
- Plan technical debt reduction
- Improve code maintainability

#### 5. **Security Audit Agent** (`python/security_audit/`)
Comprehensive security assessment and vulnerability management.

- **Role**: Senior Security Architect & Threat Assessment Expert
- **Expertise**: Application security, threat modeling, compliance
- **Focus**: OWASP Top 10, NIST, CIS Controls
- **Files**: `rules.md`, `README.md`

**Use Cases:**
- Security code review
- Vulnerability assessment
- Compliance verification

### Go Agents

#### 1. **Code Review Agent** (`go/code_review/`)
Go-specific code quality and best practices.

- **Role**: Senior Code Review Specialist (Go)
- **Expertise**: Go idioms, concurrency, interfaces, performance
- **Focus**: Error handling, goroutine management, package design
- **Files**: `rules.md`, `README.md`

#### 2. **Observability Agent** (`go/observability/`)
Go-specific observability implementation.

- **Role**: Senior Observability Architect (Go)
- **Expertise**: slog, Prometheus, OpenTelemetry
- **Focus**: Structured logging, metrics, traces
- **Files**: `rules.md`, `README.md`

#### 3. **Traceability Agent** (`go/traceability/`)
Go-specific distributed tracing.

- **Role**: Senior Distributed Systems Architect (Go)
- **Expertise**: OpenTelemetry, trace propagation, audit logging
- **Focus**: Context propagation, correlation IDs
- **Files**: `rules.md`, `README.md`

#### 4. **Refactor Agent** (`go/refactor/`)
Go-specific refactoring guidance.

- **Role**: Senior Go Architect & Refactoring Specialist
- **Expertise**: Go patterns, concurrency, package structure
- **Focus**: Idiomatic Go, interface design
- **Files**: `rules.md`, `README.md`

#### 5. **Performance Agent** (`go/performance/`)
Go performance optimization and profiling.

- **Role**: Senior Go Performance Engineer
- **Expertise**: pprof, benchmarking, optimization
- **Focus**: CPU, memory, concurrency optimization
- **Files**: `rules.md`, `README.md`

## 🔄 How to Use

### With LLMs

Each agent has a `rules.md` file containing a detailed role definition and assessment framework. Use as a system prompt:

```
SYSTEM: [Read content of rules.md]

USER: Review this code: [code]
```

### With N8N

Create workflows that invoke agents:

```json
{
  "name": "Code Review Workflow",
  "nodes": [
    {
      "name": "Load Rules",
      "type": "httpRequest",
      "url": "file:///.agents/python/code_review/rules.md"
    },
    {
      "name": "Get Code",
      "type": "githubTrigger",
      "event": "pull_request"
    },
    {
      "name": "Review with Agent",
      "type": "openai",
      "systemPrompt": "{{$node['Load Rules'].data}}",
      "userMessage": "Review:\n{{$node['Get Code'].data.code}}"
    },
    {
      "name": "Post Review",
      "type": "githubComment"
    }
  ]
}
```

### With CLI

Read the rules and README for each agent:

```bash
# Python Code Review
cat .agents/python/code_review/rules.md
cat .agents/python/code_review/README.md

# Go Performance
cat .agents/go/performance/rules.md
cat .agents/go/performance/README.md
```

## 📊 Agent Assessment Framework

Each agent uses a consistent severity model:

| Level | Definition | Timeline | Action |
|-------|-----------|----------|--------|
| 🔴 **CRITICAL** | Must fix immediately | Now | Block deployment |
| 🟡 **MAJOR** | Should fix soon | This sprint | Schedule fix |
| 🟢 **INFO** | Nice to have | Backlog | Consider later |

## 🎓 Role-Based Prompting

Agents are defined by their expertise and perspective:

- **Code Review**: Focuses on maintainability, correctness, performance
- **Observability**: Focuses on visibility, debugging, incident response
- **Traceability**: Focuses on tracking, compliance, audit trails
- **Refactor**: Focuses on architecture, technical debt, maintainability
- **Security**: Focuses on vulnerabilities, threats, compliance

Each role has specific knowledge domains and assessment criteria.

## 🚀 Integration Patterns

### 1. **Code Quality Gates**
```
Pull Request → Code Review Agent → Pass/Fail → Merge/Block
```

### 2. **Continuous Monitoring**
```
Scheduled → Observability Agent → Health Check → Alert
```

### 3. **Security Scanning**
```
Commit → Security Agent → Vulnerability Report → Dashboard
```

### 4. **Performance Analysis**
```
Benchmark Test → Performance Agent → Analysis → Optimization Plan
```

### 5. **Compliance Audits**
```
Monthly → Traceability Agent → Audit Report → Compliance Dashboard
```

## 📁 Directory Structure

```
.agents/
├── python/
│   ├── code_review/
│   │   ├── rules.md
│   │   └── README.md
│   ├── observability/
│   │   ├── rules.md
│   │   └── README.md
│   ├── traceability/
│   │   ├── rules.md
│   │   └── README.md
│   ├── refactor/
│   │   ├── rules.md
│   │   └── README.md
│   └── security_audit/
│       ├── rules.md
│       └── README.md
├── go/
│   ├── code_review/
│   │   ├── rules.md
│   │   └── README.md
│   ├── observability/
│   │   ├── rules.md
│   │   └── README.md
│   ├── traceability/
│   │   ├── rules.md
│   │   └── README.md
│   ├── refactor/
│   │   ├── rules.md
│   │   └── README.md
│   └── performance/
│       ├── rules.md
│       └── README.md
└── README.md (this file)
```

## 🔗 Shared Resources

The `shared/` directory contains common resources:

- Best practices guides
- Standards references
- Integration templates
- Example workflows

## 💡 Best Practices

### For Agent Users
1. **Read the role definition** first
2. **Understand the assessment criteria**
3. **Provide context** (code, requirements, constraints)
4. **Ask specific questions** rather than vague requests
5. **Iterate** with clarification and refinement

### For Agent Development
1. **Keep roles focused** (one responsibility per agent)
2. **Use consistent framework** (severity levels, checklists)
3. **Include examples** (good and bad patterns)
4. **Link to standards** (OWASP, NIST, PEP 8, etc.)
5. **Maintain balance** (pragmatism vs. perfection)

## 📚 Related Documentation

- **N8N**: https://docs.n8n.io
- **OpenAI API**: https://platform.openai.com/docs
- **OWASP Top 10**: https://owasp.org/Top10/
- **NIST Cybersecurity**: https://www.nist.gov/cyberframework
- **OpenTelemetry**: https://opentelemetry.io
- **PEP 8**: https://pep8.org

## 🤝 Contributing

To add or improve agents:

1. Create agent directory in appropriate language folder
2. Write `rules.md` with detailed role and criteria
3. Write `README.md` with practical guidance
4. Include examples and use cases
5. Document integration patterns

## 📝 License

This agent framework is part of the N8N Budget Agent project.

## 🎯 Quick Links

- [Python Code Review Agent](python/code_review/rules.md)
- [Go Code Review Agent](go/code_review/rules.md)
- [Security Audit Agent](python/security_audit/rules.md)
- [Observability Agent](python/observability/rules.md)
- [Performance Agent (Go)](go/performance/rules.md)

---

**Remember**: Good agents provide consistent, actionable guidance. Use them to build better software, faster.
