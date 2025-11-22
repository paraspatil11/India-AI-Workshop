# Run App Locally - Step by Step Guide

## Prerequisites Check

Before starting, make sure you have:
- ✅ Go installed (check with: `go version`)
- ✅ Node.js 18+ installed (check with: `node --version`)
- ✅ npm installed (check with: `npm --version`)
- ✅ Firebase project with Firestore enabled
- ✅ Firebase service account key JSON file

## Step 1: Install Backend Dependencies

Open a terminal/command prompt in the project root and run:

```bash
cd backend
go mod download
```

This will download all Go dependencies. Wait for it to complete.

## Step 2: Configure Backend Environment

1. Copy the template file:
   - Copy `backend/.env.template` to `backend/.env`
   - Or create a new file `backend/.env` manually

2. Edit `backend/.env` with your Firebase details:
   ```env
   PORT=8080
   FRONTEND_URL=http://localhost:5173
   FIREBASE_PROJECT_ID=your-actual-project-id
   FIREBASE_SERVICE_ACCOUNT_PATH=./service-account-key.json
   ADMIN_PASSWORD=your-secure-password
   ATTENDEES_SUBCOLLECTION_ID=attendees
   JWT_SECRET=some-random-secret-key
   ```

3. Place your Firebase service account key JSON file in the `backend` directory
   - Name it: `service-account-key.json`
   - Or update `FIREBASE_SERVICE_ACCOUNT_PATH` to point to your file location

## Step 3: Start Backend Server

In the same terminal (still in `backend` directory), run:

```bash
go run main.go
```

**You should see:**
```
Server starting on port 8080
```

✅ **Keep this terminal open!** The backend must keep running.

## Step 4: Install Frontend Dependencies (New Terminal)

Open a **NEW** terminal/command prompt window:

```bash
cd frontend
npm install
```

This will take 2-5 minutes to download all npm packages. Wait for it to complete.

**You should see:**
```
added XXX packages, and audited XXX packages in XXs
```

## Step 5: Start Frontend Server

Still in the frontend directory (from Step 4), run:

```bash
npm run dev
```

**You should see:**
```
  VITE v5.x.x  ready in XXX ms

  ➜  Local:   http://localhost:5173/
  ➜  Network: use --host to expose
```

✅ **Keep this terminal open too!** The frontend must keep running.

## Step 6: Open in Browser

1. Open your web browser
2. Navigate to: **http://localhost:5173**
3. You should see the AppDirect India AI Workshop homepage! 🎉

## Step 7: Test the App

### Test Registration:
1. Scroll down to the Registration Form section
2. Fill in Name, Email, and Designation
3. Click "Register"
4. You should see a success popup!

### Test Admin Panel:
1. Scroll to the footer
2. Click "Admin Login"
3. Enter the password you set in `ADMIN_PASSWORD`
4. You should see the admin dashboard!

## Troubleshooting

### Backend Issues:

**Error: "Failed to load configuration"**
- Make sure `.env` file exists in `backend` directory
- Check all required variables are set

**Error: "Failed to initialize Firebase"**
- Verify `FIREBASE_PROJECT_ID` is correct
- Check that service account key file path is correct
- Ensure the JSON file is valid

**Error: "Port 8080 already in use"**
- Change `PORT=8081` in `.env` file
- Or stop the process using port 8080

### Frontend Issues:

**Error: "npm: command not found"**
- Install Node.js from https://nodejs.org/

**Error: "Cannot find module"**
- Run `npm install` again in frontend directory
- Delete `node_modules` and `package-lock.json`, then run `npm install`

**Error: "Port 5173 already in use"**
- Kill the process using port 5173
- Or Vite will automatically try the next available port

**API calls failing:**
- Make sure backend is running on port 8080
- Check browser console (F12) for errors
- Verify CORS settings in backend

### Both Services Running:

Make sure you have **TWO terminals open**:
- Terminal 1: Backend running (`go run main.go`)
- Terminal 2: Frontend running (`npm run dev`)

## Using the Startup Scripts (Windows)

1. Double-click `run-backend.bat` to start backend
2. Double-click `run-frontend.bat` to start frontend

Make sure `.env` is configured before running backend!

## Next Steps

Once everything is running:
1. ✅ Test user registration
2. ✅ Login to admin panel
3. ✅ Add some test speakers
4. ✅ Create sessions
5. ✅ View analytics

## Need More Help?

- See `QUICKSTART.md` for detailed setup
- See `README.md` for full documentation
- Check Firebase Console for Firestore data

Happy coding! 🚀

