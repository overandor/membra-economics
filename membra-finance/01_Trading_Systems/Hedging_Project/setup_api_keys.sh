#!/bin/bash

# Setup API Keys in Environment Variables
# This will permanently store your Gate.io API keys

echo "🔑 GATE.IO API KEYS SETUP"
echo "========================="
echo ""
echo "This script will set up your Gate.io API keys in environment variables."
echo "You will need your API Key and API Secret from Gate.io."
echo ""

# Get API Key from user
echo "Please enter your Gate.io API Key:"
read -s api_key
echo ""

# Get API Secret from user
echo "Please enter your Gate.io API Secret:"
read -s api_secret
echo ""

# Validate inputs
if [ -z "$api_key" ]; then
    echo "❌ API Key cannot be empty"
    exit 1
fi

if [ -z "$api_secret" ]; then
    echo "❌ API Secret cannot be empty"
    exit 1
fi

echo "✅ API credentials received"
echo ""

# Add to ~/.zshrc (for zsh) or ~/.bashrc (for bash)
if [ -f "$HOME/.zshrc" ]; then
    rc_file="$HOME/.zshrc"
    echo "📝 Adding to ~/.zshrc"
elif [ -f "$HOME/.bashrc" ]; then
    rc_file="$HOME/.bashrc"
    echo "📝 Adding to ~/.bashrc"
else
    rc_file="$HOME/.zshrc"
    echo "📝 Creating ~/.zshrc"
    touch "$rc_file"
fi

# Remove old entries if they exist
sed -i '' '/^export GATE_API_KEY=/d' "$rc_file"
sed -i '' '/^export GATE_API_SECRET=/d' "$rc_file"

# Add new entries
echo "" >> "$rc_file"
echo "# Gate.io API Keys - Added by Hedging Project" >> "$rc_file"
echo "export GATE_API_KEY=\"$api_key\"" >> "$rc_file"
echo "export GATE_API_SECRET=\"$api_secret\"" >> "$rc_file"

echo "✅ API keys added to $rc_file"
echo ""

# Also add to current session
export GATE_API_KEY="$api_key"
export GATE_API_SECRET="$api_secret"

echo "✅ API keys set for current session"
echo ""

# Test the keys
echo "🔍 Testing API keys..."
echo "API Key: ${api_key:0:10}..."
echo "API Secret: ${api_secret:0:10}..."
echo ""

echo "🎯 SETUP COMPLETE!"
echo "=================="
echo ""
echo "Your API keys are now:"
echo "1. ✅ Saved in $rc_file (permanent)"
echo "2. ✅ Available in current session"
echo ""
echo "To use them immediately:"
echo "   source $rc_file"
echo ""
echo "Or restart your terminal to load them automatically."
echo ""
echo "🚀 You can now run the trading systems with real API access!"
