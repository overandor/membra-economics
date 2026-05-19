#!/usr/bin/env python3
"""
Verify API Keys and Permissions
"""

import os
import requests
import hmac
import hashlib
import time
import json

# Your API keys
API_KEY = "57897b69c76df6aa01a1a25b8d9c6bc8"
API_SECRET = "ed43f2696c3767685e8470c4ba98ea0f7ea85e9adeb9c3d098182889756d79d9"

print("🔍 VERIFYING API KEYS AND PERMISSIONS")
print("=" * 50)

def test_signature_variations():
    """Test different signature variations"""
    
    base_url = "https://api.gateio.ws/api/v4"
    endpoint = "/spot/accounts"
    
    variations = [
        ("Standard format", lambda ts, payload: f"GET\n{endpoint}\n\n{hashlib.sha512(payload.encode()).hexdigest()}\n{ts}"),
        ("With query string", lambda ts, payload: f"GET\n{endpoint}\n{hashlib.sha512(payload.encode()).hexdigest()}\n{ts}"),
        ("Lowercase method", lambda ts, payload: f"get\n{endpoint}\n\n{hashlib.sha512(payload.encode()).hexdigest()}\n{ts}"),
        ("No query string", lambda ts, payload: f"GET\n{endpoint}\n{hashlib.sha512(payload.encode()).hexdigest()}\n{ts}"),
        ("Different order", lambda ts, payload: f"{ts}\nGET\n{endpoint}\n{hashlib.sha512(payload.encode()).hexdigest()}"),
    ]
    
    for name, sign_func in variations:
        print(f"\n🧪 Testing: {name}")
        
        timestamp = str(int(time.time()))
        payload = ""
        
        try:
            sign_str = sign_func(timestamp, payload)
            signature = hmac.new(API_SECRET.encode(), sign_str.encode(), hashlib.sha512).hexdigest()
            
            headers = {
                "Accept": "application/json",
                "Content-Type": "application/json",
                "KEY": API_KEY,
                "Timestamp": timestamp,
                "SIGN": signature
            }
            
            response = requests.get(f"{base_url}{endpoint}", headers=headers, timeout=10)
            
            print(f"   Status: {response.status_code}")
            
            if response.status_code == 200:
                print(f"   ✅ SUCCESS! This format works!")
                return True
            elif "INVALID_SIGNATURE" not in response.text:
                print(f"   ⚠️  Different error: {response.text[:100]}")
            
        except Exception as e:
            print(f"   ❌ Exception: {e}")
    
    return False

def check_api_key_info():
    """Check API key information"""
    print(f"\n🔑 API KEY INFORMATION")
    print("-" * 30)
    print(f"Key: {API_KEY}")
    print(f"Length: {len(API_KEY)} characters")
    print(f"Starts with: {API_KEY[:8]}")
    print(f"Secret Length: {len(API_SECRET)} characters")
    print(f"Secret Starts with: {API_SECRET[:8]}")

def test_different_endpoints():
    """Test different endpoints"""
    print(f"\n🌐 TESTING DIFFERENT ENDPOINTS")
    print("-" * 35)
    
    base_url = "https://api.gateio.ws/api/v4"
    
    endpoints = [
        ("/spot/accounts", "Spot Accounts"),
        ("/futures/usdt/accounts", "Futures Accounts"),
        ("/wallet/deposits", "Wallet Deposits"),
        ("/spot/withdrawals", "Spot Withdrawals"),
    ]
    
    for endpoint, name in endpoints:
        print(f"\n📡 Testing {name}: {endpoint}")
        
        timestamp = str(int(time.time()))
        payload = ""
        payload_hash = hashlib.sha512(payload.encode()).hexdigest()
        
        # Standard format
        sign_str = f"GET\n{endpoint}\n\n{payload_hash}\n{timestamp}"
        signature = hmac.new(API_SECRET.encode(), sign_str.encode(), hashlib.sha512).hexdigest()
        
        headers = {
            "Accept": "application/json",
            "Content-Type": "application/json",
            "KEY": API_KEY,
            "Timestamp": timestamp,
            "SIGN": signature
        }
        
        try:
            response = requests.get(f"{base_url}{endpoint}", headers=headers, timeout=10)
            
            print(f"   Status: {response.status_code}")
            
            if response.status_code == 200:
                print(f"   ✅ {name} works!")
                return True
            else:
                error_text = response.text
                if "FORBIDDEN" in error_text:
                    print(f"   🔒 IP not whitelisted")
                elif "INVALID_SIGNATURE" in error_text:
                    print(f"   🔑 Signature issue")
                elif "NOT_FOUND" in error_text:
                    print(f"   ❓ Endpoint not found")
                else:
                    print(f"   ❌ Other: {error_text[:50]}")
            
        except Exception as e:
            print(f"   ❌ Exception: {e}")
    
    return False

def main():
    """Main verification"""
    
    # Check API key info
    check_api_key_info()
    
    # Test signature variations
    if test_signature_variations():
        print(f"\n✅ Found working signature format!")
    else:
        print(f"\n❌ No signature format worked")
    
    # Test different endpoints
    if test_different_endpoints():
        print(f"\n✅ Found working endpoint!")
    else:
        print(f"\n❌ No endpoint worked")
    
    print(f"\n💡 RECOMMENDATIONS:")
    print(f"1. Check API key permissions on Gate.io")
    print(f"2. Ensure 'Spot Trading' is enabled")
    print(f"3. Verify IP whitelist includes your current IP")
    print(f"4. Check if API key is active/not expired")
    print(f"5. Try generating new API keys")

if __name__ == "__main__":
    main()
