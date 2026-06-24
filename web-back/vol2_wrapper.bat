@echo off
REM Volatility 2 wrapper for Windows
REM Usage: vol2_wrapper.bat [args...]

setlocal enabledelayedexpansion
set "PY2=%PY2_PATH%"
if "%PY2%"=="" set "PY2=python2"

REM Try to find vol2
set "VOL2=%VOL2_PATH%"
if "%VOL2%"=="" set "VOL2=vol2"

"%PY2%" "%VOL2%" %*
endlocal
