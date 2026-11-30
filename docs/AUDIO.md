# Audio and mixing

## Modes

**Enhanced** is the default presentation. **Original** keeps the unmodified
upstream WAV samples and their original event routing (including table sound at
a net contact). Neither mode affects physics, input, shot selection or scoring.
The Options screen has separate master, effects, score-voice, music and room
buses (0–100 percent). New installations default to Music 60% and Room 30%.
Music plays only in Enhanced mode; set Music Volume above 0% to hear it. `M` mutes without losing the saved mute preference when
`-mute` is used for a temporary launch.

Enhanced mode adds deterministic, original procedural replacement effects:

| Sound | Presentation |
|---|---|
| `racket_soft` | soft/cut/poke contacts and quiet zero-speed early serve contacts |
| `racket_drive` | drive impact |
| `racket_smash` | heavier smash impact |
| `table` | hollow table knock with restrained early reflections |
| `net` | soft cord rustle instead of the legacy table knock |
| `click` | low-level menu feedback |
| `music` | quiet, seamless 28-second ambient chord loop |
| `room` | subtle, seamless indoor air bed |

Shot type and **already computed outgoing speed** choose a sample and a small
bounded timbre change. This is presentation only: no mouse velocity, new power
formula or simulation parameter is introduced. Original mode uses its racket
and table WAVs at pitch 1. An original legal serve contact can produce zero
outgoing speed; enhanced audio deliberately uses a quiet soft contact for it.

## Correctness

`VoiceQueue` reproduces the original number-cue grammar and waits for the
current spoken cue before starting the next. Compound scores therefore cannot
restart or overlap each other. A new point replaces unstarted score cues.
Effect aliases provide four independently positioned channels per sound.
Dedicated aliases for each spoken cue preserve its sample format; no alias is
retargeted to different PCM data.

Music and room playback is stopped in Original mode and resumed exactly once
when Enhanced is selected. The mixer compensates for raylib centered-pan gain
without the former hidden 0.65 music trim; Music/Room are independent. If the
OS device fails, Options reports AUDIO UNAVAILABLE and the Sound control or M
explicitly retries initialization. Their embedded WAV backing data is retained until
the decoder is unloaded. Audio-device availability is separate from mute: a
muted start can be unmuted later, and a missing device never prevents play.

## Generation and validation

```sh
go run ./tools/generate-audio
```

The standard-library-only synthesizer uses fixed seeds and generates stereo,
signed PCM16 files in `assets/audio/`. Effects are 48 kHz; loops are 32 kHz.
The complete set is about 4.82 MiB. Generation checks finite samples, peak
headroom, WAV headers and encoded data. Repeated output is byte-identical;
all files were decoded successfully with FFmpeg. `go run` prints each file's
duration, peak, RMS and DC. Measured effect peaks range from -11.70 dBFS
(click) to -1.72 dBFS (smash); music peaks at -12.49 dBFS and room at
-29.49 dBFS. Music is -24 dBFS RMS and room is -42 dBFS RMS before bus volume.

Unit tests exercise the real embedded asset list through a fake audio device,
sequential speech, independent buses, mute recovery, Original/Enhanced stream
transitions, rapid effects and unavailable devices. The default PenAttack
replay fingerprint remains unchanged. The long simulation soak checks that
hit/serve presentation metadata is populated without altering gameplay.

The actual application was also launched under Xvfb with an ALSA null PCM.
Raylib initialized its audio device, decoded every original and enhanced WAV,
initialized both music streams and unloaded them cleanly. **This VM has no
physical speaker output, so that test validates resources and execution, not
speaker/headphone listening quality.** Final loudness and timbre should still
be auditioned on desktop hardware. The new samples are deliberately
conservative, not mastered to modern competitive loudness.
