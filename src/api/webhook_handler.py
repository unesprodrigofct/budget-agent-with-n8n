"""
Webhook handler for receiving form submissions.
"""
from flask import Flask, request, jsonify, send_from_directory
from flask_cors import CORS
from typing import Dict, Any
from pathlib import Path
from src.services.form_service import FormService
from src.services.budget_service import BudgetService
from src.services.bot_service import BotService
from src.services.home_renovation_service import HomeRenovationService
from src.utils.exceptions import ValidationException, ServiceException


class WebhookHandler:
    """Handles webhook requests from forms."""
    
    def __init__(self, form_service: FormService, budget_service: BudgetService, bot_service: BotService):
        """Initialize webhook handler with services."""
        self.form_service = form_service
        self.budget_service = budget_service
        self.bot_service = bot_service
        self.home_renovation_service = HomeRenovationService()
        self.app = Flask(__name__, static_folder='../../forms', static_url_path='/forms')
        CORS(self.app)
        self._register_routes()
    
    def _register_routes(self):
        """Register webhook routes."""
        self.app.add_url_rule('/health', 'health_check', self.handle_health_check, methods=['GET'])
        self.app.add_url_rule('/budget/<budget_id>', 'get_budget', self.handle_get_budget, methods=['GET'])
        self.app.add_url_rule('/webhook/home-renovation', 'home_renovation', self.handle_home_renovation, methods=['POST'])
        self.app.add_url_rule('/budgets', 'list_budgets', self.handle_list_budgets, methods=['GET'])
        self.app.add_url_rule('/forms', 'list_forms', self.handle_list_forms, methods=['GET'])
    
        
    def handle_get_budget(self, budget_id: str) -> Dict[str, Any]:
        """Handle get budget request."""
        try:
            budget = self.budget_service.get_budget(budget_id)
            
            if not budget:
                return jsonify({"error": "Budget not found"}), 404
            
            return jsonify({
                "budget_id": budget.budget_id,
                "submission_id": budget.submission_id,
                "items": [
                    {
                        "description": item.description,
                        "quantity": float(item.quantity),
                        "unit_price": float(item.unit_price),
                        "total": float(item.total),
                        "category": item.category
                    }
                    for item in budget.items
                ],
                "subtotal": float(budget.subtotal),
                "tax": float(budget.tax),
                "total": float(budget.total),
                "status": budget.status.value,
                "created_at": budget.created_at.isoformat(),
                "expires_at": budget.expires_at.isoformat() if budget.expires_at else None
            }), 200
            
        except Exception as e:
            return jsonify({"error": f"Internal server error: {str(e)}"}), 500
    
    def handle_home_renovation(self) -> Dict[str, Any]:
        """Handle home renovation form submission - only saves to database."""
        try:
            data = request.get_json()
            
            if not data:
                return jsonify({"error": "Invalid request: no data provided"}), 400
            
            # Only save form submission to database
            form_id = self.home_renovation_service.db.save_form_submission(data)
            
            return jsonify({
                "status": "success",
                "message": "Form received successfully. Budget will be processed and sent to you shortly.",
                "submission_id": form_id
            }), 200
            
        except Exception as e:
            return jsonify({"error": f"Internal server error: {str(e)}"}), 500
    
    def handle_list_budgets(self) -> Dict[str, Any]:
        """Handle list budgets request."""
        try:
            limit = request.args.get('limit', 10, type=int)
            budgets = self.home_renovation_service.list_budgets(limit)
            
            return jsonify({
                "status": "success",
                "count": len(budgets),
                "budgets": budgets
            }), 200
            
        except Exception as e:
            return jsonify({"error": f"Internal server error: {str(e)}"}), 500
    
    def handle_list_forms(self) -> Dict[str, Any]:
        """Handle list forms request."""
        try:
            limit = request.args.get('limit', 10, type=int)
            forms = self.home_renovation_service.list_forms(limit)
            
            return jsonify({
                "status": "success",
                "count": len(forms),
                "forms": forms
            }), 200
            
        except Exception as e:
            return jsonify({"error": f"Internal server error: {str(e)}"}), 500
    
    def handle_health_check(self) -> Dict[str, Any]:
        """Handle health check endpoint."""
        return jsonify({
            "status": "healthy",
            "service": "budget-agent-api"
        }), 200

