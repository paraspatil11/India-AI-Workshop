# Push Code to GitHub

Follow these steps to push the code to the GitHub repository.

## Steps to Push

### 1. Initialize Git Repository (if not already initialized)

```bash
git init
```

### 2. Add All Files

```bash
git add .
```

This will add all files except those in `.gitignore` (which excludes `.env` files and service account keys).

### 3. Create Initial Commit

```bash
git commit -m "Initial commit: AppDirect India AI Workshop event registration system"
```

### 4. Add Remote Repository

```bash
git remote add origin https://github.com/paraspatil11/India-AI-Workshop.git
```

If the remote already exists, update it:
```bash
git remote set-url origin https://github.com/paraspatil11/India-AI-Workshop.git
```

### 5. Push to GitHub

```bash
git branch -M main
git push -u origin main
```

## Complete Command Sequence

Run these commands in order:

```bash
# Initialize git (if needed)
git init

# Add all files
git add .

# Commit
git commit -m "Initial commit: AppDirect India AI Workshop event registration system

- React + TypeScript frontend with Vite
- Golang backend with Firebase Firestore
- Event registration system with admin panel
- Speakers and sessions management
- Analytics dashboard with pie charts
- Modern responsive UI with animations"

# Add remote (or update if exists)
git remote remove origin 2>/dev/null || true
git remote add origin https://github.com/paraspatil11/India-AI-Workshop.git

# Push to GitHub
git branch -M main
git push -u origin main
```

## Important Notes

1. **Sensitive Files**: The `.gitignore` file is already configured to exclude:
   - `.env` files (containing secrets)
   - Service account JSON files
   - `node_modules/`
   - Build outputs

2. **First Time Push**: If this is your first push and you haven't authenticated with GitHub, you may need to:
   - Use GitHub Personal Access Token instead of password
   - Or set up SSH keys

3. **Authentication**: If prompted for credentials:
   - Username: your GitHub username
   - Password: Use a Personal Access Token (not your GitHub password)
   - Create token at: https://github.com/settings/tokens

## Verify Files Being Committed

Before committing, check what will be committed:

```bash
git status
```

Make sure `.env` files and service account keys are NOT listed!

## After Pushing

Your code will be available at:
https://github.com/paraspatil11/India-AI-Workshop

## Troubleshooting

**Error: "remote origin already exists"**
```bash
git remote remove origin
git remote add origin https://github.com/paraspatil11/India-AI-Workshop.git
```

**Error: Authentication failed**
- Use Personal Access Token instead of password
- Or set up SSH keys for GitHub

**Error: "fatal: not a git repository"**
```bash
git init
```

