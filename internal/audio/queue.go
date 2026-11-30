package audio

// Speaker plays named voice cues and reports whether its voice channel is busy.
// Implementations must use a single voice channel so VoicePlaying also covers a
// cue started by PlayVoice.
type Speaker interface {
	PlayVoice(name string, pan float64)
	VoicePlaying() bool
}

type voiceCue struct {
	name string
	pan  float64
}

// VoiceQueue serializes the cues that make up score announcements. It does not
// own audio resources and is not safe for concurrent use.
//
// A zero VoiceQueue is ready to use. Score starts an announcement immediately
// when the speaker is idle; otherwise its cues remain queued. Update must be
// called regularly (normally once per frame) to start subsequent cues.
type VoiceQueue struct {
	pending []voiceCue
}

// Score queues and, when possible, immediately starts a score announcement.
// Love-all is a single cue. An otherwise tied score announces a followed by
// "all"; an untied score announces a followed by c. At most one cue is started
// by a call, even if the speaker is idle.
func (q *VoiceQueue) Score(a, c int, speaker Speaker) {
	q.Reset()

	switch {
	case a == 0 && c == 0:
		q.pending = append(q.pending, voiceCue{name: "loveall"})
	case a == c:
		q.appendNumber(a, -.15)
		q.pending = append(q.pending, voiceCue{name: "all"})
	default:
		q.appendNumber(a, -.15)
		q.appendNumber(c, .15)
	}

	q.Update(speaker)
}

// Update starts the next unstarted cue only when no voice is playing. The
// active cue is not part of the queue, so finishing it permits the next cue to
// start on the following Update call.
func (q *VoiceQueue) Update(speaker Speaker) {
	if len(q.pending) == 0 || speaker.VoicePlaying() {
		return
	}

	cue := q.pending[0]
	q.pending[0] = voiceCue{}
	q.pending = q.pending[1:]
	speaker.PlayVoice(cue.name, cue.pan)
}

// Reset discards all unstarted cues. It cannot stop a cue that is already
// playing; a subsequent announcement waits for that cue to finish.
func (q *VoiceQueue) Reset() {
	clear(q.pending)
	q.pending = q.pending[:0]
}

// Pending returns the number of cues that have not started yet. It does not
// include a cue currently being played by the speaker.
func (q *VoiceQueue) Pending() int {
	return len(q.pending)
}

func (q *VoiceQueue) appendNumber(n int, pan float64) {
	// The original applies number %= 40 before selecting cues. Normalize the
	// remainder for negative inputs too, rather than indexing with a negative
	// value as the original C++ code would have done.
	n %= 40
	if n < 0 {
		n += 40
	}

	switch {
	case n > 30:
		q.pending = append(q.pending,
			voiceCue{name: numberNames[30], pan: pan},
			voiceCue{name: numberNames[n-30], pan: pan},
		)
	case n > 21:
		q.pending = append(q.pending,
			voiceCue{name: numberNames[20], pan: pan},
			voiceCue{name: numberNames[n-20], pan: pan},
		)
	default:
		q.pending = append(q.pending, voiceCue{name: numberNames[n], pan: pan})
	}
}

// numberNames is the original Sound::PlayNumber table, including its holes.
// Holes are never selected: compound numbers use entries 20/30 and a units cue.
var numberNames = [...]string{
	"zero", "one", "two", "three", "four", "five",
	"six", "seven", "eight", "nine", "ten", "eleven",
	"twelve", "thirteen", "fourteen", "fifteen", "sixteen",
	"seventeen", "eighteen", "nineteen", "twenty", "twentyone",
	"", "", "", "", "", "", "", "",
	"thirty",
}
