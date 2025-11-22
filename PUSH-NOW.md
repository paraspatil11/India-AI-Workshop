# Push Code to GitHub - Quick Guide

## ⚠️ Important: Before Pushing

The `.gitignore` file has been updated to exclude sensitive files including `service-account.json`. Make sure sensitive credentials are NOT pushed to GitHub!

## Quick Push - Run This Script

**Windows:**
```bash
push-to-github.bat
```

**Linux/Mac:**
```bash
chmod +x push-to-github.sh
./push-to-github.sh
```

## Manual Push Steps

### 1. Initialize Git (if needed)
```bash
git init
```

### 2. Add Remote
```bash
git remote add origin https://github.com/paraspatil11/India-AI-Workshop.git
```

If remote already exists:
```bash
git remote set-url origin https://github.com/paraspatil11/India-AI-Workshop.git
```

### 3. Check What Will Be Committed
```bash
git status
```

**IMPORTANT:** Verify that `.env` files and `service-account.json` are NOT listed!

### 4. Add Files
```bash
git add .
```

### 5. Commit
```bash
git commit -m "Initial commit: AppDirect India AI Workshop event registration system

- React + TypeScript frontend with Vite
- Golang backend with Firebase Firestore
- Event registration system with admin panel
- Speakers and sessions management
- Analytics dashboard with pie charts
- Modern responsive UI with animations"
```

### 6. Push to GitHub
```bash
git branch -M main
git push -u origin main
```

## GitHub Authentication

When prompted for credentials:
- **Username:** Your GitHub username
- **Password:** Use a **Personal Access Token** (NOT your GitHub password)

### Create Personal Access Token

1. Go to: https://github.com/settings/tokens
2. Click "Generate new token" → "Generate new token (classic)"
3. Give it a name (e.g., "India-AI-Workshop")
4. Select scopes: Check `repo` (full control of private repositories)
5. Click "Generate token"
6. **Copy the token immediately** (you won't see it again!)
7. Use this token as your password when pushing

## After Pushing

Your code will be available at:
**https://github.com/paraspatil11/India-AI-Workshop**

## Verify Sensitive Files Are NOT in Repository

After pushing, verify that sensitive files are not in the repository:

1. Go to: https://github.com/paraspatil11/India-AI-Workshop
2. Check that these files are **NOT** visible:
   - `.env`
   - `backend/service-account.json`
   - `backend/.env`

If you see any of these files, **immediately delete them** from GitHub:
- Go to the file
- Click the trash icon
- Commit the deletion
- Consider rotating any exposed secrets

## Repository Structure

The repository will contain:
- ✅ Source code (React, Go)
- ✅ Configuration files
- ✅ Documentation
- ✅ Build scripts
- ❌ NO `.env` files
- ❌ NO service account keys
- ❌ NO `node_modules/`

This is correct and secure!

