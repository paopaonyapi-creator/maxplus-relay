@echo off
title MaxPlus Relay
echo ========================================================
echo  ⚡ MaxPlus Relay — AI API Failover Proxy
echo  Double-click to start or keep running in background.
echo ========================================================
echo.
maxplus-relay.exe -config config.yaml
if %errorlevel% neq 0 (
    echo.
    echo [ERROR] MaxPlus Relay terminated with error code %errorlevel%
)
pause
