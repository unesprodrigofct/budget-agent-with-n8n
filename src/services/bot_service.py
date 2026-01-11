"""
Bot service for communication.
"""
from typing import Dict, Any
import requests
from src.models.budget import Budget
from src.utils.exceptions import ServiceException


class BotService:
    """Service for bot operations."""
    
    TELEGRAM_API_URL = "https://api.telegram.org/bot"
    
    def __init__(self, bot_token: str):
        """Initialize bot service."""
        self.token = bot_token
        self.api_url = f"{self.TELEGRAM_API_URL}{bot_token}"
        self.timeout = 10
    
    def send_budget(self, user_id: str, budget: Budget) -> bool:
        """Send budget to user via bot."""
        message = self.format_budget_message(budget)
        return self.send_message(user_id, message)
    
    def format_budget_message(self, budget: Budget) -> str:
        """Format budget as message."""
        message = f"📋 *Budget: {budget.budget_id[:8]}*\n\n"
        message += "📦 *Items:*\n"
        
        for item in budget.items:
            message += f"• {item.description}\n"
            message += f"  Quantity: {item.quantity} | Unit: ${item.unit_price:.2f} | Total: ${item.total:.2f}\n\n"
        
        message += f"💰 *Subtotal:* ${budget.subtotal:.2f}\n"
        message += f"📊 *Tax:* ${budget.tax:.2f}\n"
        message += f"✅ *Total:* ${budget.total:.2f}\n"
        message += f"📅 *Status:* {budget.status.value}\n"
        
        if budget.expires_at:
            message += f"⏰ *Expires:* {budget.expires_at.strftime('%Y-%m-%d')}"
        
        return message
    
    def send_message(self, chat_id: str, message: str, parse_mode: str = "Markdown") -> bool:
        """Send message to user."""
        url = f"{self.api_url}/sendMessage"
        
        payload = {
            "chat_id": chat_id,
            "text": message,
            "parse_mode": parse_mode
        }
        
        try:
            response = requests.post(url, json=payload, timeout=self.timeout)
            response.raise_for_status()
            return response.json().get("ok", False)
        except requests.exceptions.RequestException as e:
            raise ServiceException(f"Bot service error: {str(e)}")
    
    def send_notification(self, user_id: str, message: str) -> bool:
        """Send notification to user."""
        return self.send_message(user_id, message)

