#!/bin/bash

echo "Setting up backend..."

cd backend

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

echo "Installing Go dependencies..."
go mod download

echo "Starting backend server..."
echo "Make sure you have set up your .env file in the backend directory"
echo "Required environment variables:"
echo "  - FIREBASE_PROJECT_ID"
echo "  - FIREBASE_SERVICE_ACCOUNT_PATH (or FIREBASE_CREDENTIALS_JSON)"
echo "  - ADMIN_PASSWORD"
echo "  - ATTENDEES_SUBCOLLECTION_ID"
echo ""
echo "Starting server on http://localhost:8080"

go run main.go

