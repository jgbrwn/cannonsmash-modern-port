package audio

import (
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/jgbrwn/cannonsmash-modern-port/assets"
)

// device isolates raylib audio so scheduling and mixing policy can be tested
// without opening an OS audio device. Production uses raylibDevice.
type musicBacking struct{ wav []byte }

type device interface {
	InitAudio()
	AudioReady() bool
	CloseAudio()
	LoadSound(path string) (rl.Sound, bool)
	UnloadSound(sound rl.Sound)
	AliasSound(sound rl.Sound) rl.Sound
	UnloadAlias(sound rl.Sound)
	LoadMusic(path string) (rl.Music, *musicBacking, bool)
	// UnloadMusic releases the decoder before its embedded backing memory.
	UnloadMusic(music rl.Music, backing *musicBacking)
	PlayMusic(music rl.Music)
	StopMusic(music rl.Music)
	UpdateMusic(music rl.Music)
	SetMusicVolume(music rl.Music, volume float32)
	PlaySound(sound rl.Sound, volume, pan, pitch float32)
	StopSound(sound rl.Sound)
	SoundPlaying(sound rl.Sound) bool
	SetMasterVolume(volume float32)
}

type raylibDevice struct{}

func (raylibDevice) InitAudio()             { rl.InitAudioDevice() }
func (raylibDevice) AudioReady() bool       { return rl.IsAudioDeviceReady() }
func (raylibDevice) CloseAudio()            { rl.CloseAudioDevice() }
func (raylibDevice) UnloadSound(s rl.Sound) { rl.UnloadSound(s) }
func (raylibDevice) UnloadMusic(m rl.Music, backing *musicBacking) {
	rl.UnloadMusicStream(m)
	runtime.KeepAlive(backing)
}
func (raylibDevice) PlayMusic(m rl.Music)                 { rl.PlayMusicStream(m) }
func (raylibDevice) UpdateMusic(m rl.Music)               { rl.UpdateMusicStream(m) }
func (raylibDevice) SetMusicVolume(m rl.Music, v float32) { rl.SetMusicVolume(m, v) }
func (raylibDevice) StopSound(s rl.Sound)                 { rl.StopSound(s) }
func (raylibDevice) SoundPlaying(s rl.Sound) bool         { return rl.IsSoundPlaying(s) }
func (raylibDevice) SetMasterVolume(v float32)            { rl.SetMasterVolume(v) }
func (raylibDevice) PlaySound(s rl.Sound, v, pan, pitch float32) {
	rl.SetSoundVolume(s, v)
	rl.SetSoundPan(s, pan)
	rl.SetSoundPitch(s, pitch)
	rl.PlaySound(s)
}

func (raylibDevice) LoadSound(path string) (rl.Sound, bool) {
	data, err := assets.Read(path)
	if err != nil {
		return rl.Sound{}, false
	}
	wave := rl.LoadWaveFromMemory(".wav", data, int32(len(data)))
	sound := rl.LoadSoundFromWave(wave)
	rl.UnloadWave(wave)
	return sound, rl.IsSoundValid(sound)
}

func (raylibDevice) LoadMusic(path string) (rl.Music, *musicBacking, bool) {
	data, err := assets.Read(path)
	if err != nil {
		return rl.Music{}, nil, false
	}
	music := rl.LoadMusicStreamFromMemory(".wav", data, int32(len(data)))
	return music, &musicBacking{wav: data}, rl.IsMusicValid(music)
}

func (raylibDevice) AliasSound(sound rl.Sound) rl.Sound { return rl.LoadSoundAlias(sound) }
func (raylibDevice) UnloadAlias(sound rl.Sound)         { rl.UnloadSoundAlias(sound) }
func (raylibDevice) StopMusic(m rl.Music)               { rl.StopMusicStream(m) }
