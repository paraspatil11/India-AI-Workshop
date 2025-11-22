# How to Run the App on Localhost

## Quick Start Instructions

### Step 1: Install Backend Dependencies

Open a terminal/command prompt and run:

```bash
cd backend
go mod download
```

### Step 2: Set Up Backend Environment

Create a file named `.env` in the `backend` directory with:

```env
PORT=8080
FRONTEND_URL=http://localhost:5173
FIREBASE_PROJECT_ID=your-project-id
FIREBASE_SERVICE_ACCOUNT_PATH=./service-account-key.json
ADMIN_PASSWORD=admin123
ATTENDEES_SUBCOLLECTION_ID=attendees
JWT_SECRET=your-secret-key-here
```

**IMPORTANT**: You need a Firebase service account key file. Get it from Firebase Console > Project Settings > Service Accounts > Generate New Private Key.

### Step 3: Start Backend Server

Keep the terminal in the backend directory and run:

```bash
go run main.go
```

You should see: "Server starting on port 8080"

### Step 4: Install Frontend Dependencies (New Terminal)

Open a **NEW** terminal/command prompt window and run:

```bash
cd frontend
npm install
```

This will take a few minutes to download all packages.

### Step 5: Start Frontend Server

Still in the frontend directory, run:

```bash
npm run dev
```

You should see: "Local: http://localhost:5173"

### Step 6: Open in Browser

Open your browser and navigate to: **http://localhost:5173**

You should see the AppDirect India AI Workshop homepage!

## Windows Users - Quick Scripts

I've created batch files you can double-click:

1. **run-backend.bat** - Starts the backend (make sure .env is set up first!)
2. **run-frontend.bat** - Starts the frontend

## Common Issues

**Backend won't start:**
- Make sure Go is installed: `go version`
- Check that `.env` file exists in backend directory
- Verify Firebase credentials are correct

**Frontend won't start:**
- Make sure Node.js is installed: `node --version`
- Run `npm install` in the frontend directory first
- Check that port 5173 is not already in use

**Can't connect to backend:**
- Make sure backend is running on port 8080
- Check the backend terminal for errors
- Verify `VITE_API_URL` in frontend if you changed it

## Need Help?

Check `QUICKSTART.md` for detailed troubleshooting or `README.md` for full documentation.

