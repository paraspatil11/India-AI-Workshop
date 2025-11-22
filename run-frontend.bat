@echo off
echo Setting up frontend...

cd frontend

where node >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo Error: Node.js is not installed. Please install Node.js 18 or later.
    exit /b 1
)

where npm >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo Error: npm is not installed. Please install npm.
    exit /b 1
)

echo Installing npm dependencies...
call npm install

echo Starting frontend development server...
echo Frontend will be available at http://localhost:5173
echo Make sure the backend is running on http://localhost:8080

call npm run dev

