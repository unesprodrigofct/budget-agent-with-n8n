# Security Review Agent - Budget Agent with N8N

## Quick Start

Use these rules to review code and configuration changes for security vulnerabilities and credential exposure.

## How to Use

### 1. Review Pull Requests

Before approving any PR, check:

```bash
# Scan the diff for secrets
git diff main...your-branch | grep -iE "password|secret|token|api_key"

# Check for hardcoded credentials
git diff main...your-branch | grep -E "smtp_|db_|api_" | grep "="
```

### 2. Pre-Commit Check

Before you commit:

```bash
# Run security checks
git diff --cached | grep -iE "password|secret|token|api_key|apikey|credential"

# Verify .env is in .gitignore
git check-ignore .env

# Check for private keys
git diff --cached | grep "BEGIN.*PRIVATE"
```

### 3. Regular Audits

Weekly:
```bash
# Check for secrets in git history
git log -p --all | grep -iE "password|api_key|secret" | head -20

# Verify .env is never committed
git log --all -- .env | wc -l  # Should be 0

# Check dependencies
go list -u -m all
```

## Critical Rules (ALWAYS Check)

| Rule | Check | Fail If |
|------|-------|---------|
| **No Credentials** | `docker-compose.yml`, `*.go`, `*.py` | Any password, token, or API key found |
| **.env Protected** | `.gitignore` contains `.env` | .env is tracked in git |
| **Variables Used** | `${VAR_NAME}` in docker-compose | Hardcoded values for secrets |
| **SMTP Config** | Check N8N section | Credentials not in env vars |
| **Git History** | `git log -p --all` | Secrets found in any commit |

## Example Reviews

### ✓ PASS: Secure Configuration

```yaml
# docker-compose.yml - GOOD
environment:
  - N8N_SMTP_HOST=${N8N_SMTP_HOST}
  - N8N_SMTP_PASS=${N8N_SMTP_PASS}
env_file:
  - .env
```

```
# .env - GOOD (not committed)
N8N_SMTP_HOST=smtp.gmail.com
N8N_SMTP_PASS=your-16-char-app-password
```

### ✗ FAIL: Hardcoded Credentials

```yaml
# docker-compose.yml - BAD
environment:
  - N8N_SMTP_PASS=pvgb nsso giya fivw  # EXPOSED!
  - SMTP_USER=unesprodrigofct@gmail.com
```

## Response Matrix

| Finding | Severity | Action |
|---------|----------|--------|
| Hardcoded password in code | CRITICAL | BLOCK - Require removal + history rewrite |
| Secret in docker-compose.yml | CRITICAL | BLOCK - Require .env migration |
| .env file in git history | CRITICAL | BLOCK - Require history cleanup |
| Weak API validation | MAJOR | REQUEST CHANGES - Document issues |
| SQL without parameterization | MAJOR | REQUEST CHANGES - Must use prepared statements |
| Secrets in logs | MAJOR | REQUEST CHANGES - Implement sanitization |
| Missing .gitignore entries | MAJOR | REQUEST CHANGES - Add coverage |
| Unpatched dependencies | MAJOR | REQUEST CHANGES - Update packages |
| Weak error messages | MINOR | COMMENT - Consider improvements |
| Missing security headers | MINOR | COMMENT - Best practice suggestion |

## Common Issues Found

### Issue 1: Gmail Password Exposed
**Found in:** `docker-compose.yml` hardcoded values
**Fix:** Move to `.env`, use `${N8N_SMTP_PASS}` variable
**Regenerate:** Gmail App Password

### Issue 2: .env Committed
**Found in:** Git history showing .env file
**Fix:** Use git filter-repo to remove from history
**Verify:** `git log --all -- .env` returns 0 results

### Issue 3: API Input Not Validated
**Found in:** Budget calculation endpoint accepting raw user input
**Fix:** Add type validation and bounds checking
**Test:** Send invalid/malicious inputs

### Issue 4: Error Stack Traces
**Found in:** API returning full stack traces to clients
**Fix:** Log stack trace internally, return generic error to client
**Review:** Error response format

## Tools

### Quick Secret Scan
```bash
# Entire history
git log -p --all | grep -iE "password|secret|token|api_key" | head -5

# Recent commits only
git log -p -20 | grep -iE "password|secret|token"

# Specific file
git log -p -- docker-compose.yml | grep -E "password|secret|key"
```

### Check .gitignore Coverage
```bash
git check-ignore -v .env .env.local docker-compose.override.yml *.key *.pem
```

### Verify No Credentials in Docker
```bash
docker-compose config | grep -iE "password|secret|token|api"
```

## When to Escalate

Contact security team immediately if:
- [ ] Credentials found and already pushed to public GitHub
- [ ] SQL injection vulnerability discovered
- [ ] Authentication bypass possible
- [ ] Entire user database potentially exposed
- [ ] Malicious code detected

## Resources

- **Security Rules:** `.agents/security/rules.md`
- **Go Code Review Rules:** `.agents/go/code_review/rules.md`
- **Common Vulnerabilities:** https://owasp.org/Top10/
- **Secrets Management:** https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html

## Quick Checklist for Every Review

- [ ] No hardcoded passwords, tokens, or API keys
- [ ] All secrets use `${VAR_NAME}` pattern
- [ ] `.env` is in `.gitignore`
- [ ] No plaintext credentials in logs
- [ ] Input validation present
- [ ] SQL parameterization used
- [ ] Error messages don't expose sensitive data
- [ ] No suspicious dependencies added
- [ ] SMTP uses app-specific password (not personal password)
- [ ] Database connection uses secure credentials

**If ANY check fails → BLOCK THE PR**
