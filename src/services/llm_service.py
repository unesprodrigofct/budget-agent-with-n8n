"""
Local LLM service for AI operations.
"""
import json
from typing import Dict, Any, Optional, List
import requests
from src.utils.exceptions import ServiceException


class LLMService:
    """Service for local LLM integration."""
    
    def __init__(self, base_url: str, model: str, api_key: Optional[str] = None):
        """Initialize LLM service."""
        self.base_url = base_url.rstrip('/')
        self.model = model
        self.api_key = api_key
        self.timeout = 30
    
    def generate(self, prompt: str, temperature: float = 0.7, max_tokens: int = 2000) -> str:
        """Generate text from prompt."""
        url = f"{self.base_url}/api/generate"
        
        payload = {
            "model": self.model,
            "prompt": prompt,
            "options": {
                "temperature": temperature,
                "num_predict": max_tokens
            }
        }
        
        try:
            response = requests.post(url, json=payload, timeout=self.timeout)
            response.raise_for_status()
            data = response.json()
            return data.get('response', '')
        except requests.exceptions.RequestException as e:
            raise ServiceException(f"LLM service error: {str(e)}")
    
    def chat(self, messages: List[Dict[str, str]], temperature: float = 0.7) -> str:
        """Chat completion with message history."""
        url = f"{self.base_url}/api/chat"
        
        payload = {
            "model": self.model,
            "messages": messages,
            "options": {
                "temperature": temperature
            }
        }
        
        try:
            response = requests.post(url, json=payload, timeout=self.timeout)
            response.raise_for_status()
            data = response.json()
            return data.get('message', {}).get('content', '')
        except requests.exceptions.RequestException as e:
            raise ServiceException(f"LLM service error: {str(e)}")
    
    def analyze_form_data(self, form_data: Dict[str, Any]) -> Dict[str, Any]:
        """Analyze form data using LLM."""
        prompt = f"""Analyze the following form submission data and extract key information:
{json.dumps(form_data, indent=2)}

Return a JSON object with:
- project_type: inferred project type
- complexity: low/medium/high
- estimated_duration: days
- priority_items: list of critical items
"""
        
        response = self.generate(prompt)
        
        try:
            return json.loads(response)
        except json.JSONDecodeError:
            return {"analysis": response}
    
    def generate_budget_recommendations(self, submission_data: Dict[str, Any]) -> Dict[str, Any]:
        """Generate budget recommendations using LLM."""
        prompt = f"""Based on the following project submission, provide budget recommendations:
Project Type: {submission_data.get('project_type', 'N/A')}
Area: {submission_data.get('area', 'N/A')}
Location: {submission_data.get('location', 'N/A')}
Budget Range: {submission_data.get('budget_range', 'N/A')}

Return a JSON object with recommended prices for:
- labor: price per unit
- materials: price per unit
- equipment: price per unit
- permits: total price
- design: total price

Format: {{"labor": {{"price": 60.00, "reason": "..."}}, ...}}
"""
        
        response = self.generate(prompt, temperature=0.5)
        
        try:
            recommendations = json.loads(response)
            return recommendations
        except json.JSONDecodeError:
            return {}

