package audio

import "testing"

func TestMasterVolumeKeepsMuteSeparateFromDevice(t *testing.T) {
	b := &Bank{opts: DefaultOptions(), enabled: true}
	if b.masterVolume() != .7 || !b.Enabled() {
		t.Fatal("default enabled audio is not audible")
	}
	b.muted = true
	if b.masterVolume() != 0 || b.Enabled() || !b.Muted() {
		t.Fatal("mute state is not independent of device availability")
	}
	b.enabled = false
	b.muted = false
	if b.masterVolume() != .7 || b.Enabled() {
		t.Fatal("unavailable audio device must not be reported as enabled")
	}
}
