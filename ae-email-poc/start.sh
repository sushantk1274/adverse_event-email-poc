#!/bin/bash

# AE Email POC - Quick Start Script

echo "================================================"
echo "🚀 Starting AE Email POC System"
echo "================================================"

# Check if MongoDB is running
if ! pgrep -x mongod > /dev/null; then
    echo "❌ MongoDB is not running!"
    echo "Please start MongoDB first:"
    echo "  brew services start mongodb-community"
    echo "  OR"
    echo "  sudo systemctl start mongod"
    exit 1
fi
echo "✓ MongoDB is running"

# Check if .env file exists
if [ ! -f .env ]; then
    echo "❌ .env file not found!"
    echo "Please create .env file with required variables"
    exit 1
fi
echo "✓ .env file found"

# Run unit tests first
echo ""
echo "Running unit tests..."
go test ./utils/ -v
if [ $? -ne 0 ]; then
    echo "❌ Unit tests failed!"
    exit 1
fi
echo "✓ All unit tests passed"

# Build the application
echo ""
echo "Building application..."
go build -o ae-email-poc
if [ $? -ne 0 ]; then
    echo "❌ Build failed!"
    exit 1
fi
echo "✓ Build successful"

# Start the application
echo ""
echo "================================================"
echo "🎯 Starting server on http://localhost:8080"
echo "================================================"
echo ""
echo "Available endpoints:"
echo "  - GET  http://localhost:8080           (API docs)"
echo "  - GET  http://localhost:8080/health    (Health check)"
echo "  - POST http://localhost:8080/api/send-email"
echo "  - GET  http://localhost:8080/api/cases"
echo "  - GET  http://localhost:8080/api/case/{case_id}"
echo ""
echo "Press Ctrl+C to stop"
echo "================================================"
echo ""

./ae-email-poc
