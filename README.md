# AppDirect India AI Workshop - Event Registration System

A production-ready React SPA with Golang backend and Firestore database for managing event registrations, speakers, and sessions.

## Features

### Frontend (React + TypeScript)
- **Hero Section**: Eye-catching landing page with smooth animations and CTA buttons
- **Sessions & Speakers**: Dynamic grid layout displaying sessions with associated speakers
- **Registration Form**: 
  - Live attendee count (updates every 5 seconds)
  - Form validation for name, email, and designation
  - Success popup notification
- **Location Section**: Event details with embedded Google Maps
- **Admin Panel** (Password Protected):
  - Attendee management (view, delete)
  - Speaker management (CRUD operations)
  - Session management (CRUD operations)
  - Analytics dashboard with pie chart showing designation breakdown

### Backend (Golang)
- RESTful API with comprehensive endpoints
- Firebase Firestore integration
- Admin authentication middleware
- CORS support
- Environment-based configuration

## Technology Stack

### Frontend
- React 18 with TypeScript
- Vite (build tool)
- Tailwind CSS (styling)
- Framer Motion (animations)
- Recharts (data visualization)
- React Router (navigation)
- Axios (HTTP client)

### Backend
- Go 1.21+
- Gorilla Mux (routing)
- Firebase Admin SDK (Firestore)
- Environment variable configuration

### Database
- Google Cloud Firestore
- Service account authentication

## Prerequisites

- Node.js 18+ and npm
- Go 1.21+
- Firebase project with Firestore enabled
- Firebase service account JSON key

## Setup Instructions

### 1. Clone the Repository

```bash
git clone <repository-url>
cd India-AI-Workshop
```

### 2. Backend Setup

#### Install Dependencies

```bash
cd backend
go mod download
```

#### Configure Environment Variables

Create a `.env` file in the `backend` directory (or set environment variables):

```bash
PORT=8080
FRONTEND_URL=http://localhost:5173
FIREBASE_PROJECT_ID=your-project-id
FIREBASE_SERVICE_ACCOUNT_PATH=./path/to/service-account-key.json
# OR use JSON string directly (for Docker/K8s)
# FIREBASE_CREDENTIALS_JSON={"type":"service_account",...}
ADMIN_PASSWORD=your-secure-password
ATTENDEES_SUBCOLLECTION_ID=attendees
JWT_SECRET=your-jwt-secret-key
```

**Important Environment Variables:**
- `FIREBASE_PROJECT_ID`: Your Firebase project ID
- `FIREBASE_SERVICE_ACCOUNT_PATH` or `FIREBASE_CREDENTIALS_JSON`: Path to service account key OR JSON string
- `ADMIN_PASSWORD`: Password for admin panel access
- `ATTENDEES_SUBCOLLECTION_ID`: Firestore subcollection identifier for attendees

#### Get Firebase Service Account Key

1. Go to [Firebase Console](https://console.firebase.google.com/)
2. Select your project
3. Go to Project Settings > Service Accounts
4. Click "Generate New Private Key"
5. Save the JSON file securely
6. Set the path in `FIREBASE_SERVICE_ACCOUNT_PATH` or paste the JSON content in `FIREBASE_CREDENTIALS_JSON`

#### Run Backend

```bash
go run main.go
```

The server will start on `http://localhost:8080`

### 3. Frontend Setup

#### Install Dependencies

```bash
cd frontend
npm install
```

#### Configure Environment Variables

Create a `.env` file in the `frontend` directory:

```bash
VITE_API_URL=http://localhost:8080
```

#### Run Frontend

```bash
npm run dev
```

The frontend will start on `http://localhost:5173`

### 4. Firebase Firestore Setup

#### Create Collections

The application expects the following Firestore structure:

```
workshop-event/
├── attendees/          # Subcollection (ID from ATTENDEES_SUBCOLLECTION_ID env var)
│   ├── {attendeeId}/
│   │   ├── name: string
│   │   ├── email: string
│   │   ├── designation: string
│   │   └── registeredAt: timestamp
├── speakers/           # Collection
│   ├── {speakerId}/
│   │   ├── name: string
│   │   ├── bio: string
│   │   ├── photoUrl: string
│   │   └── sessionIds: []string
└── sessions/           # Collection
    ├── {sessionId}/
    │   ├── title: string
    │   ├── description: string
    │   ├── time: string
    │   └── speakerIds: []string
```

**Note**: The collections will be created automatically when you add data through the admin panel.

#### Firestore Security Rules (Recommended)

For production, set up Firestore security rules:

```javascript
rules_version = '2';
service cloud.firestore {
  match /databases/{database}/documents {
    // Attendees - read/write for authenticated admin
    match /attendees/{document=**} {
      allow read: if request.auth != null;
      allow write: if request.auth != null;
    }
    
    // Public read for speakers and sessions
    match /speakers/{document} {
      allow read: if true;
      allow write: if request.auth != null;
    }
    
    match /sessions/{document} {
      allow read: if true;
      allow write: if request.auth != null;
    }
  }
}
```

## Docker Setup

### Using Docker Compose

```bash
# Build and run all services
docker-compose up --build

# Run in detached mode
docker-compose up -d

# Stop services
docker-compose down
```

**Important**: Set all environment variables in your shell or create a `.env` file at the root level before running docker-compose.

### Individual Docker Images

#### Backend

```bash
cd backend
docker build -t appdirect-backend .
docker run -p 8080:8080 \
  -e PORT=8080 \
  -e FIREBASE_PROJECT_ID=your-project-id \
  -e FIREBASE_CREDENTIALS_JSON='{"type":"service_account",...}' \
  -e ADMIN_PASSWORD=your-password \
  appdirect-backend
```

#### Frontend

```bash
cd frontend
docker build -t appdirect-frontend .
docker run -p 80:80 \
  -e VITE_API_URL=http://localhost:8080 \
  appdirect-frontend
```

## API Documentation

### Public Endpoints

#### Register Attendee
```
POST /api/attendees
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john.doe@example.com",
  "designation": "Software Engineer"
}
```

#### Get Attendee Count
```
GET /api/attendees/count
Response: { "message": "...", "data": { "count": 42 } }
```

#### Get Speakers
```
GET /api/speakers
Response: { "message": "...", "data": [...] }
```

#### Get Sessions
```
GET /api/sessions
Response: { "message": "...", "data": [...] }
```

### Admin Endpoints (Requires Authorization Header)

All admin endpoints require the `Authorization` header:
```
Authorization: Bearer <ADMIN_PASSWORD>
```

#### Admin Authentication
```
POST /api/admin/auth
Content-Type: application/json

{
  "password": "your-admin-password"
}
Response: { "message": "...", "data": { "token": "..." } }
```

#### Get All Attendees
```
GET /api/attendees
Authorization: Bearer <token>
```

#### Delete Attendee
```
DELETE /api/attendees?id=<attendee-id>
Authorization: Bearer <token>
```

#### Get Attendee Stats
```
GET /api/attendees/stats
Authorization: Bearer <token>
Response: { "message": "...", "data": [{ "designation": "...", "count": 10 }] }
```

#### Create Speaker
```
POST /api/speakers
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Jane Smith",
  "bio": "Expert in AI and ML",
  "photoUrl": "https://example.com/photo.jpg",
  "sessionIds": []
}
```

#### Update Speaker
```
PUT /api/speakers?id=<speaker-id>
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Jane Smith",
  "bio": "Updated bio",
  "photoUrl": "https://example.com/photo.jpg",
  "sessionIds": ["session-id-1"]
}
```

#### Delete Speaker
```
DELETE /api/speakers?id=<speaker-id>
Authorization: Bearer <token>
```

#### Create Session
```
POST /api/sessions
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Introduction to AI",
  "description": "Learn the basics of AI",
  "time": "10:00 AM - 11:30 AM",
  "speakerIds": ["speaker-id-1"]
}
```

#### Update Session
```
PUT /api/sessions?id=<session-id>
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Advanced AI",
  "description": "Deep dive into AI",
  "time": "2:00 PM - 3:30 PM",
  "speakerIds": ["speaker-id-1", "speaker-id-2"]
}
```

#### Delete Session
```
DELETE /api/sessions?id=<session-id>
Authorization: Bearer <token>
```

## Project Structure

```
India-AI-Workshop/
├── backend/
│   ├── api/              # API handlers
│   │   ├── middleware.go
│   │   ├── attendee_handler.go
│   │   ├── speaker_handler.go
│   │   ├── session_handler.go
│   │   └── admin_handler.go
│   ├── config/           # Configuration
│   │   └── config.go
│   ├── models/           # Data models
│   │   └── models.go
│   ├── services/         # Business logic
│   │   ├── firebase.go
│   │   ├── attendee_service.go
│   │   ├── speaker_service.go
│   │   └── session_service.go
│   ├── main.go
│   ├── go.mod
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── components/   # React components
│   │   │   ├── Hero.tsx
│   │   │   ├── SessionsSpeakers.tsx
│   │   │   ├── RegistrationForm.tsx
│   │   │   ├── Location.tsx
│   │   │   ├── Footer.tsx
│   │   │   └── admin/    # Admin components
│   │   ├── pages/        # Page components
│   │   │   ├── Home.tsx
│   │   │   └── Admin.tsx
│   │   ├── services/     # API client
│   │   │   └── api.ts
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── package.json
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   └── Dockerfile
├── docker-compose.yml
├── .env.example
├── .gitignore
└── README.md
```

## Development

### Backend Development

```bash
cd backend
go run main.go
```

### Frontend Development

```bash
cd frontend
npm run dev
```

### Building for Production

#### Backend
```bash
cd backend
go build -o app main.go
```

#### Frontend
```bash
cd frontend
npm run build
```

The production build will be in `frontend/dist/`

## Security Considerations

1. **Never commit sensitive data**: `.env` files and Firebase credentials are in `.gitignore`
2. **Use strong admin passwords**: Set a strong `ADMIN_PASSWORD` environment variable
3. **Firestore security rules**: Configure appropriate security rules for production
4. **HTTPS in production**: Always use HTTPS in production environments
5. **CORS configuration**: Update `FRONTEND_URL` to match your production domain

## Troubleshooting

### Backend Issues

**Firebase connection fails:**
- Verify `FIREBASE_PROJECT_ID` is correct
- Check service account key path or JSON is valid
- Ensure Firestore API is enabled in Firebase Console

**Port already in use:**
- Change `PORT` environment variable
- Or stop the process using the port

### Frontend Issues

**API calls failing:**
- Verify `VITE_API_URL` points to correct backend URL
- Check CORS settings in backend
- Ensure backend is running

**Build errors:**
- Run `npm install` again
- Clear `node_modules` and reinstall
- Check Node.js version (requires 18+)

## License

This project is proprietary and confidential.

## Support

For issues or questions, please contact the development team.

