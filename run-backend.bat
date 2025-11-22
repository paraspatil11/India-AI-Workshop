@echo off
echo Setting up backend...

cd backend

where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo Error: Go is not installed. Please install Go 1.21 or later.
    exit /b 1
)

echo Installing Go dependencies...
go mod download

echo Starting backend server...
echo Make sure you have set up your .env file in the backend directory
echo Required environment variables:
echo   - FIREBASE_PROJECT_ID
echo   - FIREBASE_SERVICE_ACCOUNT_PATH (or FIREBASE_CREDENTIALS_JSON)
echo   - ADMIN_PASSWORD
echo   - ATTENDEES_SUBCOLLECTION_ID
echo.
echo Starting server on http://localhost:8080

go run main.go

