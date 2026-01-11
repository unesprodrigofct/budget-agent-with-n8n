"""
Main application entry point.
"""
from src.config.config import Config
from src.api.webhook_handler import WebhookHandler
from src.services.form_service import FormService
from src.services.budget_service import BudgetService
from src.services.bot_service import BotService
from src.services.llm_service import LLMService
from src.services.n8n_service import N8NService
from src.repository.form_repository import FormRepository
from src.repository.budget_repository import BudgetRepository
from src.business.form_processor import FormProcessor
from src.business.budget_calculator import BudgetCalculator
from src.utils.logger import Logger


def create_app():
    """Create and configure application."""
    logger = Logger("budget-agent")
    logger.info("Initializing application")
    
    config = Config()
    
    # Initialize repositories
    db_connection = None
    form_repository = FormRepository(db_connection) if db_connection else None
    budget_repository = BudgetRepository(db_connection) if db_connection else None
    
    # Initialize services
    llm_service = LLMService(config.llm.base_url, config.llm.model, config.llm.api_key)
    n8n_service = N8NService(config.n8n.base_url, config.n8n.api_key)
    
    form_processor = FormProcessor()
    budget_calculator = BudgetCalculator(llm_service)
    
    form_service = FormService(form_processor, form_repository)
    budget_service = BudgetService(budget_calculator, budget_repository)
    bot_service = BotService(config.bot.token)
    
    # Initialize webhook handler
    handler = WebhookHandler(form_service, budget_service, bot_service)
    
    logger.info("Application initialized successfully")
    
    return handler.app


if __name__ == "__main__":
    app = create_app()
    app.run(host="0.0.0.0", port=5000, debug=True)

