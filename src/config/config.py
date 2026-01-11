"""
Configuration management module.
"""
import os
from typing import Optional
from dataclasses import dataclass


@dataclass
class DatabaseConfig:
    """Database configuration settings."""
    host: str
    port: int
    name: str
    user: str
    password: str


@dataclass
class BotConfig:
    """Bot configuration settings."""
    token: str
    webhook_url: Optional[str] = None
    api_url: Optional[str] = None


@dataclass
class N8NConfig:
    """n8n integration configuration."""
    base_url: str
    api_key: Optional[str] = None


@dataclass
class LLMConfig:
    """Local LLM configuration."""
    base_url: str
    model: str
    api_key: Optional[str] = None
    temperature: float = 0.7
    max_tokens: int = 2000


class Config:
    """Main configuration class."""
    
    def __init__(self):
        """Initialize configuration from environment variables."""
        self.database = self._load_database_config()
        self.bot = self._load_bot_config()
        self.n8n = self._load_n8n_config()
        self.llm = self._load_llm_config()
    
    def _load_database_config(self) -> DatabaseConfig:
        """Load database configuration."""
        return DatabaseConfig(
            host=os.getenv("DB_HOST", "localhost"),
            port=int(os.getenv("DB_PORT", "5432")),
            name=os.getenv("DB_NAME", "budget_agent"),
            user=os.getenv("DB_USER", "postgres"),
            password=os.getenv("DB_PASSWORD", "")
        )
    
    def _load_bot_config(self) -> BotConfig:
        """Load bot configuration."""
        return BotConfig(
            token=os.getenv("BOT_TOKEN", ""),
            webhook_url=os.getenv("BOT_WEBHOOK_URL"),
            api_url=os.getenv("BOT_API_URL")
        )
    
    def _load_n8n_config(self) -> N8NConfig:
        """Load n8n configuration."""
        return N8NConfig(
            base_url=os.getenv("N8N_BASE_URL", "http://localhost:5678"),
            api_key=os.getenv("N8N_API_KEY")
        )
    
    def _load_llm_config(self) -> LLMConfig:
        """Load local LLM configuration."""
        return LLMConfig(
            base_url=os.getenv("LLM_BASE_URL", "http://localhost:11434"),
            model=os.getenv("LLM_MODEL", "llama2"),
            api_key=os.getenv("LLM_API_KEY"),
            temperature=float(os.getenv("LLM_TEMPERATURE", "0.7")),
            max_tokens=int(os.getenv("LLM_MAX_TOKENS", "2000"))
        )

