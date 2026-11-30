CannonSmash Modern
==================

A lightweight, source-faithful desktop port of CannonSmash, written in Go
with raylib-go. The default is the official 0.6.6 Classic solo-match rules;
the pinned 0.7.0 source snapshot is selectable in Match Setup. Single-player
against original computer styles; enhanced graphics/audio; no asset install.

START
  Windows:  double-click csmash.exe
  macOS:    double-click CannonSmash Modern.app
  Linux:    run ./csmash from a terminal

Linux also includes share/applications and share/icons resources for an
optional desktop-menu installation. Copy these under ~/.local/share and put
csmash on PATH (or change the launcher's Exec= line to its absolute path).

Use O for graphics, audio, camera, player models and fullscreen (also F11).
Music and Room have separate 0-100% controls. Music plays in Enhanced mode
above 0%; new installations default to 60%. If audio is unavailable, activate
Sound or press M to retry the device instead of leaving a false ON state.
Use S for Classic/0.7 rules, match length, difficulty and player styles.
H opens working guided-play actions, control references, camera preview and
source/credits links. Every item supports mouse and keyboard activation.
The first-person camera is the new-install default. The cursor hides only
during focused play and returns in menus/pause. Focus loss pauses a match.

Mouse moves your player. Left / middle / right mouse buttons swing (and toss
on serve). Click again to strike the tossed ball. Keyboard grid selects shot
placement. Escape pauses; Q returns to the menu or quits from the menu.

Classic uses its three button-selected serve spins and fixed 2.5 m/s toss;
there is no Space serve cycle. The 0.7 snapshot has four Space-cycled serves
and button-dependent toss. In both, three buttons are not direct rally power
levels: accepted normal swings have fixed m_pow=8.
See docs/MOUSE-INVESTIGATION.md in the source repository for the historical
hold-charge and drag-spin evidence.

SETTINGS
  Stored in the OS per-user configuration directory under cannonsmash-modern.
  Start with -no-save to ignore and avoid writing settings.
  Start with -mute for temporary silence without changing saved preferences.

REQUIREMENTS
  A desktop OpenGL 3.3-capable graphics driver. Windows packages include the
  executable; macOS packages are native Apple Silicon (arm64). Linux uses the
  host OpenGL/X11 or Wayland driver stack. LOW quality is available in Options.

DEVELOPMENT PREVIEW
  This is an early single-player build, not a finished all-features remake.
  Classic is a compatibility preview, not an exact complete 0.6.6 application:
  see CLASSIC-066.md for scope and verification gaps. Training/replays and
  LAN/internet multiplayer remain future work.
  Native binaries are CI-built; runtime feedback on your OS/hardware is wanted.

SOURCE / LICENSE
  https://github.com/jgbrwn/cannonsmash-modern-port
  GPL-2.0-or-later. Original CannonSmash copyright Kanna Yoshihiro and
  contributors. See LICENSE, NOTICE and licenses/ in this package.
  This is an unofficial derivative; no original-author endorsement is implied.
