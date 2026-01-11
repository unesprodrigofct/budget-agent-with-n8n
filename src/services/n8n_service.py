"""
n8n integration service.
"""
from typing import Dict, Any, Optional
import requests
from src.utils.exceptions import ServiceException


class N8NService:
    """Service for n8n workflow integration."""
    
    def __init__(self, base_url: str, api_key: Optional[str] = None):
        """Initialize n8n service."""
        self.base_url = base_url.rstrip('/')
        self.api_key = api_key
        self.timeout = 30
    
    def trigger_workflow(self, workflow_id: str, data: Dict[str, Any]) -> Dict[str, Any]:
        """Trigger n8n workflow."""
        url = f"{self.base_url}/api/v1/workflows/{workflow_id}/execute"
        
        headers = {"Content-Type": "application/json"}
        if self.api_key:
            headers["X-N8N-API-KEY"] = self.api_key
        
        payload = {"data": data}
        
        try:
            response = requests.post(url, json=payload, headers=headers, timeout=self.timeout)
            response.raise_for_status()
            return response.json()
        except requests.exceptions.RequestException as e:
            raise ServiceException(f"n8n workflow error: {str(e)}")
    
    def get_workflow_status(self, execution_id: str) -> Dict[str, Any]:
        """Get workflow execution status."""
        url = f"{self.base_url}/api/v1/executions/{execution_id}"
        
        headers = {}
        if self.api_key:
            headers["X-N8N-API-KEY"] = self.api_key
        
        try:
            response = requests.get(url, headers=headers, timeout=self.timeout)
            response.raise_for_status()
            return response.json()
        except requests.exceptions.RequestException as e:
            raise ServiceException(f"n8n status error: {str(e)}")
    
    def send_webhook(self, webhook_path: str, data: Dict[str, Any]) -> Dict[str, Any]:
        """Send data to n8n webhook."""
        url = f"{self.base_url}/webhook/{webhook_path}"
        
        try:
            response = requests.post(url, json=data, timeout=self.timeout)
            response.raise_for_status()
            return response.json() if response.content else {}
        except requests.exceptions.RequestException as e:
            raise ServiceException(f"n8n webhook error: {str(e)}")
    
    def trigger_llm_workflow(self, workflow_id: str, form_data: Dict[str, Any]) -> Dict[str, Any]:
        """Trigger n8n workflow with LLM processing."""
        payload = {
            "form_data": form_data,
            "use_llm": True
        }
        return self.trigger_workflow(workflow_id, payload)

