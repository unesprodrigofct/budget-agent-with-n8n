"""
Custom exceptions.
"""


class BusinessException(Exception):
    """Base business exception."""
    pass


class ValidationException(BusinessException):
    """Validation exception."""
    pass


class CalculationException(BusinessException):
    """Calculation exception."""
    pass


class RepositoryException(Exception):
    """Repository exception."""
    pass


class ServiceException(Exception):
    """Service exception."""
    pass






