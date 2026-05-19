#!/usr/bin/env python3
"""
Update all Gate.io scripts with API credentials
"""

import os
import re
from pathlib import Path

# API Credentials
API_KEY = "a925edf19f684946726f91625d33d123"
API_SECRET = "b18dcc2cee347aaf1e28407de1a3e8638e6597c3b311cd59cb7d3573bfb3fc05"

# Files to update
FILES_TO_UPDATE = [
    "beast.py",
    "enhanced_gate_bot.py",
    "gate.spread.py",
    "gatefutures.py",
    "gateio_llm_trader.py",
    "gatenew.py",
    "gatenewclaude_fixed.py",
    "gatesomething.py",
    "local_ollama_trader.py",
    "microgategodborbit.py",
    "simple_gateio_bot.py",
]

def update_file(filepath):
    """Update a single file with API credentials"""
    try:
        with open(filepath, 'r', encoding='utf-8') as f:
            content = f.read()
        
        original_content = content
        
        # Pattern to match GATE_API_KEY lines with getenv
        key_pattern = r'GATE_API_KEY\s*=\s*os\.getenv\([^)]+\)'
        content = re.sub(key_pattern, f'GATE_API_KEY = os.getenv("GATE_API_KEY", "{API_KEY}")', content)
        
        # Pattern to match GATE_API_SECRET lines with getenv  
        secret_pattern = r'GATE_API_SECRET\s*=\s*os\.getenv\([^)]+\)'
        content = re.sub(secret_pattern, f'GATE_API_SECRET = os.getenv("GATE_API_SECRET", "{API_SECRET}")', content)
        
        if content != original_content:
            with open(filepath, 'w', encoding='utf-8') as f:
                f.write(content)
            print(f"✅ Updated: {filepath}")
            return True
        else:
            print(f"⏭️  No changes: {filepath}")
            return False
            
    except Exception as e:
        print(f"❌ Error updating {filepath}: {e}")
        return False

def main():
    print("🔧 Updating Gate.io API Keys in all scripts...\n")
    
    downloads_dir = Path("/Users/alep/Downloads")
    updated_count = 0
    
    for filename in FILES_TO_UPDATE:
        filepath = downloads_dir / filename
        if filepath.exists():
            if update_file(filepath):
                updated_count += 1
        else:
            print(f"⚠️  File not found: {filename}")
    
    print(f"\n✅ Updated {updated_count} files successfully")

if __name__ == "__main__":
    main()
