# Security Audit Agent README

Guide for comprehensive security assessments and vulnerability management.

## Quick Start

Use `rules.md` as system prompt when performing security reviews and audits.

## Security Review Process

1. **Asset Inventory**: What needs protecting?
2. **Threat Modeling**: What could go wrong?
3. **Vulnerability Assessment**: What's exposed?
4. **Risk Analysis**: What matters most?
5. **Mitigation Planning**: How to fix?
6. **Verification**: Is it actually fixed?

## Common Vulnerabilities to Check

### Authentication & Authorization
- [ ] Weak password policies
- [ ] No multi-factor authentication
- [ ] Session management vulnerabilities
- [ ] Privilege escalation possible
- [ ] Default credentials still enabled

### Data Protection
- [ ] Unencrypted data in transit
- [ ] Unencrypted sensitive data at rest
- [ ] Hardcoded secrets/keys
- [ ] Sensitive data in logs
- [ ] No data classification

### Input Validation
- [ ] SQL injection possible
- [ ] Command injection possible
- [ ] XSS vulnerabilities
- [ ] XXE vulnerabilities
- [ ] No input validation

### Dependencies
- [ ] Outdated libraries with CVEs
- [ ] Unpatched systems
- [ ] Unmaintained dependencies
- [ ] Malicious packages

### Configuration
- [ ] Debug mode enabled
- [ ] Verbose error messages
- [ ] Overly permissive access
- [ ] Missing security headers
- [ ] Unnecessary services enabled

## Integration with N8N

### Workflow: Security Audit

```
1. Code Analysis
   - Scan for secrets
   - Check for injection vulnerabilities
   - Review authentication
   ↓
2. Dependency Check
   - Scan for CVEs
   - Check versions
   ↓
3. Configuration Review
   - Check settings
   - Verify security headers
   ↓
4. Generate Report
   - Prioritize issues
   - Create action items
```

### Workflow: Incident Investigation

```
1. Detect Security Event
   ↓
2. Investigate Attack Vector
   ↓
3. Assess Impact
   ↓
4. Contain Breach
   ↓
5. Create Fix
   ↓
6. Monitor for Recurrence
```

## CVSS Score Reference

```
0.0         No vulnerability
0.1-3.9     Low
4.0-6.9     Medium
7.0-8.9     High
9.0-10.0    Critical
```

## Compliance Frameworks

### GDPR (General Data Protection Regulation)
- Encrypt personal data
- Implement privacy controls
- Document data processing
- Breach notification (72 hours)

### HIPAA (Health Insurance Portability)
- Protect ePHI (Protected Health Information)
- Enforce access controls
- Audit logging (6 years)
- Disaster recovery

### PCI-DSS (Payment Card Industry)
- Secure card data
- Implement strong authentication
- Regular security testing
- Maintain audit logs

### SOC 2 (Service Organization Control)
- Security controls documented
- Access management
- Change management
- Incident response

## Red Flags 🚩

Immediate investigation needed:

```
🚨 CRITICAL PATTERNS:
- Hardcoded passwords/keys in code
- eval(), exec() or similar functions
- Unencrypted data transmission
- No authentication mechanism
- Direct SQL queries with user input
- Exposed admin panels/debug endpoints
- Known CVE in used libraries

⚠️ WARNING PATTERNS:
- Weak password policy (< 8 chars)
- No rate limiting
- Missing encryption at rest
- Verbose error messages
- Overly permissive CORS
- No audit logging
- Default credentials unchanged
```

## Security Testing Checklist

```
BEFORE DEPLOYMENT:

[ ] Code review completed
[ ] Dependency scan passed
[ ] SAST (Static analysis) passed
[ ] DAST (Dynamic testing) passed
[ ] Penetration testing completed
[ ] Security audit approved
[ ] All critical issues fixed
[ ] Runbooks updated
[ ] Incident response plan ready
```

## Post-Incident

After a security incident:

```
1. Contain: Stop the bleeding
2. Investigate: What happened?
3. Remediate: Fix the root cause
4. Improve: Prevent recurrence
5. Learn: Document findings
```

## Security Metrics

Track these to measure progress:

```
- MTTR (Mean Time To Remediate): How fast do you fix?
- Vulnerabilities per 1000 LOC: Code quality
- Patch lag: How old are unpatched systems?
- Compliance audit results: Are you compliant?
- Security incidents: Did breaches happen?
- Training completion: Is team trained?
```

## Tools & Resources

### Static Code Analysis
- SonarQube: Quality and security
- Checkmarx: Enterprise SAST
- Snyk: Developer-focused

### Dependency Management
- Dependabot: GitHub integration
- Snyk: Multi-language
- npm audit: Node.js

### Vulnerability Scanning
- OWASP ZAP: Free dynamic testing
- Burp Suite: Professional version
- Nessus: Infrastructure scanning

### Secrets Detection
- TruffleHog: Git history scanning
- GitGuardian: Real-time monitoring
- detect-secrets: Pre-commit hook

### Compliance
- OpenSCAP: NIST compliance
- InSpec: Chef compliance checking
- CloudMapper: AWS security

## Example Security Report Structure

```markdown
## Security Assessment Report

### Executive Summary
- Risk Level: MEDIUM
- Total Issues: 12
- Critical: 0
- High: 3
- Medium: 6
- Low: 3

### Findings by Category

#### Authentication (HIGH RISK)
- Issue 1: Description
- Recommendation: Action

#### Data Protection (MEDIUM RISK)
- Issue 2: Description
- Recommendation: Action

### Remediation Timeline

Immediate (Today):
- [ ] Issue requiring urgent fix

This Sprint:
- [ ] Issue 2
- [ ] Issue 3

Next Sprint:
- [ ] Issue 4
- [ ] Issue 5

### Approval
- Security Team: _______
- Dev Lead: _______
- Date: _______
```

## Further Learning

- OWASP Top 10: https://owasp.org/Top10/
- NIST Cybersecurity: https://www.nist.gov/cyberframework
- CIS Controls: https://www.cisecurity.org/controls
- SANS Top 25: https://www.sans.org/top25-software-errors/
- PortSwigger Web Security: https://portswigger.net/web-security

## Questions to Ask

- "Can I access other users' data?"
- "Can I execute arbitrary code?"
- "Can I modify any data?"
- "Are credentials transmitted securely?"
- "Is my API key exposed?"
- "Can I become an admin?"
- "Are there known CVEs in dependencies?"
- "How are secrets stored?"
