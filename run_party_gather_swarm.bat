@echo off
rem SPDX-FileCopyrightText: 2026 Melg Eight <public.melg8@gmail.com>
rem SPDX-License-Identifier: MIT
rem
rem Double-click launcher of the gather-first party triple variant on the
rem local Mobius stack: configs/farm-party-gather.json launches three elven
rem fighters of one party on elven-hex-190 at farm level 18, and
rem configs/parties-gather.json sets gatherFirst so the leader holds its next
rem pick until all three members stand in their formation slots. The hunt
rem loop, client proxy and web UI on 127.0.0.1:8081 are enabled and the
rem navmesh tile pack lives under data/navmesh. Extra arguments are forwarded
rem to cmd/swarm.
setlocal
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
    echo Error: go toolchain not found in PATH.
    pause
    exit /b 1
)
go run ./cmd/swarm -config configs/farm-party-gather.json -party-config configs/parties-gather.json %*
set "EXIT_CODE=%ERRORLEVEL%"
echo.
echo Swarm exited with code %EXIT_CODE%.
pause
exit /b %EXIT_CODE%
