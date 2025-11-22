@echo off
echo Pushing code to GitHub...

REM Initialize git if needed
if not exist .git (
    echo Initializing git repository...
    git init
)

REM Add all files
echo Adding files...
git add .

REM Check if there are changes to commit
git diff --cached --quiet
if %ERRORLEVEL% EQU 0 (
    echo No changes to commit.
    echo Checking if remote is set...
) else (
    echo Committing changes...
    git commit -m "Initial commit: AppDirect India AI Workshop event registration system

- React + TypeScript frontend with Vite
- Golang backend with Firebase Firestore
- Event registration system with admin panel
- Speakers and sessions management
- Analytics dashboard with pie charts
- Modern responsive UI with animations"
)

REM Set remote
echo Setting remote repository...
git remote remove origin 2>nul
git remote add origin https://github.com/paraspatil11/India-AI-Workshop.git

REM Set branch to main
git branch -M main 2>nul

REM Push to GitHub
echo Pushing to GitHub...
echo.
echo NOTE: You may be prompted for GitHub credentials.
echo Use your GitHub username and a Personal Access Token (not password).
echo.
git push -u origin main

if %ERRORLEVEL% EQU 0 (
    echo.
    echo SUCCESS! Code pushed to GitHub.
    echo Repository: https://github.com/paraspatil11/India-AI-Workshop
) else (
    echo.
    echo ERROR: Push failed. Please check the error messages above.
    echo.
    echo Common issues:
    echo - Authentication: Use Personal Access Token instead of password
    echo - Create token at: https://github.com/settings/tokens
)

pause

