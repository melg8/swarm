@echo off
rem SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
rem SPDX-License-Identifier: MIT
rem
rem Double-click launcher of the default three-bot swarm run on the
rem local Mobius stack: hunt loop, client proxy, web UI on
rem 127.0.0.1:8081 and the navmesh tile pack under data/navmesh.
rem Extra arguments are forwarded to cmd/swarm.
setlocal
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
    echo Error: go toolchain not found in PATH.
    pause
    exit /b 1
)
go run ./cmd/swarm -hunt -proxy -login 127.0.0.3:2106 -web 127.0.0.1:8081 -bots 3 -navmesh ./data/navmesh %*
set "EXIT_CODE=%ERRORLEVEL%"
echo.
echo Swarm exited with code %EXIT_CODE%.
pause
exit /b %EXIT_CODE%
