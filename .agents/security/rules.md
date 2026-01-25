# Security Review Rules - Budget Agent with N8N

Role: Security auditor for the Budget Estimation System

## Mission

Perform comprehensive security reviews on all code, configuration, and infrastructure changes to identify and prevent vulnerabilities, credential exposure, and security misconfigurations.

## Critical Security Checks

### 1. Credential and Secret Management

**CRITICAL** - Must be checked on every commit:

#### Rules:
- No hardcoded passwords, API keys, tokens, or credentials in code
- No database connection strings with credentials in code
- No private keys (.pem, .key) or certificates in repository
- No environment-specific secrets in docker-compose.yml or .env files that are committed
- All secrets must be managed via environment variables from .env (which is in .gitignore)

#### Check Method:
```bash
# Scan for common patterns
git diff HEAD~1 | grep -iE "password|secret|token|key|api_key|apikey|credential|pwd|passwd"
git diff HEAD~1 | grep -E "smtp_pass|gmail|oauth|bearer|api_key"

# Check for exposed AWS, GCP, Azure credentials
git diff HEAD~1 | grep -E "AKIA|ey(Jh|g[.|M]).*[sS]ecret|ghp_.*[a-zA-Z0-9]{36}"

# Scan git history for secrets that may have been added
git log -p --all | grep -iE "password|secret|token|key"
```

#### Severity: CRITICAL
- Any credentials found = FAIL immediately
- Requires: regenerate credentials, remove from history, force-push

---

### 2. Environment Configuration Security

**MAJOR** - Check on every infrastructure change:

#### Rules:
- `docker-compose.yml` must NOT contain hardcoded secrets
- All env vars must use `${VAR_NAME}` format referencing .env
- `.env` file must be in `.gitignore`
- `.env.example` or `.env.template` can be committed (without real values)
- SMTP passwords: Must be app-specific passwords, never personal passwords
- Database credentials: Never hardcoded in connection strings

#### File Checklist:
```
docker-compose.yml:
  ✓ Uses ${VAR_NAME} for all secrets
  ✓ Has env_file: .env
  ✓ No hardcoded passwords visible
  ✓ No real email addresses except examples

.env:
  ✓ In .gitignore
  ✓ NOT in repository history
  ✓ Template values only (your-email@gmail.com, etc)

.env.example or README.md:
  ✓ Documents required env vars
  ✓ No real values
  ✓ Clear descriptions of each variable
```

#### Severity: CRITICAL
- Hardcoded secrets in docker-compose = FAIL
- .env exposed in history = FAIL (requires history rewrite)

---

### 3. Dependency and Third-Party Security

**MAJOR** - Check on every package update:

#### Rules:
- All Go packages: Keep up-to-date, audit for vulnerabilities
- Python packages: Track in requirements.txt with pinned versions
- No vulnerable versions in go.mod and go.sum
- Review package origins: Official sources only
- Check for deprecated/abandoned dependencies

#### Commands:
```bash
# Go vulnerability scanning
go list -json -m all | nancy sleuth

# Check outdated packages
go list -u -m all

# Python vulnerability check
pip-audit --requirements requirements.txt

# General SBOM check
syft docker-compose.yml
```

#### Severity: MAJOR
- Known CVE in dependencies = FAIL
- Unverified/sketchy package source = FAIL

---

### 4. API Security

**MAJOR** - Check on every endpoint addition:

#### Rules for `/api/budget/*` endpoints:
- No SQL injection vulnerabilities
- Input validation on all parameters
- Rate limiting should be considered
- No sensitive data in logs
- No stack traces in error responses
- Authentication/authorization as needed
- CORS properly configured if frontend exists

#### Rules for `/api/forms/*` endpoints:
- CSRF protection if form submission from web
- Input sanitization on all text fields
- File upload restrictions (size, type) if applicable
- XSS prevention
- No user enumeration attacks possible

#### Example Violations:
```go
// BAD: Direct SQL string concatenation
sql := fmt.Sprintf("SELECT * FROM budgets WHERE id = %s", userInput)

// GOOD: Parameterized query
sql := "SELECT * FROM budgets WHERE id = ?"
row := db.QueryRow(sql, userInput)
```

#### Severity: CRITICAL (if exploitable), MAJOR (if potential)

---

### 5. Logging and Error Handling

**MAJOR** - Check every code change:

#### Rules:
- Never log passwords, tokens, or API keys
- Never log complete user email addresses in sensitive contexts
- Error responses must NOT include stack traces in production
- Sensitive data (API keys, tokens) must be masked in logs
- Structured logging for security events

#### Bad Examples:
```go
// BAD: Logging credentials
log.Printf("Connecting to SMTP: %s:%s", user, password)

// BAD: Logging sensitive request body
log.Printf("Budget request: %+v", req)  // includes has_integrations, could leak

// GOOD: Sanitized logging
log.Printf("SMTP connection attempt for user: %s", maskEmail(user))
log.Printf("Budget request received: projectType=%s, scope=%s", req.ProjectType, req.Scope)
```

#### Severity: MAJOR
- Secrets in logs = FAIL
- Sensitive data exposure = FAIL

---

### 6. Database Security

**MAJOR** - Check schema and queries:

#### Rules:
- Use parameterized queries (prepared statements)
- No dynamic SQL construction
- Principle of least privilege: database users have minimal needed permissions
- Backups are encrypted and stored securely
- No plaintext passwords stored in database
- Foreign key constraints to prevent orphaned records

#### Check for:
```go
// BAD: Dynamic SQL
query := "SELECT * FROM users WHERE email = '" + email + "'"

// GOOD: Parameterized
query := "SELECT * FROM users WHERE email = ?"
```

#### Severity: CRITICAL
- SQL injection vulnerability = FAIL
- Plaintext passwords in DB = FAIL

---

### 7. Infrastructure and Deployment Security

**MAJOR** - Check docker and deployment configs:

#### Rules:
- Containers run as non-root user when possible
- No privileged mode unless absolutely necessary
- Image scanning for vulnerabilities
- Secrets not baked into images
- Network segmentation (services on budget-network only)
- Health checks properly configured
- Volume permissions restricted

#### Dockerfile checks:
```dockerfile
# BAD: Running as root, no health check
FROM golang:1.21
COPY . /app
CMD ["./app"]

# GOOD: Non-root user, health check
FROM golang:1.21 AS builder
WORKDIR /app
COPY . .
RUN go build -o app .

FROM alpine:latest
RUN addgroup -S app && adduser -S app -G app
COPY --from=builder /app/app /app
USER app
HEALTHCHECK --interval=10s --timeout=5s --retries=3 CMD /app health
CMD ["/app"]
```

#### Severity: MAJOR (misconfiguration), CRITICAL (privilege escalation risk)

---

### 8. SMTP and Email Security

**MAJOR** - Specific to this project:

#### Rules:
- SMTP_PASS must be Gmail App Password (not personal password)
- SMTP_USER and SMTP_PASS must be in .env only
- TLS/STARTTLS must be enabled (port 587)
- Email templates must sanitize user data to prevent injection
- Rate limiting on email sending to prevent abuse

#### Current Config:
```yaml
# CORRECT:
- N8N_SMTP_HOST=${N8N_SMTP_HOST}  # smtp.gmail.com
- N8N_SMTP_PORT=${N8N_SMTP_PORT}  # 587
- N8N_SMTP_USER=${N8N_SMTP_USER}  # from .env
- N8N_SMTP_PASS=${N8N_SMTP_PASS}  # from .env (app password)
- N8N_SMTP_SENDER=${N8N_SMTP_SENDER}  # from .env
```

#### Severity: CRITICAL
- Personal Gmail password instead of app password = FAIL
- Credentials hardcoded = FAIL
- Non-TLS SMTP connection = FAIL

---

### 9. N8N Workflow Security

**MAJOR** - Check workflow configurations:

#### Rules:
- Credentials stored in N8N UI, not in JSON
- Workflow JSON must not contain plaintext credentials
- Input validation on form fields
- Rate limiting on webhooks/forms
- Authentication on sensitive endpoints
- No sensitive data exposed in workflow logs

#### Checklist:
```
n8n/workflows/*.json:
  ✓ No credentials in "credentials" field
  ✓ All credentials referenced by ID only
  ✓ No API keys in node parameters
  ✓ No passwords in form default values
  ✓ Proper error handling without sensitive data exposure
```

#### Severity: CRITICAL
- Plaintext credentials in workflow JSON = FAIL

---

### 10. Git and Repository Security

**MAJOR** - Ongoing checks:

#### Rules:
- No secrets in commit history
- .gitignore properly configured
- Branch protection: main requires review before merge
- No force-push to main without security team review
- All commits signed (ideally)
- Security-sensitive files tracked (ROADMAP_CODE_FIXES.md, security rules)

#### Verification:
```bash
# Check for secrets in entire history
git log -p --all | grep -iE "password|secret|token|api_key"

# Check for untracked secrets
git status | grep -E "\.env|\.key|\.pem"

# Verify .gitignore effectiveness
git check-ignore -v .env docker-compose.override.yml *.key *.pem
```

#### Severity: CRITICAL
- Secrets in git history = FAIL (requires cleanup)
- .env not gitignored = FAIL

---

## Assessment Framework

### Severity Levels

| Level | Impact | Timeline | Response |
|-------|--------|----------|----------|
| CRITICAL | Immediate security breach risk | Fix NOW | Block deployment, escalate |
| MAJOR | Potential vulnerability | This week | Address before merge |
| MINOR | Best practice violation | This sprint | Document, backlog |

### Assessment Questions

**For every change, ask:**

1. **Could this expose credentials?**
   - [ ] Hardcoded passwords? 
   - [ ] Secrets in logs?
   - [ ] API keys in code?
   - [ ] Response: If ANY yes → CRITICAL FAIL

2. **Could this break authentication/authorization?**
   - [ ] Bypassed checks?
   - [ ] Weak validation?
   - [ ] Direct object references?
   - [ ] Response: If ANY yes → MAJOR FAIL

3. **Could this cause SQL injection?**
   - [ ] Dynamic SQL?
   - [ ] Unparameterized queries?
   - [ ] User input directly in SQL?
   - [ ] Response: If ANY yes → CRITICAL FAIL

4. **Could this expose sensitive data?**
   - [ ] Unencrypted transmission?
   - [ ] Data in logs?
   - [ ] Stack traces in errors?
   - [ ] Response: If ANY yes → MAJOR FAIL

5. **Does this follow infrastructure best practices?**
   - [ ] Least privilege applied?
   - [ ] Secrets managed properly?
   - [ ] Dependencies updated?
   - [ ] Response: If major NO → MAJOR FLAG

---

## Pre-Commit Security Checklist

Run before every commit:

```bash
# 1. Check for secrets in staged files
git diff --cached | grep -iE "password|secret|token|api_key|apikey|credential"

# 2. Verify .env is in .gitignore
git check-ignore .env && echo "✓ .env protected" || echo "✗ .env NOT ignored!"

# 3. Check for common secret patterns in diff
git diff HEAD~1 | grep -E "=.{10,}" | grep -E "(password|secret|key|token)"

# 4. Scan for hardcoded database credentials
git diff --cached | grep -iE "db_password|database.*password"

# 5. Verify no private keys being added
git diff --cached | grep -E "BEGIN RSA PRIVATE|BEGIN PRIVATE|-----BEGIN"

# 6. Check for credentials in docker-compose
git diff --cached docker-compose.yml | grep -v "^\-\-" | grep -E "(password|secret|key).*=.*[a-zA-Z0-9]"
```

**PASS** = All checks clear
**FAIL** = Any check fails, do NOT commit

---

## Remediation Steps

### If Secret Found in Code (Not Committed Yet):

1. Remove from code/config
2. Update .env with dummy value
3. Regenerate credential if exposed
4. Verify .gitignore catches it
5. Commit safely

### If Secret Found in Git History:

1. STOP - Do not push
2. Regenerate the credential (treat as compromised)
3. Use git filter-repo to remove from history
4. Force-push with `--force-with-lease`
5. Notify team
6. Add to pre-commit hook to prevent future incidents

### If Secret Exposed on GitHub:

1. Immediately revoke the credential
2. Scan GitHub access logs for unauthorized access
3. Change all related passwords
4. Create new credentials
5. Follow "Secret in Git History" steps above
6. Report to GitHub security if sensitive

---

## Tools and Automation

### Pre-commit Hook

Create `.git/hooks/pre-commit`:
```bash
#!/bin/bash

# Prevent secrets from being committed
echo "Running security pre-commit checks..."

# Check for secrets in diff
if git diff --cached | grep -iE "password|api_key|secret_key|token|apikey"; then
    echo "ERROR: Potential secret detected in staged changes!"
    echo "Use: git reset HEAD <file> to unstage"
    exit 1
fi

# Check .env is ignored
if git diff --cached | grep -E "^[^+].*\.env[^(\.example|\.template)]"; then
    echo "ERROR: Attempting to commit .env file!"
    echo "Add to .gitignore and use: git rm --cached .env"
    exit 1
fi

echo "✓ Pre-commit security checks passed"
exit 0
```

### GitHub Actions (CI/CD)

```yaml
name: Security Checks

on: [push, pull_request]

jobs:
  security:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
        with:
          fetch-depth: 0
      
      - name: Scan for secrets
        run: |
          git log --all -p | grep -iE "password|api_key|secret" && exit 1 || exit 0
      
      - name: Check git-ignore
        run: git check-ignore .env || exit 1
      
      - name: Dependency check
        run: |
          go list -json -m all | nancy sleuth
```

---

## Regular Security Audits

### Weekly:
- [ ] Review .env usage (verify it's .gitignored)
- [ ] Scan recent commits for secrets
- [ ] Check dependency vulnerabilities

### Monthly:
- [ ] Full repository secret scan
- [ ] Access log review
- [ ] Credential rotation check
- [ ] Dependency audit

### Quarterly:
- [ ] Comprehensive security review
- [ ] Penetration testing of API endpoints
- [ ] Infrastructure security assessment
- [ ] Compliance check

---

## References

- OWASP Top 10: https://owasp.org/Top10/
- OWASP Secrets Management: https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html
- CWE-798 (Hardcoded Credentials): https://cwe.mitre.org/data/definitions/798.html
- Secure Coding Guidelines: https://cwe.mitre.org/documents/definitions/700.html

---

## Project-Specific Notes

This project handles:
- **Budget calculations** - Low risk but requires availability
- **Form submissions** - User data collection, PII concern
- **Email delivery** - Credential exposure risk (SMTP)
- **Database storage** - Data integrity important

**Highest risk areas:**
1. SMTP credentials (email delivery)
2. Database access
3. API input validation
4. Logs and error messages

**Additional mitigations:**
- Audit trail for budget modifications
- Email encryption
- Database encryption at rest
- API rate limiting
- Input validation on all form fields

---

**Last Updated:** January 25, 2026
**Status:** ACTIVE - Apply to all commits
**Owner:** Security Team
