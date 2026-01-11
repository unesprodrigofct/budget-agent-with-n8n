#!/bin/bash
# Script to start n8n and related services

echo "Starting Budget Agent services..."

cd "$(dirname "$0")"

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "ERROR: Docker is not installed!"
    exit 1
fi

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo "ERROR: Docker Compose is not installed!"
    exit 1
fi

# Try to start without sudo first
if docker ps &>/dev/null; then
    echo "Docker permissions OK"
    docker-compose up -d
else
    echo "No Docker permissions, trying with sudo..."
    sudo docker-compose up -d
fi

# Wait a few seconds for containers to start
echo "Waiting for containers to start..."
sleep 5

# Check status
echo ""
echo "Container status:"
if docker ps &>/dev/null; then
    docker-compose ps
else
    sudo docker-compose ps
fi

echo ""
echo "Services started!"
echo ""
echo "Access n8n at: http://localhost:5678"
echo "Username: admin"
echo "Password: admin"
echo ""
echo "API is at: http://localhost:5000"
echo "Health check: http://localhost:5000/health"
echo ""
echo "To stop services:"
echo "  docker-compose down"
echo "  or"
echo "  sudo docker-compose down"

