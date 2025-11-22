# Run These Commands to Push to GitHub

Since the terminal is having issues, please run these commands manually in your terminal:

## Windows (Command Prompt or PowerShell)

### Option 1: Run the batch script (easiest)
```cmd
push-all.bat
```

### Option 2: Run commands manually

Open Command Prompt or PowerShell in the project directory and run:

```cmd
REM Step 1: Initialize git (if needed)
git init

REM Step 2: Set remote repository
git remote remove origin
git remote add origin https://github.com/paraspatil11/India-AI-Workshop.git

REM Step 3: Add all files
git add .

REM Step 4: Check status (verify .env and service-account.json are NOT listed!)
git status

REM Step 5: Commit
git commit -m "Initial commit: AppDirect India AI Workshop event registration system

- React + TypeScript frontend with Vite
- Golang backend with Firebase Firestore
- Event registration system with admin panel
- Speakers and sessions management
- Analytics dashboard with pie charts
- Modern responsive UI with animations"

REM Step 6: Push to GitHub
git branch -M main
git push -u origin main
```

## Linux/Mac (Bash)

```bash
# Step 1: Initialize git (if needed)
git init

# Step 2: Set remote repository
git remote remove origin 2>/dev/null || true
git remote add origin https://github.com/paraspatil11/India-AI-Workshop.git

# Step 3: Add all files
git add .

# Step 4: Check status (verify .env and service-account.json are NOT listed!)
git status

# Step 5: Commit
git commit -m "Initial commit: AppDirect India AI Workshop event registration system

- React + TypeScript frontend with Vite
- Golang backend with Firebase Firestore
- Event registration system with admin panel
- Speakers and sessions management
- Analytics dashboard with pie charts
- Modern responsive UI with animations"

# Step 6: Push to GitHub
git branch -M main
git push -u origin main
```

## Important Notes

### 1. Before Pushing - Verify Sensitive Files Are Excluded

After running `git add .`, check what will be committed:

```cmd
git status
```

**IMPORTANT:** Make sure these files are NOT listed:
- ❌ `.env`
- ❌ `backend/.env`
- ❌ `frontend/.env`
- ❌ `backend/service-account.json`
- ❌ Any `*-firebase-adminsdk-*.json` files

If any of these appear, DO NOT commit! Check your `.gitignore` file.

### 2. GitHub Authentication

When you run `git push`, you'll be prompted for credentials:

- **Username:** Your GitHub username (`paraspatil11`)
- **Password:** Use a **Personal Access Token** (NOT your GitHub password)

#### Create Personal Access Token:

1. Go to: https://github.com/settings/tokens
2. Click "Generate new token" → "Generate new token (classic)"
3. Name: `India-AI-Workshop` (or any name)
4. Expiration: Choose your preference (or "No expiration" for convenience)
5. Select scopes: Check ✅ **`repo`** (Full control of private repositories)
6. Click "Generate token" at the bottom
7. **COPY THE TOKEN IMMEDIATELY** (you won't see it again!)
8. Use this token as your password when pushing

### 3. After Pushing - Verify

Go to: https://github.com/paraspatil11/India-AI-Workshop

**Check that these files are NOT visible:**
- `.env` files
- `service-account.json`
- Any Firebase credentials

**If you see any sensitive files:**
1. Delete them immediately from GitHub
2. Regenerate/rotate any exposed secrets
3. Update your `.gitignore` if needed

## Troubleshooting

### "fatal: not a git repository"
Run: `git init` first

### "remote origin already exists"
Run: `git remote remove origin` then add again

### "Authentication failed"
- Make sure you're using Personal Access Token, not password
- Check that token has `repo` scope

### "Everything up-to-date"
You may have already committed. Check: `git log` to see commits

### Push fails with authentication error
- Create a new Personal Access Token
- Use the token as password
- Make sure token has `repo` permissions

## Success!

Once pushed, your code will be at:
**https://github.com/paraspatil11/India-AI-Workshop**

