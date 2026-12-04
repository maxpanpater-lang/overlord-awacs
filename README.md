# Overlord · AWACS for Nuclear Option

A local second-screen panel with English BRAA callouts for **detected aircraft in Nuclear Option**. Radar Data Export and the Overlord companion ship together. Nothing is sent to game chat, other players, or an external server.

## Install on Windows

**[Download the Windows x64 beta ZIP](https://github.com/maxpanpater-lang/overlord-awacs/releases/download/v0.1.0/Overlord-AWACS-v0.2.2-Windows.zip)**

Use the named Windows ZIP above. GitHub's **Code → Download ZIP** and the **Source code (zip)** entry on the release page contain source files only, not the companion executable.

1. Install BepInEx 5 (Mono) for Nuclear Option. If Radar Data Export is already installed, keep **only one copy** of its DLL. Leave its localhost binding and map visibility enabled.
2. Extract the release ZIP into the Nuclear Option game folder so that `BepInEx/plugins/OverlordAWACS/RadarDataExportMod.dll` is present.
3. Double-click `BepInEx/plugins/OverlordAWACS/Overlord-AWACS.exe`. The app opens a local panel (an app window with Microsoft Edge if installed, otherwise your default browser). No command window, account, administrator privileges or Python required.
4. Audio starts enabled. Use **Demo callout** to test speech or **Mute audio** to silence live callouts. For live calls, start the game, enter a match and take an aircraft. Try single-player first. Check each server's rules before using external readouts in multiplayer.

The panel has feed status, last callout, log, range and volume. Speech uses an installed English Windows voice directly and does not rely on browser speech. The **Exit companion** button stops the companion, not the game.

## Details

- Example: *Overlord, single contact. BRAA 090 for 15, angels 14, hot.*
- Radar input: `127.0.0.1:7070` by default, v2 frames from the exporter's map-visible feed. `IncludeFriendlies=true` is needed to find your position.
- Default range: 55 NM. No more than one live call every 10 seconds. Repeat calls require movement or a change in aspect as well as a cooldown. Only currently detected hostile aircraft; no ground units, stale tracks or concealed targets.
- The panel serves requests on a temporary loopback port and does not send game commands.
- Known limitation: built for Windows x64, with a simulated radar-feed test. A live game and Windows speech are not yet verified.

## Source and credits

The original Radar Data Export mod by **ChiefRatcliff / Ratcliff Defense Systems** is vendored unchanged at revision `17eebcbb54d0c5de12d6fcda8103af3caced4839`. Its source, original build instructions, original DLL and MIT notice are in [upstream/radar-data-export](upstream/radar-data-export). [Upstream](https://github.com/ChiefRatcliff/Radar-Data-Export-Mod). No game assemblies or game art are included.

The companion code and visual panel were created with substantial **AI assistance**. This unofficial project is not affiliated with Shockfront Studios.

## Build the companion

From `companion/` with Go 1.22 or later: `go test ./...` then `go build -trimpath -ldflags="-H windowsgui" -o Overlord-AWACS.exe .` on Windows. The Windows build can be cross-compiled with GOOS=windows, GOARCH=amd64 and CGO_ENABLED=0.
