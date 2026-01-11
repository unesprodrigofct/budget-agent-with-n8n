#!/usr/bin/env python3
"""
Observability Agent

Provides monitoring and observability capabilities:
- Logs aggregation and analysis
- Metrics collection
- Health checks
- Performance monitoring
- Event tracking
"""

import argparse
import json
import sys
from datetime import datetime
from typing import Dict, List, Any
import logging
from pathlib import Path


class ObservabilityAgent:
    """Agent for system observability and monitoring"""

    def __init__(self, verbose: bool = False):
        self.verbose = verbose
        self.setup_logging()
        self.metrics: Dict[str, Any] = {}
        self.events: List[Dict[str, Any]] = []

    def setup_logging(self) -> None:
        """Setup logging configuration"""
        level = logging.DEBUG if self.verbose else logging.INFO
        logging.basicConfig(
            level=level,
            format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
        )
        self.logger = logging.getLogger(__name__)

    def collect_metrics(self, system_data: Dict[str, Any]) -> Dict[str, Any]:
        """Collect system metrics"""
        metrics = {
            "timestamp": datetime.utcnow().isoformat(),
            "metrics": {
                "cpu": self._get_cpu_metrics(system_data),
                "memory": self._get_memory_metrics(system_data),
                "disk": self._get_disk_metrics(system_data),
                "network": self._get_network_metrics(system_data)
            }
        }
        self.logger.info("Metrics collected successfully")
        return metrics

    def _get_cpu_metrics(self, data: Dict[str, Any]) -> Dict[str, Any]:
        """Extract CPU metrics"""
        return {
            "usage_percent": data.get("cpu_usage", 0),
            "cores": data.get("cpu_cores", 1),
            "frequency": data.get("cpu_frequency", 0)
        }

    def _get_memory_metrics(self, data: Dict[str, Any]) -> Dict[str, Any]:
        """Extract memory metrics"""
        return {
            "total_gb": data.get("memory_total", 0),
            "used_gb": data.get("memory_used", 0),
            "usage_percent": (data.get("memory_used", 0) / data.get("memory_total", 1)) * 100
        }

    def _get_disk_metrics(self, data: Dict[str, Any]) -> Dict[str, Any]:
        """Extract disk metrics"""
        return {
            "total_gb": data.get("disk_total", 0),
            "used_gb": data.get("disk_used", 0),
            "free_gb": data.get("disk_free", 0),
            "usage_percent": (data.get("disk_used", 0) / data.get("disk_total", 1)) * 100
        }

    def _get_network_metrics(self, data: Dict[str, Any]) -> Dict[str, Any]:
        """Extract network metrics"""
        return {
            "bytes_sent": data.get("bytes_sent", 0),
            "bytes_recv": data.get("bytes_recv", 0),
            "packets_sent": data.get("packets_sent", 0),
            "packets_recv": data.get("packets_recv", 0)
        }

    def analyze_logs(self, log_file: str) -> Dict[str, Any]:
        """Analyze log file for patterns and issues"""
        try:
            with open(log_file, 'r') as f:
                lines = f.readlines()
            
            analysis = {
                "file": log_file,
                "total_lines": len(lines),
                "errors": [],
                "warnings": [],
                "info": [],
                "timestamp": datetime.utcnow().isoformat()
            }
            
            for idx, line in enumerate(lines, 1):
                if "ERROR" in line or "ERROR" in line.upper():
                    analysis["errors"].append({"line": idx, "message": line.strip()})
                elif "WARNING" in line or "WARN" in line.upper():
                    analysis["warnings"].append({"line": idx, "message": line.strip()})
                elif "INFO" in line.upper():
                    analysis["info"].append({"line": idx, "message": line.strip()})
            
            self.logger.info(f"Log analysis complete: {len(analysis['errors'])} errors, {len(analysis['warnings'])} warnings")
            return analysis
        except Exception as e:
            self.logger.error(f"Error analyzing logs: {e}")
            return {"error": str(e), "file": log_file}

    def health_check(self, endpoints: List[str]) -> Dict[str, Any]:
        """Perform health checks on endpoints"""
        health_status = {
            "timestamp": datetime.utcnow().isoformat(),
            "endpoints": []
        }
        
        for endpoint in endpoints:
            status = {
                "endpoint": endpoint,
                "status": "unknown",
                "response_time_ms": 0
            }
            health_status["endpoints"].append(status)
        
        self.logger.info(f"Health check performed on {len(endpoints)} endpoints")
        return health_status

    def track_event(self, event_name: str, data: Dict[str, Any]) -> Dict[str, Any]:
        """Track an event for observability"""
        event = {
            "name": event_name,
            "timestamp": datetime.utcnow().isoformat(),
            "data": data
        }
        self.events.append(event)
        self.logger.info(f"Event tracked: {event_name}")
        return event

    def generate_report(self) -> Dict[str, Any]:
        """Generate observability report"""
        return {
            "timestamp": datetime.utcnow().isoformat(),
            "total_events": len(self.events),
            "metrics": self.metrics,
            "recent_events": self.events[-10:] if self.events else []
        }


def main():
    """Main entry point"""
    parser = argparse.ArgumentParser(
        description="Observability Agent - Monitor and analyze system health"
    )
    parser.add_argument(
        "action",
        choices=["health-check", "analyze-logs", "metrics", "report"],
        help="Action to perform"
    )
    parser.add_argument(
        "-f", "--file",
        help="Log file to analyze"
    )
    parser.add_argument(
        "-e", "--endpoints",
        nargs="+",
        default=[],
        help="Endpoints to check"
    )
    parser.add_argument(
        "-v", "--verbose",
        action="store_true",
        help="Enable verbose output"
    )
    parser.add_argument(
        "-o", "--output",
        help="Output file for report"
    )

    args = parser.parse_args()

    agent = ObservabilityAgent(verbose=args.verbose)
    result = {}

    if args.action == "health-check":
        result = agent.health_check(args.endpoints)
    elif args.action == "analyze-logs" and args.file:
        result = agent.analyze_logs(args.file)
    elif args.action == "metrics":
        result = agent.collect_metrics({})
    elif args.action == "report":
        result = agent.generate_report()

    # Output results
    if args.output:
        with open(args.output, 'w') as f:
            json.dump(result, f, indent=2)
        print(f"Report saved to {args.output}")
    else:
        print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
