@echo off
echo Setting up User Management API...
echo.

echo Step 1: Installing Go dependencies...
go mod tidy
if %errorlevel% neq 0 (
    echo Error: Go is not installed or not in PATH
    echo Please install Go from https://golang.org/dl/
    pause
    exit /b 1
)

echo.
echo Step 2: Checking MySQL connection...
echo Please ensure MySQL is running and the database 'golangdb' exists
echo You can create it with: CREATE DATABASE golangdb;
echo.

echo Step 3: Environment configuration...
echo Please update the .env file with your MySQL credentials
echo.

echo Setup complete!
echo.
echo To run the application:
echo   go run main.go
echo.
echo The API will be available at: http://localhost:8080
echo Health check: http://localhost:8080/health
echo.
pause
