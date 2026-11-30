package audio

import (
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/jgbrwn/cannonsmash-modern-port/assets"
)

type playedSound struct {
	id                 uint32
	volume, pan, pitch float32
}

type fakeDevice struct {
	ready, init, close bool
	next               uint32
	paths              []string
	playing            map[uint32]bool
	musicPlaying       map[uint32]int
	musicStopped       map[uint32]int
	musicUpdates       map[uint32]int
	musicVolumes       map[uint32]float32
	plays              []playedSound
	master             []float32
}

func newFakeDevice() *fakeDevice {
	return &fakeDevice{ready: true, next: 1, playing: make(map[uint32]bool),
		musicPlaying: make(map[uint32]int), musicStopped: make(map[uint32]int), musicUpdates: make(map[uint32]int), musicVolumes: make(map[uint32]float32)}
}
func (f *fakeDevice) InitAudio()       { f.init = true }
func (f *fakeDevice) AudioReady() bool { return f.ready }
func (f *fakeDevice) CloseAudio()      { f.close = true }
func (f *fakeDevice) sound(id uint32) rl.Sound {
	s := rl.Sound{FrameCount: id}
	s.Stream.Buffer = &rl.AudioBuffer{}
	s.Stream.Buffer.Data = new(uint8)
	return s
}
func (f *fakeDevice) LoadSound(path string) (rl.Sound, bool) {
	f.paths = append(f.paths, path)
	if _, err := assets.Read(path); err != nil {
		return rl.Sound{}, false
	}
	s := f.sound(f.next)
	f.next++
	return s, true
}
func (f *fakeDevice) UnloadSound(rl.Sound) {}
func (f *fakeDevice) AliasSound(rl.Sound) rl.Sound {
	s := f.sound(f.next)
	f.next++
	return s
}
func (f *fakeDevice) UnloadAlias(rl.Sound) {}
func (f *fakeDevice) LoadMusic(path string) (rl.Music, *musicBacking, bool) {
	f.paths = append(f.paths, path)
	data, err := assets.Read(path)
	if err != nil {
		return rl.Music{}, nil, false
	}
	m := rl.Music{FrameCount: f.next}
	f.next++
	return m, &musicBacking{wav: data}, true
}
func (f *fakeDevice) UnloadMusic(rl.Music, *musicBacking)  {}
func (f *fakeDevice) PlayMusic(m rl.Music)                 { f.musicPlaying[m.FrameCount]++ }
func (f *fakeDevice) StopMusic(m rl.Music)                 { f.musicStopped[m.FrameCount]++ }
func (f *fakeDevice) UpdateMusic(m rl.Music)               { f.musicUpdates[m.FrameCount]++ }
func (f *fakeDevice) SetMusicVolume(m rl.Music, v float32) { f.musicVolumes[m.FrameCount] = v }
func (f *fakeDevice) PlaySound(s rl.Sound, volume, pan, pitch float32) {
	f.playing[s.FrameCount] = true
	f.plays = append(f.plays, playedSound{s.FrameCount, volume, pan, pitch})
}
func (f *fakeDevice) StopSound(s rl.Sound)         { f.playing[s.FrameCount] = false }
func (f *fakeDevice) SoundPlaying(s rl.Sound) bool { return f.playing[s.FrameCount] }
func (f *fakeDevice) SetMasterVolume(v float32)    { f.master = append(f.master, v) }

func TestMixerLoadsEmbeddedBanksAndMixesBuses(t *testing.T) {
	dev := newFakeDevice()
	opts := DefaultOptions()
	b := newWithDevice(true, opts, dev)
	defer b.Close()
	if !dev.init || len(b.sounds) != len(originalNames) || len(b.modern) != len(enhancedNames) {
		t.Fatalf("embedded bank incomplete: original=%d modern=%d", len(b.sounds), len(b.modern))
	}
	if !b.musicOK || !b.roomOK || len(dev.musicPlaying) != 2 {
		t.Fatal("enhanced streams not initialized")
	}
	b.Racket(Hit{SwingType: 3, Speed: 16}, 1.5)
	if len(dev.plays) != 1 || dev.plays[0].volume != float32(opts.Effects)/100 {
		t.Fatalf("drive mix = %+v", dev.plays)
	}
	if dev.plays[0].pitch <= 1 {
		t.Fatalf("outgoing speed did not affect timbre: %+v", dev.plays[0])
	}
	b.Table(-1.5)
	b.Net(0)
	if len(dev.plays) != 3 {
		t.Fatalf("table/net not played: %d", len(dev.plays))
	}
	if dev.plays[0].pan != .85 || dev.plays[1].pan != .15 {
		t.Fatalf("pan = %+v", dev.plays)
	}
	opts.Master, opts.Effects, opts.Voice, opts.Music = 40, 20, 50, 0
	b.Configure(opts)
	if dev.master[len(dev.master)-1] != .4 {
		t.Fatal("master bus not applied")
	}
	if dev.musicVolumes[b.music.FrameCount] != 0 {
		t.Fatalf("music bus = %v, want zero", dev.musicVolumes[b.music.FrameCount])
	}
	if dev.musicVolumes[b.room.FrameCount] != float32(opts.Room)/100*roomGain {
		t.Fatalf("independent room bus = %v", dev.musicVolumes[b.room.FrameCount])
	}
}

func TestMixerOriginalModeAndMuteRecovery(t *testing.T) {
	dev := newFakeDevice()
	opts := DefaultOptions()
	opts.Enhanced = false
	b := newWithDevice(true, opts, dev)
	defer b.Close()
	if len(dev.musicPlaying) != 0 {
		t.Fatal("original mode started ambience")
	}
	b.Racket(Hit{SwingType: 2, Speed: 30}, 0)
	b.Table(0)
	b.Net(0)
	if len(dev.plays) != 3 {
		t.Fatalf("original effects = %d", len(dev.plays))
	}
	for _, play := range dev.plays {
		if play.pitch != 1 {
			t.Fatal("original effects changed pitch")
		}
	}
	b.SetMuted(true)
	b.Click()
	if len(dev.plays) != 3 || dev.master[len(dev.master)-1] != 0 {
		t.Fatal("mute failed")
	}
	b.SetMuted(false)
	b.Click()
	if len(dev.plays) != 4 || dev.master[len(dev.master)-1] == 0 {
		t.Fatal("unmute did not recover")
	}
	opts.Enhanced = true
	b.Configure(opts)
	b.Update()
	if len(dev.musicPlaying) != 2 || len(dev.musicUpdates) != 2 {
		t.Fatal("mode switch did not start/update streams")
	}
	opts.Enhanced = false
	b.Configure(opts)
	if len(dev.musicStopped) != 2 {
		t.Fatal("original mode did not stop ambience")
	}
	opts.Enhanced = true
	opts.Music = 30
	b.Configure(opts)
	b.Update()
	for _, starts := range dev.musicPlaying {
		if starts != 2 {
			t.Fatal("enhanced mode did not resume ambience exactly once")
		}
	}
	if len(dev.musicPlaying) != 2 || len(dev.musicUpdates) != 2 {
		t.Fatal("mode switch did not start/update streams")
	}
}

func TestMixerScoreUsesDedicatedVoiceChannel(t *testing.T) {
	dev := newFakeDevice()
	b := newWithDevice(true, DefaultOptions(), dev)
	defer b.Close()
	b.Score(12, 12)
	if len(dev.plays) != 1 || b.queue.Pending() != 1 {
		t.Fatalf("score start: %+v pending=%d", dev.plays, b.queue.Pending())
	}
	b.Update()
	if len(dev.plays) != 1 {
		t.Fatal("overlapping voice cue")
	}
	for id := range dev.playing {
		dev.playing[id] = false
	}
	b.Update()
	if len(dev.plays) != 2 || b.queue.Pending() != 0 {
		t.Fatalf("score did not advance: %+v", dev.plays)
	}
	if dev.plays[0].volume != .9 {
		t.Fatalf("voice bus = %v", dev.plays[0].volume)
	}
	b.ResetScore()
}

func TestMixerRapidEffectsUseSeparateAliases(t *testing.T) {
	dev := newFakeDevice()
	b := newWithDevice(true, DefaultOptions(), dev)
	defer b.Close()
	for range 6 {
		b.Table(0)
	}
	seen := make(map[uint32]bool)
	for _, play := range dev.plays {
		seen[play.id] = true
	}
	if len(seen) != 4 {
		t.Fatalf("rapid effects used %d voices, want four aliases", len(seen))
	}
}

func TestMixerFailedDeviceIsQuietAndCloseSafe(t *testing.T) {
	dev := newFakeDevice()
	dev.ready = false
	b := newWithDevice(true, DefaultOptions(), dev)
	if b.Enabled() {
		t.Fatal("failed device reported enabled")
	}
	b.Racket(Hit{SwingType: 3}, 0)
	b.Score(1, 1)
	b.Update()
	b.Close()
	b.Close()
	if len(dev.plays) != 0 || strings.Join(dev.paths, ",") != "" {
		t.Fatal("failed device attempted audio")
	}
}

func TestMixerUnavailableCanBeRetriedExplicitly(t *testing.T) {
	dev := newFakeDevice()
	dev.ready = false
	b := newWithDevice(true, DefaultOptions(), dev)
	if b.Available() || b.Enabled() {
		t.Fatal("failed device reported available")
	}
	b.Update()
	if dev.init != true {
		t.Fatal("initial device initialization was not attempted")
	}
	dev.ready = true
	if !b.Toggle() || !b.Available() || !b.Enabled() {
		t.Fatal("explicit sound action did not recover device")
	}
	if len(dev.musicPlaying) != 2 || len(b.sounds) != len(originalNames) {
		t.Fatalf("retry did not load complete bank: sounds=%d streams=%d", len(b.sounds), len(dev.musicPlaying))
	}
	b.Close()
}

func TestMixerMusicAndRoomHaveIndependentAudibleGain(t *testing.T) {
	dev := newFakeDevice()
	opts := DefaultOptions()
	b := newWithDevice(true, opts, dev)
	defer b.Close()
	if got := dev.musicVolumes[b.music.FrameCount]; got != float32(opts.Music)/100*musicGain {
		t.Fatalf("music gain=%v", got)
	}
	if got := dev.musicVolumes[b.room.FrameCount]; got != float32(opts.Room)/100*roomGain {
		t.Fatalf("room gain=%v", got)
	}
	opts.Music = 0
	opts.Room = 40
	b.Configure(opts)
	if dev.musicVolumes[b.music.FrameCount] != 0 || dev.musicVolumes[b.room.FrameCount] != .4 {
		t.Fatal("music/room controls are not independent")
	}
	// The complete stereo gain, including raylib centered pan, remains below
	// unity even at both visible volume maxima.
	if musicGain*.5 >= 1 || roomGain*.5 >= 1 {
		t.Fatal("music/room gain budget lacks headroom")
	}
}

func TestFailedAudioRetryPreservesMutePreference(t *testing.T) {
	dev := newFakeDevice()
	dev.ready = false
	b := newWithDevice(true, DefaultOptions(), dev)
	b.muted = true
	if b.Toggle() || !b.Muted() || b.Available() {
		t.Fatal("failed retry discarded mute preference or reported audio")
	}
	dev.ready = true
	if !b.Toggle() || b.Muted() || !b.Available() {
		t.Fatal("successful retry did not unmute and restore device")
	}
	b.Close()
}
