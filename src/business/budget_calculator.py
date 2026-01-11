"""
Budget calculation business logic.
"""
import uuid
from decimal import Decimal
from datetime import datetime, timedelta
from typing import List, Optional
from src.models.form_data import FormSubmission
from src.models.budget import Budget, BudgetItem, BudgetStatus
from src.services.llm_service import LLMService
from src.business.pricing_rules import PricingRules


class BudgetCalculator:
    """Calculates budget based on form submission data."""
    
    TAX_RATE = Decimal('0.10')
    
    def __init__(self, llm_service: Optional[LLMService] = None):
        """Initialize budget calculator."""
        self.llm_service = llm_service
        self.pricing_rules = PricingRules()
    
    def calculate(self, submission: FormSubmission) -> Budget:
        """Calculate budget from form submission."""
        items = self.calculate_items(submission)
        
        subtotal = sum(item.total for item in items)
        tax = self.apply_taxes(subtotal)
        total = subtotal + tax
        total = self.apply_discounts(total, submission)
        
        return Budget(
            budget_id=str(uuid.uuid4()),
            submission_id=submission.submission_id,
            items=items,
            subtotal=subtotal,
            tax=tax,
            total=total,
            status=BudgetStatus.PENDING,
            created_at=datetime.now(),
            expires_at=datetime.now() + timedelta(days=30)
        )
    
    def calculate_items(self, submission: FormSubmission) -> List[BudgetItem]:
        """Calculate individual budget items."""
        items = []
        field_dict = {field.name: field.value for field in submission.fields}
        
        project_type = field_dict.get('project_type', 'construction')
        area = Decimal(str(field_dict.get('area', 1)))
        
        category_pricing = self.pricing_rules.get_category_pricing(project_type)
        
        for item_type, base_price in category_pricing.items():
            quantity = area if item_type != 'permits' else Decimal('1')
            
            unit_price = self.pricing_rules.get_unit_price(
                item_type,
                {'quality': field_dict.get('quality', 1.0)}
            )
            
            total = unit_price * quantity
            
            items.append(BudgetItem(
                item_id=str(uuid.uuid4()),
                description=f"{item_type.capitalize()} for {project_type}",
                quantity=quantity,
                unit_price=unit_price,
                total=total,
                category=item_type
            ))
        
        return items
    
    def calculate_with_llm(self, submission: FormSubmission) -> Budget:
        """Calculate budget using LLM assistance."""
        if not self.llm_service:
            return self.calculate(submission)
        
        field_dict = {field.name: field.value for field in submission.fields}
        recommendations = self.llm_service.generate_budget_recommendations(field_dict)
        
        items = self.calculate_items(submission)
        
        for item in items:
            if item.category in recommendations:
                item.unit_price = Decimal(str(recommendations[item.category].get('price', item.unit_price)))
                item.total = item.unit_price * item.quantity
        
        subtotal = sum(item.total for item in items)
        tax = self.apply_taxes(subtotal)
        total = subtotal + tax
        total = self.apply_discounts(total, submission)
        
        return Budget(
            budget_id=str(uuid.uuid4()),
            submission_id=submission.submission_id,
            items=items,
            subtotal=subtotal,
            tax=tax,
            total=total,
            status=BudgetStatus.PENDING,
            created_at=datetime.now(),
            expires_at=datetime.now() + timedelta(days=30)
        )
    
    def apply_taxes(self, subtotal: Decimal) -> Decimal:
        """Apply taxes to subtotal."""
        return subtotal * self.TAX_RATE
    
    def apply_discounts(self, total: Decimal, submission: FormSubmission) -> Decimal:
        """Apply discounts if applicable."""
        field_dict = {field.name: field.value for field in submission.fields}
        
        if field_dict.get('budget_range') == 'high' and Decimal(str(total)) > Decimal('10000'):
            discount = Decimal('0.05')
            return total * (Decimal('1') - discount)
        
        return total

