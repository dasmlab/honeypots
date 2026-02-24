#!/bin/bash
set -euo pipefail

# Prepare initial release commit and tag
# Run this script to stage, commit, and tag the initial release

echo "🍯 Preparing DASM Honeypot v0.1.0 Release"
echo "=========================================="
echo ""

# Check if we're in a git repo
if ! git rev-parse --git-dir > /dev/null 2>&1; then
    echo "❌ Not a git repository. Initializing..."
    git init
    git branch -M main
fi

# Add all files
echo "📦 Staging all files..."
git add .

# Show what will be committed
echo ""
echo "📋 Files to be committed:"
git status --short

echo ""
read -p "Continue with commit? (y/n) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "❌ Aborted."
    exit 1
fi

# Commit
echo ""
echo "💾 Committing..."
git commit -F COMMIT_MESSAGE.txt

# Tag
echo ""
echo "🏷️  Creating tag v0.1.0..."
git tag -a v0.1.0 -m "🍯 Initial Release: DASM Honeypot v0.1.0

The Endless SQL Injection Trap - A self-mutating honeypot that creates
an endless hole for attackers. Built with Go 1.26.

Features:
- Top 10 SQL injection pattern detection
- Self-mutating responses
- Progressive disclosure
- Comprehensive logging
- Docker containerization"

echo ""
echo "✅ Release prepared!"
echo ""
echo "📤 To push to remote:"
echo "   git remote add origin <your-repo-url>"
echo "   git push -u origin main"
echo "   git push origin v0.1.0"
echo ""
echo "Or if remote already exists:"
echo "   git push -u origin main --tags"
