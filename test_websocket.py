import asyncio
import websockets
import json

def main():
    token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3Njk5NTg2NDgsImlkZW50aXR5IjoicGFydGljaXBhbnQtMTc2OTkzMTQwMTA1MyIsImlzcyI6ImRldmtleSIsIm5hbWUiOiJwYXJ0aWNpcGFudC0xNzY5OTMxNDAxMDUzIiwibmJmIjoxNzY5OTM3MDQ4LCJzdWIiOiJwYXJ0aWNpcGFudC0xNzY5OTMxNDAxMDUzIiwidmlkZW8iOnsiY2FuUHVibGlzaCI6dHJ1ZSwiY2FuU3Vic2NyaWJlIjp0cnVlLCJyb29tIjoiZGVtby1yb29tIiwicm9vbUpvaW4iOnRydWV9fQ.BEjPJLT_ptnmrsHDYaEaNeTHlYKj_F-SWmSTfgXvEg4"
    
    uri = f"ws://127.0.0.1:7881/rtc?token={token}"
    
    try:
        async with websockets.connect(uri) as websocket:
            print("✅ Connected to LiveKit WebSocket server")
            
            # Send a test message
            test_message = {
                "type": "ping",
                "timestamp": 1234567890
            }
            await websocket.send(json.dumps(test_message))
            print("📤 Sent test message")
            
            # Receive response
            response = await websocket.recv()
            print(f"📥 Received response: {response}")
            
    except Exception as e:
        print(f"❌ Connection failed: {e}")
        print(f"🔍 Debug info: {e}")

if __name__ == "__main__":
    main()