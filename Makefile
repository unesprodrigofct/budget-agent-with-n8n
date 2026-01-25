# Makefile for Budget Agent API

.PHONY: help build up down logs test test-budget test-forms run-api clean

help:
	@echo "Budget Agent API - Makefile Commands"
	@echo "====================================="
	@echo "make build      - Build Docker images"
	@echo "make up         - Start services (docker-compose)"
	@echo "make down       - Stop services"
	@echo "make logs       - View service logs"
	@echo "make test       - Run all tests inside container"
	@echo "make test-budget - Run budget service tests"
	@echo "make test-forms  - Run forms service tests"
	@echo "make run-api    - Run API server locally (requires Go)"
	@echo "make clean      - Clean up containers and images"
	@echo "make curl-health - Test health endpoint"
	@echo "make curl-budget - Test budget estimation endpoint"

# Docker commands
build:
	@echo "Building Docker images..."
	docker-compose build

up:
	@echo "Starting services..."
	docker-compose up -d
	@echo "Services started!"
	@echo "n8n: http://localhost:5678 (admin/admin)"
	@echo "Budget API: http://localhost:8000"
	@echo "Ollama: http://localhost:11434"

down:
	@echo "Stopping services..."
	docker-compose down

logs:
	docker-compose logs -f

logs-api:
	docker-compose logs -f budget-api

clean:
	@echo "Cleaning up..."
	docker-compose down -v
	rm -f apis/budget.db

# Testing commands
test:
	@echo "Running all tests in container..."
	docker run --rm -v $$(pwd)/apis:/workspace -w /workspace golang:1.21 \
		bash -c "go mod download && go test -v ./..."

test-budget:
	@echo "Running budget service tests in container..."
	docker run --rm -v $$(pwd)/apis:/workspace -w /workspace golang:1.21 \
		bash -c "go mod download && go test -v ./api/budget/..."

test-forms:
	@echo "Running forms service tests in container..."
	docker run --rm -v $$(pwd)/apis:/workspace -w /workspace golang:1.21 \
		bash -c "go mod download && go test -v ./api/forms/..."

test-coverage:
	@echo "Running tests with coverage..."
	docker run --rm -v $$(pwd)/apis:/workspace -w /workspace golang:1.21 \
		bash -c "go mod download && go test -cover -v ./..."

# Local testing (requires Go installed)
run-api:
	@echo "Running API server locally..."
	cd apis && go run main.go

# API Testing - curl commands
curl-health:
	@echo "Testing health endpoint..."
	curl -s http://localhost:8000/health | jq '.'

curl-budget:
	@echo "Testing budget estimation endpoint..."
	curl -s -X POST http://localhost:8000/api/budget/estimate \
		-H "Content-Type: application/json" \
		-d '{ \
			"project_type": "web_app", \
			"project_scope": "medium", \
			"team_size": 3, \
			"urgency": "normal", \
			"has_integrations": true \
		}' | jq '.'

curl-budget-automation:
	@echo "Testing automation budget..."
	curl -s -X POST http://localhost:8000/api/budget/estimate \
		-H "Content-Type: application/json" \
		-d '{ \
			"project_type": "automation", \
			"project_scope": "small", \
			"team_size": 2, \
			"urgency": "high", \
			"has_integrations": false \
		}' | jq '.'

curl-budget-ai:
	@echo "Testing AI app budget..."
	curl -s -X POST http://localhost:8000/api/budget/estimate \
		-H "Content-Type: application/json" \
		-d '{ \
			"project_type": "ai_app", \
			"project_scope": "large", \
			"team_size": 6, \
			"urgency": "high", \
			"has_integrations": true \
		}' | jq '.'

curl-forms-submit:
	@echo "Testing form submission..."
	curl -s -X POST http://localhost:8000/api/forms/submissions \
		-H "Content-Type: application/json" \
		-d '{ \
			"What is your name": "Rodrigo", \
			"What is your email address": "test@example.com", \
			"What type of project do you want to build": "Automation", \
			"Briefly describe your project goal": "Automation job for data ingestion", \
			"How complex is the project": "Very simple", \
			"Do you already have clear requirements defined": "Yes", \
			"Desired timeline for delivery": "ASAP", \
			"Any additional notes or constraints": "none", \
			"has_integrations": false \
		}' | jq '.'

curl-forms-list:
	@echo "Testing form list..."
	curl -s http://localhost:8000/api/forms/submissions?page=1&page_size=10 | jq '.'

# All tests
test-all: test-coverage

.DEFAULT_GOAL := help
