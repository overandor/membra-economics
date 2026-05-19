#!/usr/bin/env python3
"""
Test Gate.io API credentials and different signing methods
"""

import os
import time
import hashlib
import hmac
import requests
import json

GATE_API_KEY = os.getenv("GATE_API_KEY", "")
GATE_API_SECRET = os.getenv("GATE_API_SECRET", "")

def test_different_endpoints():
    print(f"🔍 Testing API credentials...")
    print(f"API Key: {GATE_API_KEY}")
    print(f"Secret length: {len(GATE_API_SECRET)}")
    
    if not GATE_API_KEY or not GATE_API_SECRET:
        print("❌ Missing API credentials")
        return
    
    # Test with different timestamp formats
    ts = str(int(time.time()))
    
    # Test endpoints that might work
    endpoints = [
        "/futures/usdt/accounts",
        "/futures/usdt/positions", 
        "/spot/accounts",
        "/wallet/spot"
    ]
    
    for endpoint in endpoints:
        print(f"\n🧪 Testing {endpoint}...")
        
        method = "GET"
        path = endpoint
        query_string = ""
        payload = ""
        
        # Try different signature methods
        # Method 1: Standard Gate.io v4
        payload_hash = hashlib.sha512(payload.encode('utf-8')).hexdigest()
        sign_str = f"{method.upper()}\n{path}\n{query_string}\n{payload_hash}\n{ts}"
        sign = hmac.new(
            GATE_API_SECRET.encode("utf-8"),
            sign_str.encode("utf-8"),
            digestmod=hashlib.sha512,
        ).hexdigest()
        
        headers = {
            "Accept": "application/json",
            "Content-Type": "application/json",
            "KEY": GATE_API_KEY,
            "Timestamp": ts,
            "SIGN": sign,
        }
        
        url = f"https://api.gateio.ws/api/v4{endpoint}"
        
        try:
            response = requests.get(url, headers=headers, timeout=10)
            print(f"  Status: {response.status_code}")
            if response.status_code == 200:
                print(f"  ✅ SUCCESS! Response: {response.text[:100]}")
            else:
                print(f"  ❌ Failed: {response.text}")
        except Exception as e:
            print(f"  ❌ Error: {e}")
    
    # Test if these might be testnet credentials
    print(f"\n🧪 Testing testnet endpoint...")
    try:
        testnet_url = "https://fx-api-testnet.gateio.ws/api/v4/futures/usdt/accounts"
        response = requests.get(testnet_url, headers=headers, timeout=10)
        print(f"  Testnet Status: {response.status_code}")
        print(f"  Testnet Response: {response.text[:200]}")
    except Exception as e:
        print(f"  Testnet Error: {e}")

if __name__ == "__main__":
    test_different_endpoints()
