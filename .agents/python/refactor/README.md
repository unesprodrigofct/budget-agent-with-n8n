# Refactor Agent README

Guide for identifying and planning code refactoring initiatives.

## Quick Start

Use `rules.md` as system prompt when analyzing code for refactoring opportunities.

## Common Refactoring Opportunities

### 1. Extract Method
```python
# Function is too long and does multiple things
# → Extract into smaller, focused functions
```

### 2. Simplify Conditionals
```python
# Complex if/else chains
# → Use polymorphism or strategy pattern
```

### 3. Remove Duplication
```python
# Same code in multiple places
# → Extract to shared function/class
```

### 4. Break Down Large Classes
```python
# Class has too many responsibilities
# → Split into multiple, focused classes
```

### 5. Introduce Dependency Injection
```python
# Hard to test due to external dependencies
# → Inject dependencies instead of creating
```

### 6. Eliminate Technical Debt
```python
# Outdated libraries, deprecated APIs
# → Upgrade and modernize
```

## Refactoring Workflow in N8N

### Workflow: Identify Refactoring Candidates

```
1. Scan Codebase
   ↓
2. Measure Metrics
   - Complexity
   - Duplication
   - Coverage
   ↓
3. Prioritize by Impact
   - High Impact + Low Effort first
   ↓
4. Create Refactoring Plan
   - Phase 1, Phase 2, etc.
   ↓
5. Assign to Sprint
```

### Workflow: Execute Refactoring

```
1. Increase Test Coverage
   ↓
2. Make Small Changes
   ↓
3. Run Tests
   ↓
4. Create PR
   ↓
5. Code Review
   ↓
6. Merge & Monitor
```

## Output Format

### Refactoring Assessment Report

```markdown
## Code Refactoring Assessment

### Target: UserService class

#### Current State Metrics
- Lines of code: 450
- Cyclomatic complexity: 18
- Test coverage: 45%
- Dependencies: 8

#### Issues Found

##### 🔴 CRITICAL
- UserService has too many responsibilities (5 concerns)
- Heavy coupling to database layer
- Hard to test due to tight dependencies

##### 🟡 MAJOR
- process_user() function is 120 lines
- Duplicated validation logic (3 places)
- Inconsistent error handling

##### 🟢 INFO
- Consider using dependency injection
- Extract user validation to separate class
- Improve error messages

#### Recommended Refactoring

**Phase 1: Preparation (1 week)**
- [ ] Increase test coverage from 45% to 80%
- [ ] Document current behavior
- [ ] Setup performance monitoring

**Phase 2: Extract Validation (1 week)**
- [ ] Create UserValidator class
- [ ] Extract validation logic
- [ ] Update tests

**Phase 3: Introduce DI (1 week)**
- [ ] Add dependency injection
- [ ] Remove hard-coded dependencies
- [ ] Improve testability

**Phase 4: Verification (1 week)**
- [ ] Full integration testing
- [ ] Performance comparison
- [ ] Code review
- [ ] Merge and monitor

#### Expected Benefits
- 30% reduction in class size
- 90% test coverage achieved
- 50% faster unit tests
- Easier to add new features

#### Risks & Mitigations
| Risk | Mitigation |
|------|-----------|
| Break existing code | High test coverage |
| Performance regression | Benchmark before/after |
| Merge conflicts | Small PRs |
| Developer confusion | Pair programming |
```

### Before/After Code Example

```markdown
## Refactoring: Extract method

### BEFORE
```python
def create_order(items, customer, payment_method):
    # Validation
    if not items:
        raise ValueError("Items required")
    if not customer:
        raise ValueError("Customer required")
    
    # Calculate total
    total = 0
    for item in items:
        total += item.price * item.quantity
    
    # Apply discount
    if customer.is_premium():
        total *= 0.9
    
    # Process payment
    transaction = payment_service.charge(
        customer.payment_method,
        total
    )
    
    # Create order
    order = Order(items=items, total=total, customer=customer)
    db.save(order)
    
    # Send confirmation
    email.send_confirmation(customer, order)
    
    return order
```

### AFTER
```python
def create_order(items, customer, payment_method):
    _validate_order_inputs(items, customer)
    total = _calculate_total(items, customer)
    transaction = _process_payment(customer, total)
    order = _create_and_save_order(items, total, customer)
    _send_confirmation(customer, order)
    return order

def _validate_order_inputs(items, customer):
    if not items:
        raise ValueError("Items required")
    if not customer:
        raise ValueError("Customer required")

def _calculate_total(items, customer):
    total = sum(item.price * item.quantity for item in items)
    return total * 0.9 if customer.is_premium() else total

def _process_payment(customer, total):
    return payment_service.charge(customer.payment_method, total)

def _create_and_save_order(items, total, customer):
    order = Order(items=items, total=total, customer=customer)
    db.save(order)
    return order

def _send_confirmation(customer, order):
    email.send_confirmation(customer, order)
```

**Benefits:**
- Each function has single responsibility
- Easier to test individual concerns
- More readable and maintainable
- Easier to reuse validation logic
```

## Refactoring Decision Matrix

Use this to prioritize:

```
             Low Effort    High Effort
High Impact    ⭐⭐⭐⭐⭐    ⭐⭐⭐
Low Impact     ⭐⭐          ⭐

DO FIRST:
- High Impact + Low Effort (quick wins)
- High Impact + Medium Effort (with planning)

SCHEDULE:
- Medium Impact + Low Effort
- Low Impact + Medium Effort

AVOID:
- Low Impact + High Effort
```

## Refactoring Checklist

Before you refactor:

```
□ Test coverage > 80%
□ No active development in area
□ Team agreement on approach
□ Documented current behavior
□ Performance baseline established
□ Rollback plan ready

During refactoring:

□ Keep changes small
□ Run tests frequently
□ One refactoring at a time
□ Document decisions
□ Create clear commit messages
□ Ask for review

After refactoring:

□ All tests passing
□ Code review approved
□ Performance verified
□ Documentation updated
□ Team trained if needed
□ Monitor in production
```

## Measuring Refactoring Success

### Metrics to Track

| Metric | Before | After | Goal |
|--------|--------|-------|------|
| Cyclomatic Complexity | 18 | 8 | < 10 |
| Test Coverage | 45% | 85% | > 80% |
| Lines per Function | 150 avg | 30 avg | < 50 |
| Code Duplication | 15% | 3% | < 5% |
| Development Velocity | Slow | Fast | ↑ 20% |
| Bug Rate | High | Low | ↓ 50% |

## Common Refactoring Patterns

- **Extract Method**: Break large function
- **Extract Class**: Break large class
- **Move Method**: Move to better location
- **Rename**: Clearer naming
- **Introduce Parameter**: More flexible
- **Replace Magic Number**: Use named constant
- **Replace Conditional**: Use polymorphism
- **Consolidate Duplicate Code**: DRY principle

## Tools & Integration

### Automated Refactoring
- PyCharm IDE refactoring tools
- VS Code refactoring plugins
- Black formatter for code style
- isort for import organization

### Code Quality Tools
- pylint: Code quality
- flake8: Style violations
- SonarQube: Metrics dashboard
- Dependabot: Dependency updates

### Testing
- pytest: Unit testing
- coverage: Code coverage
- hypothesis: Property-based testing

## Further Resources

- "Refactoring: Improving the Design..." (Fowler)
- "Clean Code" (Martin)
- "The Pragmatic Programmer" (Hunt, Thomas)
