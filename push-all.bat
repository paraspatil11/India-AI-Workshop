@echo off
echo ========================================
echo Pushing code to GitHub
echo ========================================
echo.

REM Initialize git if needed
if not exist .git (
    echo [1/7] Initializing git repository...
    git init
) else (
    echo [1/7] Git repository already initialized
)

echo.
echo [2/7] Setting remote repository...
git remote remove origin 2>nul
git remote add origin https://github.com/paraspatil11/India-AI-Workshop.git

echo.
echo [3/7] Adding files to git...
git add .

echo.
echo [4/7] Checking what will be committed...
git status

echo.
echo [5/7] Verifying sensitive files are excluded...
echo Checking for .env files...
git ls-files | findstr /i ".env" >nul
if %ERRORLEVEL% EQU 0 (
    echo WARNING: .env files found! Please check .gitignore
    pause
    exit /b 1
) else (
    echo OK: .env files excluded
)

echo Checking for service-account.json...
git ls-files | findstr /i "service-account.json" >nul
if %ERRORLEVEL% EQU 0 (
    echo WARNING: service-account.json found! Please check .gitignore
    pause
    exit /b 1
) else (
    echo OK: service-account.json excluded
)

echo.
echo [6/7] Committing changes...
git commit -m "Initial commit: AppDirect India AI Workshop event registration system

- React + TypeScript frontend with Vite
- Golang backend with Firebase Firestore
- Event registration system with admin panel
- Speakers and sessions management
- Analytics dashboard with pie charts
- Modern responsive UI with animations"

if %ERRORLEVEL% NEQ 0 (
    echo ERROR: Commit failed. Checking status...
    git status
    pause
    exit /b 1
)

echo.
echo [7/7] Pushing to GitHub...
echo.
echo NOTE: You may be prompted for GitHub credentials.
echo Use your GitHub username and a Personal Access Token (not password).
echo Create token at: https://github.com/settings/tokens
echo.

git branch -M main
git push -u origin main

if %ERRORLEVEL% EQU 0 (
    echo.
    echo ========================================
    echo SUCCESS! Code pushed to GitHub!
    echo ========================================
    echo Repository: https://github.com/paraspatil11/India-AI-Workshop
    echo.
    echo IMPORTANT: Verify that .env files and service-account.json
    echo are NOT visible in the GitHub repository!
    echo.
) else (
    echo.
    echo ========================================
    echo ERROR: Push failed!
    echo ========================================
    echo Common issues:
    echo 1. Authentication: Use Personal Access Token instead of password
    echo 2. Create token at: https://github.com/settings/tokens
    echo 3. Token needs 'repo' scope
    echo.
    echo Try running again or check the error messages above.
    echo.
)

pause

