# Audio playback audit: “no music even when set to on”

Date: 2026-11-30  
Audited revision: `5cfd954` (plus unrelated working-tree changes)  
Scope: embedded music/room assets, synthesizer, mixer, Options semantics, and
real raylib/miniaudio/ALSA execution. No production code or assets were changed.

## Executive conclusion

There are **three separate findings to keep distinct**:

1. **Extremely quiet gain staging is real and is sufficient to explain a
   “no music” complaint on a working audio device.** The source music is a
   healthy, non-silent `-24.00 dBFS RMS` / `-22.0 LUFS` loop. At the default
   Master 70 / Music 30 settings, however, the app and raylib together reduce
   it by `23.32 dB`. The resulting full-loop music is approximately
   **`-47.32 dBFS RMS`, `-45.3 LUFS`, and `-35.81 dBFS peak sample**.
   Room is another `29.06 dB` below music at default (`-76.37 dBFS RMS`).
   Even Master 100 / Music 100 leaves the music at approximately
   **`-33.76 dBFS RMS` / `-31.7 LUFS`**, because two hidden attenuations remain.
   This is not merely an impression caused by a short quiet intro: it is the
   level of the complete 28-second asset.
2. **The tested real playback path is not universally broken.** The stock app
   and a diagnostic raylib probe loaded valid embedded streams, played and
   updated them, advanced `GetMusicTimePlayed`, crossed loop boundaries, and
   emitted finite nonzero PCM. The real ALSA-file capture contained music at
   approximately `-46.4` and `-46.8 dBFS RMS` in two example one-second windows,
   consistent with the expected attenuation and the particular musical window.
   No missing `UpdateMusicStream`, silent WAV, invalid embedded byte lifetime,
   or systematic raylib “valid but no data” bug was found.
3. **Device/stream failure is poorly reported and is an independent possible
   cause on another machine.** `SOUND / ON` means only “not muted,” not “an
   output device exists.” With an intentionally unusable ALSA configuration,
   raylib reported `AUDIO: Failed to initialize playback device`, the app exited
   normally, and the Options model still says ON. Music/room load failure is
   also silent to the user. A user whose backend fails can therefore get no
   audio despite ON; that is a real diagnostics/UI defect, separate from quiet
   mastering. Physical speaker/headphone audibility cannot be established on
   this VM because `/dev/snd` is absent.

The most likely working-device diagnosis is **audible data mastered/mixed so
quietly that it is easy to perceive as off**, compounded by an ON label that
cannot reveal backend failure. This audit does not claim that every user's
backend works or that a particular physical listening setup was reproduced.

## UI semantics and required conditions

`internal/app/options.go:34-45` defines:

- `SOUND / ON|OFF`: a global mute preference (`!g.sound.Muted()`), toggled by
  `M` or the option row. It is **not** a device-ready indicator.
- `AUDIO MODE / ENHANCED|ORIGINAL`: music and room exist only in Enhanced.
  Original intentionally stops both streams; changing back starts them again.
- `MUSIC & ROOM / N%`: a shared **volume** in steps of 10, wrapping 0–100. It is
  not a music on/off control. Zero silences both; there is no independent
  music-only or room-only switch.
- `MASTER VOLUME / N%`: a separate multiplier for all output.

Consequently, audible music requires all of the following: a usable device,
valid loaded streams, Sound not muted, Enhanced mode, Master > 0, and Music > 0.
If the user's ON refers to `SOUND / ON`, that alone does not turn Original-mode
music on. If they mean the old/native app has a Music ON option, that is not the
semantic exposed by this Options screen; this app exposes a percentage instead.
The audit did not find a persisted `MusicEnabled` boolean.

`internal/app/preferences.go:34-50` maps and saves all these fields. Volume
values are clamped/validated to 0–100. No settings parsing bug was found that
would turn a saved positive Music value back to the default 30 or zero.

## Exact gain analysis

The visible defaults are defined in `internal/audio/audio.go:17-19`:
Master 70, Effects 85, Voice 90, Music 30. The less obvious multipliers are:

| Stage | Music gain | Room gain | Music attenuation |
|---|---:|---:|---:|
| Visible Music setting | `0.30` | `0.30` | `-10.46 dB` |
| Hidden app trim (`audio.go:225-233`) | `0.65` | `0.65` | `-3.74 dB` |
| Extra room-only trim | — | `0.28` | — |
| Raylib centered stereo pan law | `0.5` per channel | `0.5` per channel | `-6.02 dB` |
| Raylib stream volume after the above | `0.195` | `0.0546` | — |
| Master 70 (`audio.go:211-224`) | `0.70` | `0.70` | `-3.10 dB` |
| **Total at default, source to device** | **`0.06825`** | **`0.01911`** | **`-23.32 dB`** |
| **Total at Master/Music 100** | **`0.325`** | **`0.182`** | **`-9.76 dB`** |

The `0.5` is not speculative. In raylib-go v0.63.0's `raudio.c`,
`MixAudioFrames` uses centered pan 0 to compute left/right coefficients of
`localVolume*0.5` (upstream C lines 2686–2705). Miniaudio applies master gain
after its data callback. No music pan override is made by this app, so music
uses the default centered pan.

Using FFmpeg 6.1.1 (`astats`, `ebur128`, `volumedetect`) and applying these
linear gains without extra compression gives:

| Signal | Source | Master 70 / Music 30 | Master 100 / Music 100 |
|---|---:|---:|---:|
| Music RMS | `-24.00 dBFS` | **`-47.32 dBFS`** | `-33.76 dBFS` |
| Music peak sample | `-12.49 dBFS` | `-35.81 dBFS` | `-22.26 dBFS` |
| Music integrated loudness | `-22.0 LUFS` | **`-45.3 LUFS`** (measured) | `-31.7 LUFS` (measured) |
| Room RMS | `-42.00 dBFS` | `-76.37 dBFS` | `-56.80 dBFS` |
| Room peak sample | `-29.49 dBFS` | `-63.86 dBFS` | `-44.29 dBFS` |
| Room integrated loudness | `-38.9 LUFS` | `-73.2 LUFS` | `-53.7 LUFS` |

Room loudness values are arithmetic gain applied to FFmpeg's measured source
LUFS; they are included to show scale, not as a claim that such low-level room
noise is a useful mastering target. At default, room's extra `0.28` adds
`11.06 dB` attenuation and source room is already 18 dB quieter by RMS than
music, hence the total 29.06 dB music-to-room difference.

For comparison, the source effects' mean levels are about `-20.6` to
`-28.6 dBFS` and their peaks `-1.7` to `-11.7 dBFS`. Effects have no 0.65 trim.
For example, the drive's source mean is about `-20.63 dBFS`; applying Effects
85 and Master 70 gives `-25.14 dBFS` before raylib's position-dependent pan law.
Music has the additional Music 30 and 0.65 attenuations and is therefore
**22.18 dB below that pre-pan drive level**. This is a conservative comparison,
not an exact per-hit loudness match: effects are brief, their source spectra
differ, and world-X pan changes the stereo gain. Relative balance nevertheless
makes the continuous background easy to miss even when impacts are noticeable.

This is a product gain-staging/mastering problem, not PCM clipping or digital
silence. Whether a specific speaker setup makes `-45 LUFS` literally inaudible
still requires a hardware audition; dBFS is not SPL.

## Asset and synthesizer evidence

### File decode and measurements

`ffprobe` reports both files as valid stereo little-endian signed PCM16 at
32 kHz, with no codec conversion ambiguity:

| Asset | Frames | Duration | Bytes | SHA-256 |
|---|---:|---:|---:|---|
| `assets/audio/music.wav` | 896000 | 28.000 s | 3584044 | `3875be1ca266bdc2169feba3fee86c63315681fb585cb800c769c88c6d0849c4` |
| `assets/audio/room.wav` | 262144 | 8.192 s | 1048620 | `fc757b0665877b05f7c6e5837430fcefe2f08d2c3cf79d84d818e57c5e5e754b` |

FFmpeg decoded all enhanced effects and both loops. Music has 1,791,640
nonzero samples out of 1,792,000 interleaved samples; room has 523,495 out of
524,288. There are no NaNs/Infs and no meaningful DC. Music contains actual
low-mid chord energy and four sparse plucks, not an empty channel, all-zero
PCM, or a malformed waveform.

### Deterministic regeneration

The following generated into a scratch directory only:

```sh
go run ./tools/generate-audio -out .tmp/audio-audit/generated
cmp assets/audio/music.wav .tmp/audio-audit/generated/music.wav
cmp assets/audio/room.wav .tmp/audio-audit/generated/room.wav
```

Both comparisons passed byte-for-byte. Generator output independently reports
music `-24.00 dBFS RMS`, `-12.49 dBFS peak`, room `-42.00 dBFS RMS`,
`-29.49 dBFS peak`. This rules out a checked-in/generated asset mismatch.

### Loop construction

`tools/generate-audio/main.go:489-633` quantizes chord oscillator frequencies
to integer cycles over 28 seconds, overlaps chord envelopes across the loop
boundary, uses wrap-around pluck age and delays, removes DC, and only then
normalizes RMS. It does not normalize to silence or apply the app's mixer
values. Room uses periodic FFT noise.

Measured music first/last stereo sample distance is 120.70 PCM units, only
1.05 times the mean adjacent-frame distance (114.56), so there is no anomalous
large endpoint jump. Room's corresponding step is 145.11 units versus a
69.19-unit mean (2.10x), still small in absolute terms and far below its peak.
These numbers do not replace listening for loop quality, but do not support a
large music-seam click or a phase-cancellation-to-silence defect.

## Real raylib/miniaudio/ALSA execution

### Stock app, working synthetic backend

With Xvfb and an ALSA configuration mapping `default` to `null`, the unmodified
`build/csmash -no-save -demo -smoke-frames 30` exited 0. Logs show:

- `Backend: miniaudio | ALSA`;
- f32, stereo, 48 kHz device;
- every original/enhanced short WAV loaded;
- both memory music streams initialized successfully at 32 kHz, PCM16 stereo;
- music 896000 frames and room 262144 frames;
- both streams unloaded and device closed cleanly.

The production call chain is present and correct on its face:

- `device.go:70-76`: `assets.Read` → `LoadMusicStreamFromMemory` → `IsMusicValid`;
- `audio.go:149-173`: set `Looping`, `PlayMusicStream` for music and room;
- `audio.go:247-259`: `UpdateMusicStream` for each while Enhanced;
- `app.go:170-195`: `Bank.Update` runs every rendered frame on menu, Options and
  match screens, not only during a match;
- `device.go:42-45`: decoder is unloaded before `runtime.KeepAlive(backing)`;
  the backing byte slices remain referenced by the Bank for the stream lifetime.

### Diagnostic real-raylib probe

A scratch Go program used the same embedded bytes and public raylib APIs, with
an `AttachAudioMixedProcessor` tap. It observed valid music metadata, nonzero
f32 mixer output, changing `GetMusicTimePlayed`, continued `IsMusicStreamPlaying`,
and zero nonzero samples after setting stream volume to zero. Bounded runs
crossed the 28-second position repeatedly without stopping, exercising decoder
rewind/refill. Thus this is not a fake-device-only success: real raylib decode,
stream playback flags, update/refill, looping, and mixing were executed.

The fake tests in `internal/audio/mixer_test.go` also verify the intended
Play/Update/Stop/Configure calls and volume setters, but by design cannot
establish that PCM is nonzero or loud enough.

### Actual recorded output

A second stock-app/probe run used ALSA's `file` plugin over a null slave. It
recorded f32le stereo 48 kHz data. After locating nonzero regions (the null
slave creates large silent/underrun regions), a stock-app block measured
`-53.27 dBFS RMS` including many zeros, while later probe blocks with mostly
nonzero musical content measured `-46.41` and `-46.78 dBFS RMS`; peaks in those
two blocks were `-34.08` and `-34.72 dBFS`. Other fully nonzero one-second
windows were around `-45.5 dBFS RMS`. These values agree in scale with the
full-loop default calculation of `-47.32 dBFS RMS`; instantaneous music levels
vary by chord/window and the synthetic backend inserts underruns.

**This is positive evidence of nonzero output through the real stack, not a
bit-perfect or real-time recording.** It should not be reported as an exact
continuous-hardware capture. The deterministic full-asset FFmpeg render is the
better source for whole-loop RMS/LUFS; the capture establishes that samples
really traverse raylib/miniaudio/ALSA.

## Device and test-environment limitations

There is no `/dev/snd` and no `/proc/asound/cards` on the VM. No physical audio
output was auditioned. A direct ALSA timing test wrote 200 buffers of 480
frames to the null PCM in **14 microseconds**; `avail` remained 4800 and
`delay` remained 0. The null PCM therefore discards samples immediately and
does not provide a real-time clock. In one bounded probe, it requested 6550
seconds of nominal audio in 5 seconds and repeatedly looped the music.

This also explains why naïve ALSA-file runs grow rapidly: one stock-app run
produced about 1.59 GB and another about 672 MB in seconds. Their recorded
“duration” is not elapsed listening time. An early unbounded capture was
killed by memory growth and must not be used as playback evidence. All later
measurement taps were bounded or streaming-only.

Important distinction: miniaudio has its own clock-paced null backend, but
this test used **ALSA's non-paced `null` PCM through miniaudio's ALSA backend**.
Neither successful initialization nor callback throughput on that setup proves
normal hardware cadence. The tests do not reproduce PulseAudio/PipeWire routing,
Windows/macOS backends, device unplug/reconnect, OS volume/mixer mute, Bluetooth
latency, or speaker/headphone gain.

With an intentionally invalid ALSA default plugin, raylib failed playback
initialization. `newWithDevice` sets `Bank.enabled=false` and returns before
loading assets (`audio.go:75-79`), while `optionsItems` still uses only
`!Muted()` and therefore presents `SOUND / ON`. No audio-specific warning is
placed in `settingsMessage`; startup continues successfully. This reproduces
the misleading state without needing physical hardware.

A failed individual music load similarly produces no user warning. Also,
`IsMusicValid` checks decoder metadata but does not itself prove a non-nil
stream buffer or nonzero PCM (`raudio.c:1782-1790`). No such load failure was
observed with the shipped assets here.

## Classification of findings
| Finding | Classification | Confidence / consequence |
|---|---|---|
| Default music loses 23.32 dB from source to device; max still loses 9.76 dB | **Gain-staging/mastering defect or overly conservative design**, not missing playback | Direct code + full-asset measurements + real capture; sufficient to make music easy to miss |
| Room is effectively microscopic at default | **Extreme mastering choice** | `-76.37 dBFS RMS`; room should not be used as the audible test signal |
| `SOUND / ON` ignores device availability | **Code/UI bug** | Deterministic; failed backend can look enabled |
| Stream/device failures are not surfaced or retried | **Code/diagnostics bug** | Device init is one-shot; load failures set flags false without user feedback; can hide another machine's root cause |
| Music & Room is sometimes expected to be an on/off toggle | **Semantic mismatch, not broken volume storage** | It is a percentage; Original mode and 0% are the effective off controls |
| Music stream not played/updated/looped in real raylib | **Not reproduced; contradicted for tested path** | Valid streams, advancing position, looping and nonzero output observed |
| Embedded memory freed too early | **Not found** | Backing bytes retained and kept alive until after decoder unload |
| Synth produces silence, NaNs, DC or broken loop phase | **Not found for music** | Valid nonzero PCM, deterministic regeneration, small endpoint step |
| Normal hardware ALSA/miniaudio issue | **Unproven** | Only synthetic ALSA tested; no real device on VM |

One low-severity robustness gap is worth retaining for follow-up: if device
initialization fails, `enabled` remains false permanently, so later toggles do
not reinitialize/recover a device that becomes available. That is distinct
from the deliberately supported muted-start/unmute path.

## Recommended next steps (not implemented in this audit)

1. **Choose an explicit music loudness target and rebalance deliberately.**
   Treat source mastering, the hidden 0.65, and raylib's center-pan 0.5 as one
   budget. Do not merely rename the 30% label or assume 100% means full-scale.
   Music and room likely need separate trims/controls; room is not a useful
   reference for whether music works. Preserve headroom when effects overlap.
2. **Expose honest state:** distinguish ON, MUTED, and AUDIO UNAVAILABLE;
   surface stream load errors. Consider retry/reinitialization after device
   failure rather than leaving ON permanently ineffective.
3. **Add verification at the real boundary.** Keep fake-device policy tests,
   but add a small real-raylib test harness that asserts finite nonzero mixed
   PCM and sensible levels for music-only playback. A max-volume/zero-volume
   contrast catches silent mixers but not excessive attenuation; an RMS/peak
   budget catches the latter. Avoid an unthrottled ALSA null PCM for timing
   tests and bound all captures.
4. **Audition on hardware after selecting gains.** Check laptop speakers,
   ordinary headphones, OS volume, Original/Enhanced switching, menu-to-match
   continuity, and loop seams. Record actual backend/log details for any user
   who still hears nothing at raised Master/Music.

## Reproduction commands

Source measurements:

```sh
ffprobe -v error -show_streams -show_format assets/audio/music.wav
ffmpeg -hide_banner -i assets/audio/music.wav \
  -af astats=metadata=0:reset=0 -f null -
ffmpeg -hide_banner -i assets/audio/music.wav \
  -af 'volume=0.06825,ebur128=peak=true' -f null -
ffmpeg -hide_banner -i assets/audio/music.wav \
  -af 'volume=0.325,ebur128=peak=true' -f null -
```

The gains are respectively Master 70 / Music 30 / trim 0.65 / pan 0.5 and
Master 100 / Music 100 / trim 0.65 / pan 0.5. Use `0.01911` and `0.182` for
room at those same visible settings.

Stock app with synthetic backend (scratch ALSA config):

```sh
printf 'pcm.!default { type null }\n' > .tmp/audio-audit/asound-null.conf
ALSA_CONFIG_PATH="$PWD/.tmp/audio-audit/asound-null.conf" \
  xvfb-run -a -s '-screen 0 1280x800x24' \
  env LIBGL_ALWAYS_SOFTWARE=1 \
  ./build/csmash -no-save -demo -smoke-frames 30
```

For a file capture, use `type file`, an absolute `file` path, and a named null
slave (`pcm.sink { type null }`); decode as `-f f32le -ar 48000 -ac 2`.
Limit wall time/output size and do not infer elapsed time from file length.

## Implemented follow-up (current source)

- Music defaults to 60% for new settings, the hidden 0.65 trim is removed,
  and an explicit 1.6 gain budget compensates for centered stereo pan with
  headroom. Existing saved Music values remain sticky.
- Music and Room now have separate persisted 0–100% controls. Room defaults
  to 30%; Music 0% or Original mode disables music.
- Device availability is separate from mute. Options reports UNAVAILABLE
  after initialization failure, and Sound/M explicitly retries initialization.
- Fake-device tests cover retry, independent gain and resource lifecycle.
  A real raylib ALSA-null run completed Enhanced → Original → Enhanced →
  Muted transitions successfully.
- A bounded ALSA-file/raylib mixed-PCM probe at the new default measured
  −28.46 dBFS RMS and −16.10 dBFS peak; zero stream volume produced no
  further nonzero samples. This confirms audible-level nonzero output and
  headroom, not physical-speaker quality or real-time ALSA cadence.

Windows audio-device selection, OS mixer state and actual headphone/speaker
balance still require native listening tests.
