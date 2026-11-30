// Package audio owns the original CannonSmash WAV assets and non-blocking cues.
package audio

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/jgbrwn/cannonsmash-modern-port/assets"
)

type Bank struct {
	enabled bool // device and sounds available; independent of mute preference
	muted   bool
	sounds  map[string]rl.Sound
	volume  float32
}

func New(enabled bool) *Bank {
	b := &Bank{enabled: enabled, muted: !enabled, sounds: make(map[string]rl.Sound), volume: .7}
	if !enabled {
		return b
	}
	rl.InitAudioDevice()
	if !rl.IsAudioDeviceReady() {
		b.enabled = false
		return b
	}
	names := []string{"racket", "table", "click", "loveall", "all", "zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty", "twentyone", "thirty"}
	for _, name := range names {
		data, err := assets.Read("wav/" + name + ".wav")
		if err != nil {
			continue
		}
		wave := rl.LoadWaveFromMemory(".wav", data, int32(len(data)))
		sound := rl.LoadSoundFromWave(wave)
		rl.UnloadWave(wave)
		if rl.IsSoundValid(sound) {
			rl.SetSoundVolume(sound, b.volume)
			b.sounds[name] = sound
		}
	}
	rl.SetMasterVolume(b.masterVolume())
	return b
}

func (b *Bank) Close() {
	for _, s := range b.sounds {
		rl.UnloadSound(s)
	}
	if b.enabled {
		rl.CloseAudioDevice()
	}
}

func (b *Bank) Enabled() bool { return b.enabled && !b.muted }
func (b *Bank) Muted() bool   { return b.muted }

func (b *Bank) masterVolume() float32 {
	if b.muted {
		return 0
	}
	return b.volume
}

func (b *Bank) SetMuted(muted bool) {
	b.muted = muted
	if b.enabled {
		rl.SetMasterVolume(b.masterVolume())
	}
}

func (b *Bank) Toggle() bool {
	b.SetMuted(!b.muted)
	return b.Enabled()
}

func (b *Bank) Play(name string, pan float64) {
	if !b.Enabled() {
		return
	}
	s, ok := b.sounds[name]
	if !ok {
		return
	}
	if pan < -1 {
		pan = -1
	} else if pan > 1 {
		pan = 1
	}
	rl.SetSoundPan(s, float32(.5+pan*.35))
	rl.PlaySound(s)
}

func (b *Bank) Racket(x float64) { b.Play("racket", x/1.5) }
func (b *Bank) Table(x float64)  { b.Play("table", x/1.5) }
func (b *Bank) Click()           { b.Play("click", 0) }

func (b *Bank) Score(a, c int) {
	if a == 0 && c == 0 {
		b.Play("loveall", 0)
		return
	}
	b.Play(number(a), -.15)
	if a == c {
		b.Play("all", 0)
	} else {
		b.Play(number(c), .15)
	}
}

func number(n int) string {
	names := []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty", "twentyone"}
	if n >= 0 && n < len(names) {
		return names[n]
	}
	if n > 30 {
		return "thirty"
	}
	if n > 21 {
		return "twenty"
	}
	return fmt.Sprintf("%d", n)
}
