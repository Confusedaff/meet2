#!/usr/bin/env python3
"""
LiveKit Integration Test Suite
Verifies all components are working correctly
"""

import subprocess
import requests
import json
import sys

class Colors:
    GREEN = '\033[0;32m'
    RED = '\033[0;31m'
    YELLOW = '\033[1;33m'
    NC = '\033[0m'

class IntegrationTester:
    def __init__(self):
        self.passed = 0
        self.failed = 0
        self.results = []

    def test_case(self, name):
        print(f"{Colors.YELLOW}Testing: {name}{Colors.NC}")

    def pass_test(self):
        print(f"{Colors.GREEN}✓ PASSED{Colors.NC}\n")
        self.passed += 1

    def fail_test(self, message):
        print(f"{Colors.RED}✗ FAILED: {message}{Colors.NC}\n")
        self.failed += 1
        self.results.append(f"FAILED: {message}")

    def run_command(self, cmd, capture_output=True):
        try:
            result = subprocess.run(cmd, shell=True, capture_output=capture_output, text=True)
            return result.returncode == 0, result.stdout + result.stderr
        except Exception as e:
            return False, str(e)

    def test_docker_services(self):
        self.test_case("Docker services are running")
        success, output = self.run_command(
            "docker-compose -f docker-compose.prod.yml ps"
        )
        
        if success and "livekit-token-service" in output and "healthy" in output:
            self.pass_test()
        else:
            self.fail_test("Token service not healthy")

    def test_health_endpoint(self):
        self.test_case("Token service health endpoint")
        try:
            response = requests.get("http://127.0.0.1:8080/health", timeout=5)
            if response.status_code == 200 and response.text == "OK":
                self.pass_test()
            else:
                self.fail_test(f"Unexpected response: {response.text}")
        except Exception as e:
            self.fail_test(f"Connection failed: {e}")

    def test_token_generation(self):
        self.test_case("Token generation endpoint")
        try:
            response = requests.post(
                "http://127.0.0.1:8080/api/token",
                json={"room": "test-room", "identity": "testuser"},
                headers={"Content-Type": "application/json"},
                timeout=5
            )
            
            if response.status_code == 200:
                data = response.json()
                if "token" in data and data["token"]:
                    token = data["token"]
                    print(f"Generated token: {token[:20]}...")
                    self.pass_test()
                else:
                    self.fail_test("No token in response")
            else:
                self.fail_test(f"Status {response.status_code}: {response.text}")
        except Exception as e:
            self.fail_test(f"Request failed: {e}")

    def test_livekit_server(self):
        self.test_case("LiveKit server running")
        success, output = self.run_command(
            "docker-compose -f docker-compose.prod.yml ps"
        )
        
        if success and "livekit-server" in output and "healthy" in output:
            self.pass_test()
        else:
            self.fail_test("LiveKit server not healthy")

    def test_redis_service(self):
        self.test_case("Redis service running")
        success, output = self.run_command(
            "docker-compose -f docker-compose.prod.yml ps"
        )
        
        if success and "livekit-redis" in output and "healthy" in output:
            self.pass_test()
        else:
            self.fail_test("Redis not healthy")

    def test_env_file(self):
        self.test_case("Environment configuration exists")
        try:
            with open("frontend/client-sdk-flutter/example/.env", "r") as f:
                content = f.read()
                if "BACKEND_URL" in content and "LIVEKIT_SERVER_URL" in content:
                    self.pass_test()
                else:
                    self.fail_test(".env file missing required variables")
        except FileNotFoundError:
            self.fail_test(".env file not found")

    def test_documentation(self):
        self.test_case("Documentation files exist")
        try:
            with open("TOKEN_GENERATION_GUIDE.md", "r"):
                pass
            with open("INTEGRATION_TEST_GUIDE.md", "r"):
                pass
            self.pass_test()
        except FileNotFoundError as e:
            self.fail_test(f"Documentation missing: {e}")

    def print_summary(self):
        print("=" * 41)
        print("Test Summary")
        print("=" * 41)
        print(f"Passed: {Colors.GREEN}{self.passed}{Colors.NC}")
        print(f"Failed: {Colors.RED}{self.failed}{Colors.NC}")
        print()

        if self.failed == 0:
            print(f"{Colors.GREEN}All tests passed! ✓{Colors.NC}\n")
            print("Next steps:")
            print("1. Read INTEGRATION_TEST_GUIDE.md for detailed testing instructions")
            print("2. Configure your platform-specific backend URL")
            print("3. Run the Flutter app with Auto-Generate Token enabled")
            print("4. Verify token generation and connection flow")
            return 0
        else:
            print(f"{Colors.RED}Some tests failed! ✗{Colors.NC}\n")
            print("Failed tests:")
            for result in self.results:
                print(f"  - {result}")
            print()
            print("Troubleshooting:")
            print("1. Ensure Docker Compose is running: docker-compose -f docker-compose.prod.yml up -d")
            print("2. Check logs: docker-compose -f docker-compose.prod.yml logs")
            print("3. Verify firewall isn't blocking ports 8080 and 7881")
            return 1

    def run_all(self):
        print("=" * 41)
        print("LiveKit Integration Test Suite")
        print("=" * 41)
        print()

        self.test_docker_services()
        self.test_health_endpoint()
        self.test_token_generation()
        self.test_livekit_server()
        self.test_redis_service()
        self.test_env_file()
        self.test_documentation()

        exit_code = self.print_summary()
        return exit_code

if __name__ == "__main__":
    tester = IntegrationTester()
    exit_code = tester.run_all()
    sys.exit(exit_code)
