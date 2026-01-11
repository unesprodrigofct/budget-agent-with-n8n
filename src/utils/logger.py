"""
Logging utilities.
"""
import os
import logging
import sys
from typing import Optional


class Logger:
    """Application logger."""
    
    def __init__(self, name: str, level: Optional[int] = None):
        """Initialize logger."""
        self.logger = logging.getLogger(name)
        if not self.logger.handlers:
            handler = logging.StreamHandler(sys.stdout)
            formatter = logging.Formatter(
                '%(asctime)s - %(name)s - %(levelname)s - %(message)s'
            )
            handler.setFormatter(formatter)
            self.logger.addHandler(handler)
        
        if level:
            self.logger.setLevel(level)
        else:
            log_level = logging.getLevelName(os.getenv("LOG_LEVEL", "INFO"))
            self.logger.setLevel(log_level)
    
    def info(self, message: str):
        """Log info message."""
        self.logger.info(message)
    
    def error(self, message: str, exc_info: Optional[Exception] = None):
        """Log error message."""
        if exc_info:
            self.logger.error(message, exc_info=exc_info)
        else:
            self.logger.error(message)
    
    def warning(self, message: str):
        """Log warning message."""
        self.logger.warning(message)
    
    def debug(self, message: str):
        """Log debug message."""
        self.logger.debug(message)

