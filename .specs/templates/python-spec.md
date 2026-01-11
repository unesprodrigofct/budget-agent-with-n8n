# Python Implementation Specification

## 🐍 Python-Specific Implementation: [Feature Name]

### 1. Architecture

#### Project Structure
```
src/
├── [feature]/
│   ├── __init__.py
│   ├── models.py          # Data models (Pydantic)
│   ├── service.py         # Business logic
│   ├── repository.py      # Data access
│   ├── schemas.py         # Request/Response schemas
│   ├── exceptions.py      # Custom exceptions
│   └── utils.py           # Helper functions
├── api/
│   ├── __init__.py
│   └── routes/
│       └── [feature].py   # Route handlers
└── tests/
    ├── test_models.py
    ├── test_service.py
    ├── test_repository.py
    └── test_integration.py
```

#### Design Pattern
```
Request
  ↓
Route Handler (FastAPI/Flask)
  ↓
Schema Validation (Pydantic)
  ↓
Service Layer (Business Logic)
  ↓
Repository Layer (Data Access)
  ↓
Database/External Service
```

---

## 2. Data Models (Pydantic)

### Model Definition

```python
from pydantic import BaseModel, Field, validator
from datetime import datetime
from typing import Optional
from enum import Enum

class Status(str, Enum):
    ACTIVE = "ACTIVE"
    INACTIVE = "INACTIVE"

class [Feature]Base(BaseModel):
    """Base model with common fields"""
    name: str = Field(..., min_length=1, max_length=100)
    description: Optional[str] = Field(None, max_length=500)
    status: Status = Status.ACTIVE
    
    class Config:
        use_enum_values = True

class [Feature]Create(BaseModel):
    """For POST requests"""
    name: str
    description: Optional[str] = None
    
    @validator('name')
    def name_must_not_be_empty(cls, v):
        if not v.strip():
            raise ValueError('Name cannot be empty')
        return v.strip()

class [Feature]Update(BaseModel):
    """For PUT requests"""
    name: Optional[str] = None
    description: Optional[str] = None
    status: Optional[Status] = None

class [Feature]Response([Feature]Base):
    """For API responses"""
    id: str
    created_at: datetime
    updated_at: datetime
    
    class Config:
        from_attributes = True  # SQLAlchemy support
```

---

## 3. Database Models (SQLAlchemy)

```python
from sqlalchemy import Column, String, DateTime, Enum, Boolean
from sqlalchemy.ext.declarative import declarative_base
from datetime import datetime
import uuid

Base = declarative_base()

class [Feature](Base):
    __tablename__ = "[feature]s"
    
    id = Column(String(36), primary_key=True, default=lambda: str(uuid.uuid4()))
    name = Column(String(100), nullable=False, index=True)
    description = Column(String(500))
    status = Column(Enum(Status), default=Status.ACTIVE)
    created_at = Column(DateTime, default=datetime.utcnow, nullable=False)
    updated_at = Column(DateTime, default=datetime.utcnow, onupdate=datetime.utcnow)
    
    def __repr__(self):
        return f"<{self.__class__.__name__}(id={self.id}, name={self.name})>"
```

---

## 4. Service Layer

```python
from typing import List, Optional
from ..models import [Feature]
from ..repository import [Feature]Repository
from ..schemas import [Feature]Create, [Feature]Update, [Feature]Response
from ..exceptions import NotFoundError, DuplicateError

class [Feature]Service:
    """Business logic for [Feature]"""
    
    def __init__(self, repository: [Feature]Repository):
        self.repo = repository
    
    async def create(self, data: [Feature]Create) -> [Feature]Response:
        """Create new [feature]"""
        # Check for duplicates
        existing = await self.repo.get_by_name(data.name)
        if existing:
            raise DuplicateError(f"[Feature] with name '{data.name}' already exists")
        
        # Create
        db_obj = await self.repo.create(data.dict())
        return [Feature]Response.from_orm(db_obj)
    
    async def get(self, id: str) -> [Feature]Response:
        """Get [feature] by ID"""
        db_obj = await self.repo.get(id)
        if not db_obj:
            raise NotFoundError(f"[Feature] with ID {id} not found")
        return [Feature]Response.from_orm(db_obj)
    
    async def list(self, skip: int = 0, limit: int = 10) -> List[[Feature]Response]:
        """List [features]"""
        items = await self.repo.list(skip=skip, limit=limit)
        return [
            [Feature]Response.from_orm(item)
            for item in items
        ]
    
    async def update(self, id: str, data: [Feature]Update) -> [Feature]Response:
        """Update [feature]"""
        db_obj = await self.repo.get(id)
        if not db_obj:
            raise NotFoundError(f"[Feature] with ID {id} not found")
        
        update_data = data.dict(exclude_unset=True)
        db_obj = await self.repo.update(id, update_data)
        return [Feature]Response.from_orm(db_obj)
    
    async def delete(self, id: str) -> None:
        """Delete [feature]"""
        db_obj = await self.repo.get(id)
        if not db_obj:
            raise NotFoundError(f"[Feature] with ID {id} not found")
        
        await self.repo.delete(id)
```

---

## 5. Repository Layer

```python
from typing import List, Optional
from sqlalchemy.ext.asyncio import AsyncSession
from sqlalchemy import select

class [Feature]Repository:
    """Data access layer for [Feature]"""
    
    def __init__(self, db: AsyncSession):
        self.db = db
    
    async def create(self, data: dict) -> [Feature]:
        """Create new record"""
        db_obj = [Feature](**data)
        self.db.add(db_obj)
        await self.db.commit()
        await self.db.refresh(db_obj)
        return db_obj
    
    async def get(self, id: str) -> Optional[[Feature]]:
        """Get by ID"""
        result = await self.db.execute(
            select([Feature]).where([Feature].id == id)
        )
        return result.scalars().first()
    
    async def get_by_name(self, name: str) -> Optional[[Feature]]:
        """Get by name"""
        result = await self.db.execute(
            select([Feature]).where([Feature].name == name)
        )
        return result.scalars().first()
    
    async def list(self, skip: int = 0, limit: int = 10) -> List[[Feature]]:
        """List records with pagination"""
        result = await self.db.execute(
            select([Feature])
            .offset(skip)
            .limit(limit)
            .order_by([Feature].created_at.desc())
        )
        return result.scalars().all()
    
    async def update(self, id: str, data: dict) -> [Feature]:
        """Update record"""
        db_obj = await self.get(id)
        if not db_obj:
            return None
        
        for key, value in data.items():
            setattr(db_obj, key, value)
        
        await self.db.commit()
        await self.db.refresh(db_obj)
        return db_obj
    
    async def delete(self, id: str) -> None:
        """Delete record"""
        db_obj = await self.get(id)
        if db_obj:
            await self.db.delete(db_obj)
            await self.db.commit()
```

---

## 6. API Routes

```python
from fastapi import APIRouter, Depends, HTTPException, Query
from sqlalchemy.ext.asyncio import AsyncSession
from typing import List

from ..service import [Feature]Service
from ..schemas import [Feature]Create, [Feature]Update, [Feature]Response
from ..repository import [Feature]Repository
from ..exceptions import NotFoundError, DuplicateError

router = APIRouter(prefix="/[features]", tags=["[Features]"])

async def get_service(db: AsyncSession = Depends(get_db)) -> [Feature]Service:
    repo = [Feature]Repository(db)
    return [Feature]Service(repo)

@router.post("", response_model=[Feature]Response, status_code=201)
async def create([feature]: [Feature]Create, service: [Feature]Service = Depends(get_service)):
    """Create new [feature]"""
    try:
        return await service.create([feature])
    except DuplicateError as e:
        raise HTTPException(status_code=409, detail=str(e))

@router.get("/{id}", response_model=[Feature]Response)
async def get(id: str, service: [Feature]Service = Depends(get_service)):
    """Get [feature] by ID"""
    try:
        return await service.get(id)
    except NotFoundError as e:
        raise HTTPException(status_code=404, detail=str(e))

@router.get("", response_model=List[[Feature]Response])
async def list_features(
    skip: int = Query(0, ge=0),
    limit: int = Query(10, ge=1, le=100),
    service: [Feature]Service = Depends(get_service)
):
    """List [features]"""
    return await service.list(skip=skip, limit=limit)

@router.put("/{id}", response_model=[Feature]Response)
async def update(
    id: str,
    data: [Feature]Update,
    service: [Feature]Service = Depends(get_service)
):
    """Update [feature]"""
    try:
        return await service.update(id, data)
    except NotFoundError as e:
        raise HTTPException(status_code=404, detail=str(e))

@router.delete("/{id}", status_code=204)
async def delete(id: str, service: [Feature]Service = Depends(get_service)):
    """Delete [feature]"""
    try:
        await service.delete(id)
    except NotFoundError as e:
        raise HTTPException(status_code=404, detail=str(e))
```

---

## 7. Error Handling

```python
# exceptions.py
class ApplicationError(Exception):
    """Base application error"""
    def __init__(self, message: str, code: str = "ERROR"):
        self.message = message
        self.code = code
        super().__init__(self.message)

class NotFoundError(ApplicationError):
    def __init__(self, message: str):
        super().__init__(message, "NOT_FOUND")

class DuplicateError(ApplicationError):
    def __init__(self, message: str):
        super().__init__(message, "DUPLICATE")

class ValidationError(ApplicationError):
    def __init__(self, message: str):
        super().__init__(message, "VALIDATION_ERROR")

# main.py or app.py
from fastapi import FastAPI
from fastapi.responses import JSONResponse

@app.exception_handler(ApplicationError)
async def handle_application_error(request, exc):
    return JSONResponse(
        status_code=500,
        content={
            "error": exc.code,
            "message": exc.message,
        },
    )
```

---

## 8. Testing

### Unit Tests

```python
# tests/test_service.py
import pytest
from unittest.mock import AsyncMock, MagicMock
from ..service import [Feature]Service
from ..schemas import [Feature]Create, [Feature]Update
from ..exceptions import NotFoundError, DuplicateError

@pytest.fixture
def mock_repository():
    return AsyncMock()

@pytest.fixture
def service(mock_repository):
    return [Feature]Service(mock_repository)

@pytest.mark.asyncio
async def test_create_success(service, mock_repository):
    # Arrange
    data = [Feature]Create(name="Test", description="Test description")
    mock_repository.get_by_name.return_value = None
    mock_repository.create.return_value = MagicMock(id="123", name="Test")
    
    # Act
    result = await service.create(data)
    
    # Assert
    assert result.id == "123"
    mock_repository.get_by_name.assert_called_once_with("Test")
    mock_repository.create.assert_called_once()

@pytest.mark.asyncio
async def test_create_duplicate(service, mock_repository):
    # Arrange
    data = [Feature]Create(name="Test")
    mock_repository.get_by_name.return_value = MagicMock()
    
    # Act & Assert
    with pytest.raises(DuplicateError):
        await service.create(data)

@pytest.mark.asyncio
async def test_get_not_found(service, mock_repository):
    # Arrange
    mock_repository.get.return_value = None
    
    # Act & Assert
    with pytest.raises(NotFoundError):
        await service.get("999")
```

### Integration Tests

```python
# tests/test_integration.py
import pytest
from fastapi.testclient import TestClient
from app import app

client = TestClient(app)

def test_create_[feature]():
    response = client.post(
        "/api/v1/[features]",
        json={"name": "Test", "description": "Test description"}
    )
    assert response.status_code == 201
    assert response.json()["name"] == "Test"

def test_get_[feature]():
    # Create first
    create_response = client.post(
        "/api/v1/[features]",
        json={"name": "Test"}
    )
    feature_id = create_response.json()["id"]
    
    # Get
    response = client.get(f"/api/v1/[features]/{feature_id}")
    assert response.status_code == 200
    assert response.json()["id"] == feature_id

def test_list_[features]():
    response = client.get("/api/v1/[features]?limit=10")
    assert response.status_code == 200
    assert "data" in response.json()
```

---

## 9. Dependencies

### requirements.txt
```
fastapi==0.104.1
sqlalchemy==2.0.23
pydantic==2.5.0
pydantic[email]==2.5.0
sqlalchemy[asyncio]==2.0.23
asyncpg==0.29.0
pytest==7.4.3
pytest-asyncio==0.21.1
httpx==0.25.1
```

---

## 10. Configuration

```python
# config.py
from pydantic_settings import BaseSettings

class Settings(BaseSettings):
    # Database
    database_url: str = "postgresql+asyncpg://user:password@localhost/db"
    
    # API
    api_title: str = "[Feature] API"
    api_version: str = "1.0.0"
    
    # Logging
    log_level: str = "INFO"
    
    class Config:
        env_file = ".env"

settings = Settings()
```

---

## 11. Key Python Principles

### Used
- ✅ Type hints throughout
- ✅ Async/await for concurrency
- ✅ Dependency injection
- ✅ Pydantic for validation
- ✅ SQLAlchemy ORM
- ✅ Exception handling
- ✅ Comprehensive testing
- ✅ Clean separation of concerns

### Python-Specific Benefits
- Dynamic typing with type hints
- Rich ecosystem (FastAPI, SQLAlchemy, pytest)
- Easy to read and maintain
- Rapid development
- Strong community support

---

**Version**: 1.0
**Framework**: FastAPI + SQLAlchemy
**Python Version**: 3.10+
