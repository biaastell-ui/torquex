@echo off
chcp 65001 >nul 2>&1
rem TORQUEX supervisor for Windows.
rem
rem Usage:
rem   start.bat                  run in the foreground (Ctrl-C to stop)
rem   start.bat -addr :9000      extra arguments are passed to the backend
rem
rem Exit codes:
rem   0      normal stop -> exit
rem   other  crash       -> restart with backoff (1, 2, 4 ... max 60 seconds)
rem
rem This script only supervises the process. It does not download or replace binaries.
setlocal enabledelayedexpansion
cd /d "%~dp0"

set "BIN=artex.exe"
if not exist "%BIN%" (
	echo [torquex] executable %BIN% not found 1>&2
	exit /b 1
)

set "MAX_DELAY=60"
set /a delay=1

:loop
"%BIN%" %*
set "code=!ERRORLEVEL!"

if "!code!"=="0" (
	echo [torquex] exited normally
	exit /b 0
)

echo [torquex] abnormal exit ^(code=!code!^), restarting in !delay!s 1>&2
rem timeout is unavailable on some Windows versions; ping gives a portable delay.
set /a pings=!delay!+1
ping -n !pings! 127.0.0.1 >nul 2>&1
set /a delay=!delay!*2
if !delay! gtr %MAX_DELAY% set /a delay=%MAX_DELAY%
goto loop
