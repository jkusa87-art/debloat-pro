@echo off
cd /d "%~dp0"
title Debloat Pro for Android by Paker
echo Zamykam adb.exe (blokuje telefon dla przegladarki)...
adb kill-server >nul 2>&1
taskkill /f /im adb.exe >nul 2>&1
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0serwer.ps1"
