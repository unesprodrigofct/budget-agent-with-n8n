# N8N with Agent Framework

A clean, modular N8N setup integrated with an AI agent framework for code quality, security, observability, traceability, refactoring, and performance optimization.

## 🎯 Purpose

This project provides:

1. **N8N Automation Platform**: Workflow orchestration and automation
2. **Agent Framework**: Specialized LLM agents for different concerns
3. **Clean Architecture**: Minimal, focused project structure
4. **Production Ready**: Security, observability, and compliance built-in

## ✨ Key Components

### N8N Services
- **n8n**: Workflow automation platform (port 5678)
- **ollama**: Local LLM for AI capabilities (port 11434)

### Agent Framework (`.agents/`)

5 **Python Agents**:
- 🔍 **Code Review** - PEP 8, SOLID, design patterns
- 📊 **Observability** - Logs, metrics, traces, monitoring
- 📍 **Traceability** - Distributed tracing, audit trails, compliance
- ♻️ **Refactor** - Technical debt, code improvement
- 🔒 **Security Audit** - Vulnerabilities, threats, OWASP Top 10

5 **Go Agents**:
- 🔍 **Code Review** - Go idioms, concurrency, interfaces
- 📊 **Observability** - slog, Prometheus, OpenTelemetry
- 📍 **Traceability** - Trace propagation, correlation IDs
- ♻️ **Refactor** - Go patterns, package design
- ⚡ **Performance** - pprof, benchmarking, optimization

## 🚀 Quick Start

### 1. Start Services
```bash
bash iniciar-n8n.sh
```

### 2. Access N8N
```
http://localhost:5678
Credentials: admin / admin
```

### 3. Use Agents
See `.agents/README.md` for detailed agent usage

### 4. Example Workflows
Check `n8n/workflows/` for example automation workflows

# N8N with Agent Framework

A clean, modular N8N setup integrated with an AI agent framework for code quality, security, observability, traceability, refactoring, and performance optimization.

## 🎯 Purpose

This project provides:

1. **N8N Automation Platform**: Workflow orchestration and automation
2. **Agent Framework**: Specialized LLM agents for different concerns
3. **Clean Architecture**: Minimal, focused project structure
4. **Production Ready**: Security, observability, and compliance built-in

## ✨ Key Components

### N8N Services
- **n8n**: Workflow automation platform (port 5678)
- **ollama**: Local LLM for AI capabilities (port 11434)

### Agent Framework (`.agents/`)

**5 Python Agents:**
- 🔍 **Code Review** - PEP 8, SOLID, design patterns, security best practices
- 📊 **Observability** - Logs, metrics, traces, health checks, monitoring
- 📍 **Traceability** - Distributed tracing, audit trails, compliance (GDPR, HIPAA, PCI)
- ♻️ **Refactor** - Technical debt management, code improvement, architecture
- 🔒 **Security Audit** - Vulnerability assessment, threat modeling, OWASP Top 10

**5 Go Agents:**
- 🔍 **Code Review** - Go idioms, concurrency patterns, error handling
- 📊 **Observability** - slog, Prometheus metrics, OpenTelemetry
- 📍 **Traceability** - Trace context propagation, correlation IDs, audit logging
- ♻️ **Refactor** - Go patterns, package design, idioms
- ⚡ **Performance** - pprof profiling, benchmarking, memory optimization

Each agent includes:
- `rules.md` - Detailed role definition and assessment framework
- `README.md` - Practical usage guide and examples

## 🚀 Quick Start

### 1. Start Services

```bash
# Navigate to project
cd /home/rsilva/projects/budget-agent-with-n8n

# Start N8N and Ollama
bash iniciar-n8n.sh
```

### 2. Access N8N

```
http://localhost:5678
Default: admin / admin
```

### 3. Use Agents

See `.agents/README.md` for comprehensive agent framework documentation.

### 4. Example Workflows

See `n8n/workflows/` for example automation workflows.

## 📁 Project Structure

```
.
├── .agents/                    # Agent Framework
│   ├── README.md              # Agent framework overview
│   ├── python/
│   │   ├── code_review/       # Code quality review agent
│   │   ├── observability/     # Monitoring & visibility agent
│   │   ├── traceability/      # Tracing & audit agent
│   │   ├── refactor/          # Code improvement agent
│   │   └── security_audit/    # Security assessment agent
│   └── go/
│       ├── code_review/       # Go-specific code review
│       ├── observability/     # Go observability guide
│       ├── traceability/      # Go tracing guide
│       ├── refactor/          # Go refactoring guide
│       └── performance/       # Go performance optimization
├── n8n/
│   ├── workflows/             # N8N workflow definitions
│   └── README.md              # N8N setup guide
├── src/                       # Python source (minimal)
│   ├── main.py
│   ├── config/
│   ├── services/
│   ├── api/
│   ├── models/
│   ├── utils/
│   └── ...
├── forms/                     # HTML forms
│   └── index.html
├── data/                      # Data files and database
├── docker-compose.yml         # Docker configuration
├── iniciar-n8n.sh            # Startup script
├── pyproject.toml            # Python project config
├── requirements.txt          # Python dependencies
└── README.md                 # This file
```

## 🔄 How Agents Work

### Using with LLMs

Each agent has a `rules.md` file with a detailed role definition:

```
SYSTEM PROMPT:
[Content from .agents/python/code_review/rules.md]

USER QUERY:
Review this code: [code snippet]
```

### N8N Integration

Create workflows that invoke agents:

```
1. Trigger (PR opened, scheduled, etc.)
   ↓
2. Load agent rules from .agents/[language]/[agent]/rules.md
   ↓
3. Send to LLM with code/config as user message
   ↓
4. Process response and take action (post comment, create issue, etc.)
```

### Example: Automated Code Review on PR

```
Pull Request Created
→ GitHub Trigger
→ Get PR Code
→ Load Python Code Review Rules
→ Call OpenAI API with rules + code
→ Post review as PR comment
→ Set status: Request Changes (if critical issues)
```

## 📊 Agent Assessment Framework

All agents use consistent severity levels:

| Level | Symbol | Definition | Timeline |
|-------|--------|-----------|----------|
| CRITICAL | 🔴 | Must fix immediately | Now |
| MAJOR | 🟡 | Should fix soon | This sprint |
| MINOR | 🟢 | Nice to have | Backlog |

## 🎯 Common Use Cases

### Code Review
```
→ Automated PR analysis
→ Security vulnerability detection
→ Performance issue identification
→ Design pattern suggestions
```

### Observability
```
→ Design observability for new services
→ Audit existing monitoring
→ Plan observability improvements
```

### Traceability
```
→ Design distributed tracing
→ Audit compliance requirements
→ Plan trace instrumentation
```

### Refactoring
```
→ Identify technical debt
→ Plan refactoring initiatives
→ Assess refactoring impact
```

### Security
```
→ Security code review
→ Vulnerability assessment
→ Compliance verification
→ Threat modeling
```

## 🔧 Configuration

### N8N Setup

Credentials in `n8n_data/` volume (persisted across restarts).

### LLM Selection

Current: Ollama (local)

Alternative options:
- OpenAI API
- Anthropic Claude
- Google Vertex AI
- Hugging Face Inference

### Custom Agents

To add new agents:

1. Create directory: `.agents/[language]/[agent_name]/`
2. Add `rules.md` with role definition
3. Add `README.md` with practical guide
4. Document assessment criteria
5. Include examples

## 📚 Documentation

- **Agent Framework**: [`.agents/README.md`](.agents/README.md)
- **N8N Setup**: [`n8n/README.md`](n8n/README.md)
- **Python Agents**: See `.agents/python/[agent]/README.md`
- **Go Agents**: See `.agents/go/[agent]/README.md`

## 🔐 Security Considerations

For production:

- [ ] Use HTTPS for N8N
- [ ] Configure authentication
- [ ] Secure API credentials
- [ ] Enable audit logging
- [ ] Setup monitoring/alerting
- [ ] Regular backups
- [ ] Update dependencies regularly

## 🚀 Next Steps

1. **Explore agents**: Read `.agents/README.md`
2. **Create workflows**: Use `n8n/workflows/` as templates
3. **Customize agents**: Adapt `rules.md` for your needs
4. **Test integration**: Run example workflows
5. **Deploy**: Follow N8N deployment guides

## 🔗 Resources

- **N8N Docs**: https://docs.n8n.io
- **Agent Framework**: [`.agents/README.md`](.agents/README.md)
- **OWASP Top 10**: https://owasp.org/Top10/
- **NIST Cybersecurity**: https://www.nist.gov/cyberframework
- **OpenTelemetry**: https://opentelemetry.io

## 📝 License

See `LICENSE` file.

## 🎓 Quick Links

- [Agent Framework Overview](.agents/README.md)
- [Python Code Review Agent](.agents/python/code_review/rules.md)
- [Go Performance Agent](.agents/go/performance/rules.md)
- [Security Audit Agent](.agents/python/security_audit/rules.md)
- [N8N Workflows](n8n/workflows/)

---

**Built with N8N and LLM-powered agents for enterprise-grade code quality and compliance.**

---

**Start now!** Read `QUICK_START.md` to get started in 5 minutes.
