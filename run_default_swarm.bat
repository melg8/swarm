@echo off
rem SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
rem SPDX-License-Identifier: MIT
rem
rem Double-click launcher of the default best farm strategy run on the
rem local Mobius stack: configs/farm.json launches three solo elven
rem fighters pinned to the mid-band cells elven-hex-190, elven-hex-193
rem and elven-hex-229 at farm level 18, with the hunt loop, client proxy,
rem web UI on 127.0.0.1:8081 and the navmesh tile pack under data/navmesh.
rem Extra arguments are forwarded to cmd/swarm.
setlocal
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
    echo Error: go toolchain not found in PATH.
    pause
    exit /b 1
)
go run ./cmd/swarm -config configs/farm.json %*
set "EXIT_CODE=%ERRORLEVEL%"
echo.
echo Swarm exited with code %EXIT_CODE%.
pause
exit /b %EXIT_CODE%
