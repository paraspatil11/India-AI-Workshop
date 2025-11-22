# Quick Start Guide

Follow these steps to run the AppDirect India AI Workshop application locally.

## Prerequisites

- **Go 1.21+** - [Download here](https://golang.org/dl/)
- **Node.js 18+** - [Download here](https://nodejs.org/)
- **npm** - Usually comes with Node.js
- **Firebase Project** with Firestore enabled
- **Firebase Service Account Key** - JSON file from Firebase Console

## Step 1: Backend Setup

### 1.1 Install Go Dependencies

```bash
cd backend
go mod download
```

### 1.2 Configure Environment Variables

Create a `.env` file in the `backend` directory with the following variables:

```env
PORT=8080
FRONTEND_URL=http://localhost:5173
FIREBASE_PROJECT_ID=your-project-id
FIREBASE_SERVICE_ACCOUNT_PATH=./path/to/service-account-key.json
ADMIN_PASSWORD=your-secure-password
ATTENDEES_SUBCOLLECTION_ID=attendees
JWT_SECRET=your-jwt-secret-key
```

**OR** if you want to use JSON string directly (for Docker/K8s):

```env
FIREBASE_CREDENTIALS_JSON={"type":"service_account","project_id":"..."}
```

### 1.3 Get Firebase Service Account Key

1. Go to [Firebase Console](https://console.firebase.google.com/)
2. Select your project
3. Navigate to: **Project Settings** > **Service Accounts**
4. Click **"Generate New Private Key"**
5. Save the JSON file securely
6. Update the path in your `.env` file

### 1.4 Run Backend

**On Linux/Mac:**
```bash
cd backend
go run main.go
```

**On Windows:**
```cmd
cd backend
go run main.go
```

**Or use the provided script:**
```bash
# Linux/Mac
./run-backend.sh

# Windows
run-backend.bat
```

The backend will start on `http://localhost:8080`

## Step 2: Frontend Setup

### 2.1 Install npm Dependencies

```bash
cd frontend
npm install
```

### 2.2 Configure Environment Variables

Create a `.env` file in the `frontend` directory:

```env
VITE_API_URL=http://localhost:8080
```

### 2.3 Run Frontend

**On Linux/Mac:**
```bash
cd frontend
npm run dev
```

**On Windows:**
```cmd
cd frontend
npm run dev
```

**Or use the provided script:**
```bash
# Linux/Mac
./run-frontend.sh

# Windows
run-frontend.bat
```

The frontend will start on `http://localhost:5173`

## Step 3: Access the Application

1. Open your browser and navigate to: `http://localhost:5173`
2. You should see the AppDirect India AI Workshop homepage
3. To access the admin panel:
   - Click "Admin Login" in the footer
   - Enter the password you set in `ADMIN_PASSWORD`

## Troubleshooting

### Backend Issues

**"Failed to load configuration"**
- Check that all required environment variables are set
- Verify the `.env` file exists in the `backend` directory

**"Failed to initialize Firebase"**
- Verify `FIREBASE_PROJECT_ID` is correct
- Check that the service account key file path is correct
- Ensure Firestore API is enabled in Firebase Console

**"Port already in use"**
- Change the `PORT` in your `.env` file
- Or stop the process using port 8080

### Frontend Issues

**"npm install fails"**
- Make sure Node.js 18+ is installed: `node --version`
- Try deleting `node_modules` and `package-lock.json` and run `npm install` again

**"API calls failing"**
- Verify backend is running on `http://localhost:8080`
- Check `VITE_API_URL` in frontend `.env` file
- Open browser DevTools Network tab to see error details

**"Module not found"**
- Run `npm install` again
- Clear Vite cache: `rm -rf node_modules/.vite` (Linux/Mac) or delete the folder manually (Windows)

## Running Both Services

### Option 1: Two Terminal Windows

Open two terminal windows:

**Terminal 1 (Backend):**
```bash
cd backend
go run main.go
```

**Terminal 2 (Frontend):**
```bash
cd frontend
npm run dev
```

### Option 2: Background Processes

**Linux/Mac:**
```bash
# Start backend in background
cd backend && go run main.go &

# Start frontend
cd frontend && npm run dev
```

**Windows (PowerShell):**
```powershell
# Start backend in background
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd backend; go run main.go"

# Start frontend in current window
cd frontend
npm run dev
```

## Verify Everything is Working

1. Backend health check: Open `http://localhost:8080/health` - should return "OK"
2. Frontend: Open `http://localhost:5173` - should show the homepage
3. Test registration: Try registering a new attendee
4. Test admin: Login with your admin password

## Next Steps

- Add some test speakers through the admin panel
- Create sessions and associate speakers
- Test the registration flow
- View analytics in the admin panel

## Need Help?

Refer to the main [README.md](README.md) for detailed documentation and API reference.

