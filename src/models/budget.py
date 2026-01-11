"""
Budget models.
"""
from dataclasses import dataclass
from typing import List, Optional
from decimal import Decimal
from datetime import datetime
from enum import Enum


class BudgetStatus(Enum):
    """Budget status enumeration."""
    DRAFT = "draft"
    PENDING = "pending"
    APPROVED = "approved"
    REJECTED = "rejected"


@dataclass
class BudgetItem:
    """Single budget item."""
    item_id: str
    description: str
    quantity: Decimal
    unit_price: Decimal
    total: Decimal
    category: str


@dataclass
class Budget:
    """Budget model."""
    budget_id: str
    submission_id: str
    items: List[BudgetItem]
    subtotal: Decimal
    tax: Decimal
    total: Decimal
    status: BudgetStatus
    created_at: datetime
    expires_at: Optional[datetime] = None
    notes: Optional[str] = None






