#!/bin/bash

echo "Pushing code to GitHub..."

# Initialize git if needed
if [ ! -d .git ]; then
    echo "Initializing git repository..."
    git init
fi

# Add all files
echo "Adding files..."
git add .

# Check if there are changes to commit
if git diff --cached --quiet; then
    echo "No changes to commit."
else
    echo "Committing changes..."
    git commit -m "Initial commit: AppDirect India AI Workshop event registration system

- React + TypeScript frontend with Vite
- Golang backend with Firebase Firestore
- Event registration system with admin panel
- Speakers and sessions management
- Analytics dashboard with pie charts
- Modern responsive UI with animations"
fi

# Set remote
echo "Setting remote repository..."
git remote remove origin 2>/dev/null || true
git remote add origin https://github.com/paraspatil11/India-AI-Workshop.git

# Set branch to main
git branch -M main 2>/dev/null || true

# Push to GitHub
echo "Pushing to GitHub..."
echo ""
echo "NOTE: You may be prompted for GitHub credentials."
echo "Use your GitHub username and a Personal Access Token (not password)."
echo ""
git push -u origin main

if [ $? -eq 0 ]; then
    echo ""
    echo "SUCCESS! Code pushed to GitHub."
    echo "Repository: https://github.com/paraspatil11/India-AI-Workshop"
else
    echo ""
    echo "ERROR: Push failed. Please check the error messages above."
    echo ""
    echo "Common issues:"
    echo "- Authentication: Use Personal Access Token instead of password"
    echo "- Create token at: https://github.com/settings/tokens"
fi

