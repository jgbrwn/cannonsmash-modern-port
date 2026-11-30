package audio

import (
	"reflect"
	"testing"
)

type playedVoice struct {
	name string
	pan  float64
}

type fakeSpeaker struct {
	playing bool
	played  []playedVoice
	calls   int
}

func (f *fakeSpeaker) PlayVoice(name string, pan float64) {
	if f.playing {
		panic("voice started while another voice was playing")
	}
	f.playing = true
	f.played = append(f.played, playedVoice{name: name, pan: pan})
	f.calls++
}

func (f *fakeSpeaker) VoicePlaying() bool { return f.playing }

func (f *fakeSpeaker) finish() { f.playing = false }

func TestScoreSerializesCompoundNumbers(t *testing.T) {
	var q VoiceQueue
	speaker := &fakeSpeaker{}

	q.Score(22, 31, speaker)
	assertPlayed(t, speaker.played, []playedVoice{
		{name: "twenty", pan: -.15},
	})
	if got, want := q.Pending(), 3; got != want {
		t.Fatalf("Pending after Score = %d, want %d", got, want)
	}

	// Busy updates neither replay the active cue nor start another one.
	for range 3 {
		q.Update(speaker)
	}
	if speaker.calls != 1 || q.Pending() != 3 {
		t.Fatalf("busy Update played %d cues with %d pending, want 1 and 3", speaker.calls, q.Pending())
	}

	for step, want := range []playedVoice{
		{name: "two", pan: -.15},
		{name: "thirty", pan: .15},
		{name: "one", pan: .15},
	} {
		speaker.finish()
		q.Update(speaker)
		if got := speaker.played[step+1]; got != want {
			t.Fatalf("cue %d = %#v, want %#v", step+1, got, want)
		}
	}
	if q.Pending() != 0 {
		t.Fatalf("Pending after final start = %d, want 0", q.Pending())
	}

	q.Update(speaker)
	if speaker.calls != 4 {
		t.Fatalf("Update with empty queue made %d total calls, want 4", speaker.calls)
	}
	speaker.finish()
	q.Update(speaker)
	if speaker.calls != 4 {
		t.Fatal("empty queue replayed a cue after the last voice finished")
	}
}

func TestScoreCompositionAndModulo(t *testing.T) {
	tests := []struct {
		name string
		a, c int
		want []playedVoice
	}{
		{
			name: "love all",
			want: []playedVoice{{name: "loveall"}},
		},
		{
			name: "twelve all uses first score only",
			a:    12, c: 12,
			want: []playedVoice{{name: "twelve", pan: -.15}, {name: "all"}},
		},
		{
			name: "twenty one is a single asset",
			a:    21, c: 0,
			want: []playedVoice{{name: "twentyone", pan: -.15}, {name: "zero", pan: .15}},
		},
		{
			name: "thirty is twenty ten",
			a:    30, c: 30,
			want: []playedVoice{{name: "twenty", pan: -.15}, {name: "ten", pan: -.15}, {name: "all"}},
		},
		{
			name: "forty wraps to zero",
			a:    40, c: 41,
			want: []playedVoice{{name: "zero", pan: -.15}, {name: "one", pan: .15}},
		},
		{
			name: "negative uses nonnegative modulo forty",
			a:    -1, c: -18,
			want: []playedVoice{
				{name: "thirty", pan: -.15}, {name: "nine", pan: -.15},
				{name: "twenty", pan: .15}, {name: "two", pan: .15},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var q VoiceQueue
			speaker := &fakeSpeaker{}
			q.Score(tt.a, tt.c, speaker)
			for q.Pending() > 0 {
				speaker.finish()
				q.Update(speaker)
			}
			if !reflect.DeepEqual(speaker.played, tt.want) {
				t.Fatalf("played cues = %#v, want %#v", speaker.played, tt.want)
			}
		})
	}
}

func TestScoreWaitsForAnAlreadyPlayingVoice(t *testing.T) {
	var q VoiceQueue
	speaker := &fakeSpeaker{playing: true}

	q.Score(3, 4, speaker)
	if speaker.calls != 0 || q.Pending() != 2 {
		t.Fatalf("busy Score made %d calls with %d pending, want 0 and 2", speaker.calls, q.Pending())
	}

	speaker.finish()
	q.Update(speaker)
	assertPlayed(t, speaker.played, []playedVoice{{name: "three", pan: -.15}})
	if q.Pending() != 1 {
		t.Fatalf("Pending = %d after starting delayed score, want 1", q.Pending())
	}
}

func TestResetDiscardsUnstartedCues(t *testing.T) {
	var q VoiceQueue
	speaker := &fakeSpeaker{}
	q.Score(22, 31, speaker)
	q.Reset()

	if q.Pending() != 0 {
		t.Fatalf("Pending after Reset = %d, want 0", q.Pending())
	}
	speaker.finish()
	q.Update(speaker)
	assertPlayed(t, speaker.played, []playedVoice{{name: "twenty", pan: -.15}})

	// Reset does not attempt to interrupt an active voice. A new score waits
	// for it, then plays without retaining any cues from the reset announcement.
	q.Score(5, 6, speaker)
	q.Reset()
	if !speaker.playing {
		t.Fatal("test speaker should still be playing the active cue")
	}
	q.Score(7, 8, speaker)
	if q.Pending() != 2 || speaker.calls != 2 {
		t.Fatalf("new Score while busy: pending = %d, calls = %d; want 2 and 2", q.Pending(), speaker.calls)
	}
	speaker.finish()
	q.Update(speaker)
	assertPlayed(t, speaker.played, []playedVoice{
		{name: "twenty", pan: -.15},
		{name: "five", pan: -.15},
		{name: "seven", pan: -.15},
	})
}

func TestScoreReplacesPreviousUnstartedAnnouncement(t *testing.T) {
	var q VoiceQueue
	speaker := &fakeSpeaker{playing: true}
	q.Score(22, 31, speaker)
	q.Score(2, 2, speaker)

	speaker.finish()
	q.Update(speaker)
	speaker.finish()
	q.Update(speaker)
	assertPlayed(t, speaker.played, []playedVoice{
		{name: "two", pan: -.15},
		{name: "all"},
	})
}

func assertPlayed(t *testing.T, got, want []playedVoice) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("played cues = %#v, want %#v", got, want)
	}
}
