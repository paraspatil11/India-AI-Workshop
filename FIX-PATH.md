# Fix Firebase Credentials Path Issue

The error shows that the path in your `.env` file is not being read correctly. Here's how to fix it:

## Quick Fix

### Option 1: Use Relative Path (Recommended)

1. Copy your `service-account.json` file to the `backend` directory:
   ```
   backend/service-account.json
   ```

2. Update your `.env` file in the `backend` directory to use:
   ```env
   FIREBASE_SERVICE_ACCOUNT_PATH=./service-account.json
   ```
   
   OR
   
   ```env
   FIREBASE_SERVICE_ACCOUNT_PATH=service-account.json
   ```

### Option 2: Use Forward Slashes

If you want to keep the file in its current location, use forward slashes in the path:

**In `.env` file, use forward slashes:**
```env
FIREBASE_SERVICE_ACCOUNT_PATH=C:/Users/HP/Downloads/AI-Workshop-Kit-20251122T061029Z-1-001/AI-Workshop-Kit/service-account.json
```

**NOT backslashes** (these can cause issues):
```env
FIREBASE_SERVICE_ACCOUNT_PATH=C:\Users\HP\Downloads\...  # Don't use this
```

### Option 3: Use Quotes (If path has spaces)

If your path has spaces, wrap it in quotes:
```env
FIREBASE_SERVICE_ACCOUNT_PATH="C:/Users/HP/Downloads/AI-Workshop-Kit-20251122T061029Z-1-001/AI-Workshop-Kit/service-account.json"
```

## Verify Your .env File

Make sure your `backend/.env` file looks like this:

```env
PORT=8080
FRONTEND_URL=http://localhost:5173
FIREBASE_PROJECT_ID=your-project-id
FIREBASE_SERVICE_ACCOUNT_PATH=./service-account.json
ADMIN_PASSWORD=your-password
ATTENDEES_SUBCOLLECTION_ID=attendees
JWT_SECRET=your-secret-key
```

## After Fixing

Run the backend again:
```bash
cd backend
go run main.go
```

You should see:
```
Server starting on port 8080
```

## Still Having Issues?

If you're still getting path errors, the improved code will now:
1. Try to find the file in common locations
2. Show clearer error messages with both the original and resolved paths
3. Check the backend directory automatically

Check the error message - it will now show both paths to help you debug.

