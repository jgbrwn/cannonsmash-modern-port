CannonSmash Modern
==================

A lightweight, source-faithful desktop port of CannonSmash (0.7.0),
written in Go with raylib-go. Single-player against the original-style
computer opponent; enhanced graphics and audio; no launcher or asset install.

START
  Windows:  double-click csmash.exe
  macOS:    double-click CannonSmash Modern.app
  Linux:    run ./csmash from a terminal

Use O at the main menu for graphics, audio and player-model options.
Use S for match length, difficulty and player styles. H explains controls.

Mouse moves your player. Left / middle / right mouse buttons swing (and toss
on serve). Click again to strike the tossed ball. Keyboard grid selects shot
placement. Escape pauses; Q returns to the menu or quits from the menu.

The original 0.7.0 input model is retained. Three buttons do not represent
three direct rally power levels: accepted normal swings have fixed m_pow=8.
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
  Training/replays and LAN/internet multiplayer remain future work.
  Native binaries are CI-built; runtime feedback on your OS/hardware is wanted.

SOURCE / LICENSE
  https://github.com/jgbrwn/cannonsmash-modern-port
  GPL-2.0-or-later. Original CannonSmash copyright Kanna Yoshihiro and
  contributors. See LICENSE, NOTICE and licenses/ in this package.
  This is an unofficial derivative; no original-author endorsement is implied.
