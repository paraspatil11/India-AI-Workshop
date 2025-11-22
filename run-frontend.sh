#!/bin/bash

echo "Setting up frontend..."

cd frontend

# Check if Node.js is installed
if ! command -v node &> /dev/null; then
    echo "Error: Node.js is not installed. Please install Node.js 18 or later."
    exit 1
fi

# Check if npm is installed
if ! command -v npm &> /dev/null; then
    echo "Error: npm is not installed. Please install npm."
    exit 1
fi

echo "Installing npm dependencies..."
npm install

echo "Starting frontend development server..."
echo "Frontend will be available at http://localhost:5173"
echo "Make sure the backend is running on http://localhost:8080"

npm run dev

