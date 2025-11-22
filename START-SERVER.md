# Starting the Application

## Quick Start

### Backend (Terminal 1)

```bash
cd backend
go run main.go
```

You should see:
```
Server starting on port 8080
```

### Frontend (Terminal 2)

```bash
cd frontend
npm install  # Only needed first time
npm run dev
```

You should see:
```
VITE v5.x.x  ready in XXX ms
➜  Local:   http://localhost:5173/
```

### Access the App

Open your browser and go to: **http://localhost:5173**

## Common Issues & Fixes

### Backend Issues

**Error: "Failed to load configuration"**
- ✅ Check that `.env` file exists in `backend` directory
- ✅ Verify all required variables are set:
  - `FIREBASE_PROJECT_ID`
  - `FIREBASE_SERVICE_ACCOUNT_PATH` (or `FIREBASE_CREDENTIALS_JSON`)
  - `ADMIN_PASSWORD`
  - `ATTENDEES_SUBCOLLECTION_ID`

**Error: "firebase credentials file not found"**
- ✅ Check the path in `FIREBASE_SERVICE_ACCOUNT_PATH` is correct
- ✅ Make sure the file exists at that path
- ✅ Use relative path like: `./service-account-key.json` (if file is in backend directory)

**Error: "Failed to initialize Firebase"**
- ✅ Verify your Firebase project ID is correct
- ✅ Check that Firestore is enabled in Firebase Console
- ✅ Ensure the service account key JSON is valid
- ✅ Verify the service account has Firestore permissions

### Frontend Issues

**Error: "Cannot find module"**
- ✅ Run `npm install` in the `frontend` directory
- ✅ Delete `node_modules` folder and run `npm install` again

**Error: "Port 5173 already in use"**
- ✅ Vite will automatically use the next available port
- ✅ Or kill the process using port 5173

**API calls failing (404 or CORS errors)**
- ✅ Make sure backend is running on port 8080
- ✅ Check backend terminal for errors
- ✅ Verify `FRONTEND_URL` in backend `.env` matches frontend URL

## Verification

1. **Backend Health Check**: Open `http://localhost:8080/health` - should return "OK"
2. **Frontend**: Open `http://localhost:5173` - should show homepage
3. **Test Registration**: Try registering a new attendee
4. **Test Admin**: Click "Admin Login" in footer, use your admin password

## Next Steps

Once everything is running:
1. ✅ Add some test speakers via admin panel
2. ✅ Create sessions and link them to speakers
3. ✅ Test the registration form
4. ✅ View analytics in admin dashboard

## Troubleshooting Commands

**Check if backend is running:**
```bash
curl http://localhost:8080/health
```

**Check if ports are in use:**
- Windows: `netstat -ano | findstr :8080`
- Linux/Mac: `lsof -i :8080`

**Kill process on port (Windows):**
```bash
netstat -ano | findstr :8080
taskkill /PID <PID> /F
```

## Support

If you encounter issues not listed here:
1. Check the backend terminal for error messages
2. Check browser console (F12) for frontend errors
3. Verify your `.env` file configuration
4. Review Firebase Console to ensure Firestore is enabled

