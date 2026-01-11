"""
SQLite database initialization and management.
"""
import sqlite3
import json
from pathlib import Path
from datetime import datetime
from typing import Optional, Dict, Any, List


class Database:
    """SQLite database manager."""
    
    DB_PATH = Path(__file__).parent.parent.parent / "data" / "budget_agent.db"
    
    def __init__(self):
        """Initialize database connection."""
        self.DB_PATH.parent.mkdir(parents=True, exist_ok=True)
        self.connection = None
        self.init_db()
    
    def get_connection(self):
        """Get database connection."""
        # Create a new connection for each thread
        conn = sqlite3.connect(str(self.DB_PATH), check_same_thread=False)
        conn.row_factory = sqlite3.Row
        return conn
    
    def close(self):
        """Close database connection."""
        if self.connection:
            self.connection.close()
            self.connection = None
    
    def init_db(self):
        """Initialize database tables."""
        conn = self.get_connection()
        cursor = conn.cursor()
        
        # Tabela LK_FORMS - Armazena submissões de formulários
        cursor.execute('''
            CREATE TABLE IF NOT EXISTS LK_FORMS (
                form_id TEXT PRIMARY KEY,
                project_title TEXT NOT NULL,
                rooms TEXT NOT NULL,
                work_types TEXT NOT NULL,
                quality TEXT NOT NULL,
                timeline TEXT NOT NULL,
                budget_range TEXT,
                additional_notes TEXT,
                name TEXT NOT NULL,
                email TEXT NOT NULL,
                phone TEXT,
                submitted_at TIMESTAMP NOT NULL,
                created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
            )
        ''')
        
        # Tabela LK_BUDGETS_ORDERS - Armazena orçamentos gerados
        cursor.execute('''
            CREATE TABLE IF NOT EXISTS LK_BUDGETS_ORDERS (
                budget_id TEXT PRIMARY KEY,
                form_id TEXT NOT NULL,
                project_title TEXT NOT NULL,
                line_items TEXT NOT NULL,
                subtotal REAL NOT NULL,
                tax REAL NOT NULL,
                total REAL NOT NULL,
                available_dates TEXT NOT NULL,
                estimated_duration_days INTEGER NOT NULL,
                quality_level TEXT NOT NULL,
                timeline_option TEXT NOT NULL,
                budget_json TEXT NOT NULL,
                status TEXT DEFAULT 'pending',
                created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                expires_at TIMESTAMP,
                FOREIGN KEY (form_id) REFERENCES LK_FORMS(form_id)
            )
        ''')
        
        # Tabela LK_CONTRACTS - Armazena contratos fechados
        cursor.execute('''
            CREATE TABLE IF NOT EXISTS LK_CONTRACTS (
                contract_id TEXT PRIMARY KEY,
                budget_id TEXT NOT NULL,
                form_id TEXT NOT NULL,
                project_title TEXT NOT NULL,
                total_value REAL NOT NULL,
                status TEXT DEFAULT 'active',
                signed_at TIMESTAMP,
                start_date TIMESTAMP,
                end_date TIMESTAMP,
                notes TEXT,
                contract_json TEXT NOT NULL,
                created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                FOREIGN KEY (budget_id) REFERENCES LK_BUDGETS_ORDERS(budget_id),
                FOREIGN KEY (form_id) REFERENCES LK_FORMS(form_id)
            )
        ''')
        
        conn.commit()
    
    def save_form_submission(self, form_data: Dict[str, Any]) -> str:
        """Save form submission to database."""
        conn = self.get_connection()
        cursor = conn.cursor()
        
        form_id = f"FORM_{datetime.now().strftime('%Y%m%d%H%M%S%f')}"
        
        cursor.execute('''
            INSERT INTO LK_FORMS (
                form_id, project_title, rooms, work_types, quality, timeline,
                budget_range, additional_notes, name, email, phone, submitted_at
            ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
        ''', (
            form_id,
            form_data['projectTitle'],
            json.dumps(form_data['rooms']),
            json.dumps(form_data['workTypes']),
            form_data['quality'],
            form_data['timeline'],
            form_data.get('budgetRange'),
            form_data.get('additionalNotes'),
            form_data['name'],
            form_data['email'],
            form_data.get('phone'),
            form_data['submittedAt']
        ))
        
        conn.commit()
        return form_id
    
    def save_budget(self, budget_data: Dict[str, Any]) -> str:
        """Save budget to database."""
        conn = self.get_connection()
        cursor = conn.cursor()
        
        budget_id = budget_data['budget_id']
        
        cursor.execute('''
            INSERT INTO LK_BUDGETS_ORDERS (
                budget_id, form_id, project_title, line_items, subtotal, tax, total,
                available_dates, estimated_duration_days, quality_level, timeline_option,
                budget_json, status, expires_at
            ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
        ''', (
            budget_id,
            budget_data['submission_id'],
            budget_data['project_title'],
            json.dumps(budget_data['line_items']),
            budget_data['subtotal'],
            budget_data['tax'],
            budget_data['total'],
            json.dumps(budget_data['available_dates']),
            budget_data['estimated_duration_days'],
            budget_data['quality_level'],
            budget_data['timeline_option'],
            json.dumps(budget_data),
            'pending',
            budget_data.get('expires_at')
        ))
        
        conn.commit()
        return budget_id
    
    def get_budget(self, budget_id: str) -> Optional[Dict[str, Any]]:
        """Get budget from database."""
        conn = self.get_connection()
        cursor = conn.cursor()
        
        cursor.execute('SELECT budget_json FROM LK_BUDGETS_ORDERS WHERE budget_id = ?', (budget_id,))
        row = cursor.fetchone()
        
        if row:
            return json.loads(row['budget_json'])
        return None
    
    def get_form_submission(self, form_id: str) -> Optional[Dict[str, Any]]:
        """Get form submission from database."""
        conn = self.get_connection()
        cursor = conn.cursor()
        
        cursor.execute('SELECT * FROM LK_FORMS WHERE form_id = ?', (form_id,))
        row = cursor.fetchone()
        
        if row:
            return {
                'form_id': row['form_id'],
                'project_title': row['project_title'],
                'rooms': json.loads(row['rooms']),
                'work_types': json.loads(row['work_types']),
                'quality': row['quality'],
                'timeline': row['timeline'],
                'budget_range': row['budget_range'],
                'additional_notes': row['additional_notes'],
                'name': row['name'],
                'email': row['email'],
                'phone': row['phone'],
                'submitted_at': row['submitted_at'],
                'created_at': row['created_at']
            }
        return None
    
    def save_contract(self, contract_data: Dict[str, Any]) -> str:
        """Save contract to database."""
        conn = self.get_connection()
        cursor = conn.cursor()
        
        contract_id = contract_data['contract_id']
        
        cursor.execute('''
            INSERT INTO LK_CONTRACTS (
                contract_id, budget_id, form_id, project_title, total_value,
                status, signed_at, start_date, end_date, notes, contract_json
            ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
        ''', (
            contract_id,
            contract_data['budget_id'],
            contract_data['form_id'],
            contract_data['project_title'],
            contract_data['total_value'],
            contract_data.get('status', 'active'),
            contract_data.get('signed_at'),
            contract_data.get('start_date'),
            contract_data.get('end_date'),
            contract_data.get('notes'),
            json.dumps(contract_data)
        ))
        
        conn.commit()
        return contract_id
    
    def get_contract(self, contract_id: str) -> Optional[Dict[str, Any]]:
        """Get contract from database."""
        conn = self.get_connection()
        cursor = conn.cursor()
        
        cursor.execute('SELECT contract_json FROM LK_CONTRACTS WHERE contract_id = ?', (contract_id,))
        row = cursor.fetchone()
        
        if row:
            return json.loads(row['contract_json'])
        return None
    
    def list_budgets(self, limit: int = 10) -> List[Dict[str, Any]]:
        """List recent budgets."""
        conn = self.get_connection()
        cursor = conn.cursor()
        
        cursor.execute('''
            SELECT budget_id, project_title, total, status, created_at
            FROM LK_BUDGETS_ORDERS
            ORDER BY created_at DESC
            LIMIT ?
        ''', (limit,))
        
        rows = cursor.fetchall()
        return [dict(row) for row in rows]
    
    def list_forms(self, limit: int = 10) -> List[Dict[str, Any]]:
        """List recent form submissions."""
        conn = self.get_connection()
        cursor = conn.cursor()
        
        cursor.execute('''
            SELECT form_id, project_title, name, email, submitted_at
            FROM LK_FORMS
            ORDER BY submitted_at DESC
            LIMIT ?
        ''', (limit,))
        
        rows = cursor.fetchall()
        return [dict(row) for row in rows]
