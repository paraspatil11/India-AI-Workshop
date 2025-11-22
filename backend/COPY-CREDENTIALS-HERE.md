# Copy Firebase Credentials Here

## Quick Fix - Easiest Solution

1. **Copy your `service-account.json` file to this directory (backend/)**

2. **Update your `.env` file** in the backend directory:

```env
FIREBASE_SERVICE_ACCOUNT_PATH=./service-account.json
```

OR just:

```env
FIREBASE_SERVICE_ACCOUNT_PATH=service-account.json
```

This uses a relative path which works on all systems and avoids Windows path issues.

3. **Restart the backend:**

```bash
go run main.go
```

## Alternative: Fix the Path in .env

If you want to keep the file in its original location, fix the path in your `.env` file.

**Your current path (broken):**
```
C:UsersHPDownloadsAI-Workshop-Kit-20251122T061029Z-1-001AI-Workshop-Kitservice-account.json
```

**Should be (with forward slashes):**
```
C:/Users/HP/Downloads/AI-Workshop-Kit-20251122T061029Z-1-001/AI-Workshop-Kit/service-account.json
```

OR use backslashes with proper escaping (not recommended):
```
C:\\Users\\HP\\Downloads\\AI-Workshop-Kit-20251122T061029Z-1-001\\AI-Workshop-Kit\\service-account.json
```

**Best option:** Use forward slashes - they work on both Windows and Unix systems!

