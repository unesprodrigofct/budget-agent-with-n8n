"""
Budget service for budget operations.
"""
from typing import Optional
from src.models.form_data import FormSubmission
from src.models.budget import Budget, BudgetStatus
from src.business.budget_calculator import BudgetCalculator
from src.repository.budget_repository import BudgetRepository
from src.utils.exceptions import ServiceException


class BudgetService:
    """Service for budget operations."""
    
    def __init__(self, calculator: BudgetCalculator, repository: Optional[BudgetRepository] = None):
        """Initialize budget service with calculator."""
        self.calculator = calculator
        self.repository = repository
    
    def create_budget(self, submission: FormSubmission, use_llm: bool = False) -> Budget:
        """Create budget from form submission."""
        try:
            if use_llm:
                budget = self.calculator.calculate_with_llm(submission)
            else:
                budget = self.calculator.calculate(submission)
            
            if self.repository:
                budget = self.repository.create(budget)
            
            return budget
        except Exception as e:
            raise ServiceException(f"Failed to create budget: {str(e)}")
    
    def get_budget(self, budget_id: str) -> Optional[Budget]:
        """Retrieve budget by ID."""
        if not self.repository:
            raise ServiceException("Repository not configured")
        
        return self.repository.get_by_id(budget_id)
    
    def get_budget_by_submission(self, submission_id: str) -> Optional[Budget]:
        """Retrieve budget by submission ID."""
        if not self.repository:
            raise ServiceException("Repository not configured")
        
        return self.repository.get_by_submission_id(submission_id)
    
    def update_budget_status(self, budget_id: str, status: str) -> Budget:
        """Update budget status."""
        if not self.repository:
            raise ServiceException("Repository not configured")
        
        budget = self.repository.get_by_id(budget_id)
        if not budget:
            raise ServiceException(f"Budget {budget_id} not found")
        
        try:
            budget.status = BudgetStatus(status)
        except ValueError:
            raise ServiceException(f"Invalid status: {status}")
        
        return self.repository.update(budget)

