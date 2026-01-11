"""
Budget repository implementation.
"""
import json
from typing import Optional, Dict
from src.models.budget import Budget
from src.repository.base_repository import BaseRepository
from src.utils.exceptions import RepositoryException


class BudgetRepository(BaseRepository[Budget]):
    """Repository for budget persistence."""
    
    def __init__(self, db_connection):
        """Initialize budget repository with database connection."""
        self.db = db_connection
        self._storage: Dict[str, Budget] = {}
    
    def create(self, entity: Budget) -> Budget:
        """Create budget."""
        if entity.budget_id in self._storage:
            raise RepositoryException(f"Budget {entity.budget_id} already exists")
        
        self._storage[entity.budget_id] = entity
        return entity
    
    def get_by_id(self, entity_id: str) -> Optional[Budget]:
        """Get budget by ID."""
        return self._storage.get(entity_id)
    
    def update(self, entity: Budget) -> Budget:
        """Update budget."""
        if entity.budget_id not in self._storage:
            raise RepositoryException(f"Budget {entity.budget_id} not found")
        
        self._storage[entity.budget_id] = entity
        return entity
    
    def delete(self, entity_id: str) -> bool:
        """Delete budget."""
        if entity_id not in self._storage:
            return False
        
        del self._storage[entity_id]
        return True
    
    def get_by_submission_id(self, submission_id: str) -> Optional[Budget]:
        """Get budget by submission ID."""
        for budget in self._storage.values():
            if budget.submission_id == submission_id:
                return budget
        return None

