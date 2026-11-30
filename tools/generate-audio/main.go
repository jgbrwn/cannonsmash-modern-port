// Command generate-audio builds CannonSmash's original, procedural audio set.
// It uses only the Go standard library and fixed random seeds, so repeated runs
// produce byte-identical PCM WAV files without relying on recorded samples.
package main

import (
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
)

const (
	effectRate = 48000
	loopRate   = 32000
	musicTime  = 28.0
	roomTime   = 8.192 // A power-of-two frame count permits exact periodic FFT noise.
)

type audio struct {
	rate    int
	frames  int
	samples []float64 // Interleaved left/right, nominally in [-1, 1].
}

type measurement struct {
	peak float64
	rms  float64
	dc   float64
}

func newAudio(rate int, seconds float64) *audio {
	frames := int(math.Round(seconds * float64(rate)))
	return &audio{rate: rate, frames: frames, samples: make([]float64, frames*2)}
}

func measure(a *audio) (measurement, error) {
	if a == nil || a.rate <= 0 || a.frames <= 0 || len(a.samples) != a.frames*2 {
		return measurement{}, errors.New("invalid stereo audio buffer")
	}
	m, err := scan(a)
	if err != nil {
		return m, err
	}
	if m.peak >= 0.98 {
		return m, fmt.Errorf("peak %.6f exceeds the 0.98 safety ceiling", m.peak)
	}
	return m, nil
}

// scan always retains valid statistics, even when it finds an unsafe peak.
func scan(a *audio) (measurement, error) {
	var m measurement
	var sum, sumSquares float64
	for _, sample := range a.samples {
		if math.IsNaN(sample) || math.IsInf(sample, 0) {
			return m, errors.New("non-finite sample")
		}
		magnitude := math.Abs(sample)
		if magnitude > m.peak {
			m.peak = magnitude
		}
		sum += sample
		sumSquares += sample * sample
	}
	count := float64(len(a.samples))
	m.dc = sum / count
	m.rms = math.Sqrt(sumSquares / count)
	return m, nil
}

func db(amplitude float64) float64 {
	if amplitude <= 1e-15 {
		return -300
	}
	return 20 * math.Log10(amplitude)
}

func fromDB(decibels float64) float64 { return math.Pow(10, decibels/20) }

func removeDC(a *audio) {
	for channel := 0; channel < 2; channel++ {
		var sum float64
		for frame := 0; frame < a.frames; frame++ {
			sum += a.samples[frame*2+channel]
		}
		mean := sum / float64(a.frames)
		for frame := 0; frame < a.frames; frame++ {
			a.samples[frame*2+channel] -= mean
		}
	}
}

func normalizePeak(a *audio, target float64) error {
	m, err := scan(a)
	if err != nil {
		return err
	}
	if m.peak == 0 {
		return errors.New("cannot normalize silence")
	}
	gain := target / m.peak
	for i := range a.samples {
		a.samples[i] *= gain
	}
	return nil
}

func normalizeRMS(a *audio, target, peakCeiling float64) error {
	m, err := scan(a)
	if err != nil {
		return err
	}
	if m.rms == 0 {
		return errors.New("cannot normalize silence")
	}
	gain := target / m.rms
	if m.peak*gain > peakCeiling {
		gain = peakCeiling / m.peak
	}
	for i := range a.samples {
		a.samples[i] *= gain
	}
	return nil
}

// encodePCM16 creates a canonical 44-byte RIFF/WAVE header and interleaved
// signed little-endian PCM. Positive full scale maps to 32767.
func encodePCM16(a *audio) ([]byte, error) {
	if _, err := measure(a); err != nil {
		return nil, err
	}
	dataBytes := len(a.samples) * 2
	result := make([]byte, 44+dataBytes)
	copy(result[0:4], "RIFF")
	binary.LittleEndian.PutUint32(result[4:8], uint32(len(result)-8))
	copy(result[8:12], "WAVE")
	copy(result[12:16], "fmt ")
	binary.LittleEndian.PutUint32(result[16:20], 16)
	binary.LittleEndian.PutUint16(result[20:22], 1) // Integer PCM.
	binary.LittleEndian.PutUint16(result[22:24], 2)
	binary.LittleEndian.PutUint32(result[24:28], uint32(a.rate))
	binary.LittleEndian.PutUint32(result[28:32], uint32(a.rate*4))
	binary.LittleEndian.PutUint16(result[32:34], 4)
	binary.LittleEndian.PutUint16(result[34:36], 16)
	copy(result[36:40], "data")
	binary.LittleEndian.PutUint32(result[40:44], uint32(dataBytes))
	for i, sample := range a.samples {
		value := int32(math.Round(sample * 32767))
		if value < -32768 || value > 32767 {
			return nil, fmt.Errorf("sample %d does not fit signed PCM16", i)
		}
		binary.LittleEndian.PutUint16(result[44+i*2:], uint16(int16(value)))
	}
	return result, nil
}

func validatePCM16(data []byte, rate, frames int) error {
	if len(data) != 44+frames*4 || len(data) < 44 {
		return errors.New("incorrect PCM16 file or data size")
	}
	if string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" ||
		string(data[12:16]) != "fmt " || string(data[36:40]) != "data" {
		return errors.New("invalid RIFF/WAVE layout")
	}
	if binary.LittleEndian.Uint16(data[20:22]) != 1 ||
		binary.LittleEndian.Uint16(data[22:24]) != 2 ||
		binary.LittleEndian.Uint16(data[32:34]) != 4 ||
		binary.LittleEndian.Uint16(data[34:36]) != 16 ||
		binary.LittleEndian.Uint32(data[24:28]) != uint32(rate) ||
		binary.LittleEndian.Uint32(data[40:44]) != uint32(frames*4) {
		return errors.New("WAV is not the requested stereo PCM16 format")
	}
	for offset := 44; offset < len(data); offset += 2 {
		value := int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
		if math.Abs(float64(value)/32767) >= 0.98 {
			return errors.New("quantized sample exceeds the safety ceiling")
		}
	}
	return nil
}

func writeAudio(root, name string, a *audio) error {
	m, err := measure(a)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	data, err := encodePCM16(a)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if err := validatePCM16(data, a.rate, a.frames); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("%-24s %6.3f s  %5d Hz  peak %6.2f dBFS  RMS %6.2f dBFS  DC %+.7f  %7d bytes\n",
		name, float64(a.frames)/float64(a.rate), a.rate, db(m.peak), db(m.rms), m.dc, len(data))
	return nil
}

// random is SplitMix64: small, reproducible, and independent of global state.
type random struct{ state uint64 }

func newRandom(seed uint64) *random { return &random{state: seed} }

func (r *random) next() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func (r *random) unit() float64   { return float64(r.next()>>11) * (1.0 / (1 << 53)) }
func (r *random) signed() float64 { return 2*r.unit() - 1 }

type lowPass struct {
	alpha float64
	y     float64
}

func newLowPass(rate int, cutoff float64) *lowPass {
	dt := 1 / float64(rate)
	rc := 1 / (2 * math.Pi * cutoff)
	return &lowPass{alpha: dt / (rc + dt)}
}

func (f *lowPass) process(x float64) float64 {
	f.y += f.alpha * (x - f.y)
	return f.y
}

type noiseBurst struct {
	delay      float64
	attack     float64
	decay      float64
	amplitude  float64
	lowCutoff  float64
	highCutoff float64
}

func addNoiseBurst(signal []float64, rate int, rng *random, spec noiseBurst) {
	high := newLowPass(rate, spec.highCutoff)
	low := newLowPass(rate, spec.lowCutoff)
	start := int(math.Round(spec.delay * float64(rate)))
	attack := math.Max(spec.attack, 0.00005)
	for i := start; i < len(signal); i++ {
		t := float64(i-start) / float64(rate)
		white := rng.signed()
		bandLimited := high.process(white) - low.process(white)
		envelope := (1 - math.Exp(-t/attack)) * math.Exp(-t/spec.decay)
		signal[i] += spec.amplitude * envelope * bandLimited
	}
}

type modalLayer struct {
	frequency float64
	decay     float64
	amplitude float64
	delay     float64
}

func addModal(signal []float64, rate int, rng *random, layer modalLayer) {
	start := int(math.Round(layer.delay * float64(rate)))
	phase := rng.signed() * 0.22
	// A very close, quieter partial gives the resonance a physical, less sterile
	// quality than an isolated sine while retaining a clear wooden body.
	beatingFrequency := layer.frequency * (1.0025 + 0.0007*rng.unit())
	for i := start; i < len(signal); i++ {
		t := float64(i-start) / float64(rate)
		attack := 1 - math.Exp(-t/0.00022)
		envelope := layer.amplitude * attack * math.Exp(-t/layer.decay)
		primary := math.Sin(2*math.Pi*layer.frequency*t + phase)
		companion := 0.19 * math.Sin(2*math.Pi*beatingFrequency*t-0.35)
		signal[i] += envelope * (primary + companion)
	}
}

func dcBlock(signal []float64, rate int, cutoff float64) {
	low := newLowPass(rate, cutoff)
	var previous float64
	for i, sample := range signal {
		previous = low.process(sample)
		signal[i] = sample - previous
	}
}

type effectSpec struct {
	seconds    float64
	seed       uint64
	pan        float64
	space      float64
	targetPeak float64
	bursts     []noiseBurst
	modes      []modalLayer
}

func synthesizeEffect(spec effectSpec) (*audio, error) {
	rng := newRandom(spec.seed)
	mono := make([]float64, int(math.Round(spec.seconds*effectRate)))
	for _, burst := range spec.bursts {
		addNoiseBurst(mono, effectRate, rng, burst)
	}
	for _, mode := range spec.modes {
		addModal(mono, effectRate, rng, mode)
	}
	dcBlock(mono, effectRate, 32)

	// Normalize before a gentle saturator, rather than slamming a limiter after
	// an arbitrarily loud mix. This rounds only the largest transient tips.
	dry := &audio{rate: effectRate, frames: len(mono), samples: make([]float64, len(mono)*2)}
	for i, sample := range mono {
		dry.samples[i*2] = sample
		dry.samples[i*2+1] = sample
	}
	if err := normalizePeak(dry, 0.82); err != nil {
		return nil, err
	}
	for i := range mono {
		x := dry.samples[i*2]
		mono[i] = math.Tanh(1.16*x) / math.Tanh(1.16)
	}

	a := &audio{rate: effectRate, frames: len(mono), samples: make([]float64, len(mono)*2)}
	leftGain := math.Cos((spec.pan + 1) * math.Pi / 4)
	rightGain := math.Sin((spec.pan + 1) * math.Pi / 4)
	for i, sample := range mono {
		a.samples[i*2] = leftGain * sample
		a.samples[i*2+1] = rightGain * sample
	}

	// Discrete, damped wall and floor returns form a small-room signature. The
	// direct sound remains dominant; later returns alternate sides and darken.
	delays := []float64{0.0067, 0.0109, 0.0163, 0.0247, 0.0331}
	gains := []float64{0.17, 0.135, 0.105, 0.075, 0.052}
	cuts := []float64{5900, 4800, 3900, 3100, 2400}
	for tap, delay := range delays {
		shift := int(math.Round(delay * effectRate))
		if shift >= a.frames {
			continue
		}
		filter := newLowPass(effectRate, cuts[tap])
		for source, sample := range mono {
			destination := source + shift
			if destination >= a.frames {
				break
			}
			damped := filter.process(sample)
			left, right := gains[tap]*0.72, gains[tap]*0.48
			if tap%2 == 1 {
				left, right = right, left
			}
			a.samples[destination*2] += spec.space * left * damped
			a.samples[destination*2+1] += spec.space * right * damped
		}
	}

	// Zero-valued, raised-cosine boundaries prevent an edit click while keeping
	// the initial contact fast and preserving the natural exponential tail.
	fadeIn := int(math.Round(0.00035 * effectRate))
	fadeOut := int(0.012 * effectRate)
	for i := 0; i < fadeIn && i < a.frames; i++ {
		gain := 0.5 - 0.5*math.Cos(math.Pi*float64(i)/float64(fadeIn))
		a.samples[i*2] *= gain
		a.samples[i*2+1] *= gain
	}
	for i := 0; i < fadeOut && i < a.frames; i++ {
		frame := a.frames - 1 - i
		gain := 0.5 - 0.5*math.Cos(math.Pi*float64(i)/float64(fadeOut))
		a.samples[frame*2] *= gain
		a.samples[frame*2+1] *= gain
	}
	// The short boundary fades can change the integral of the initial contact,
	// so remove DC after (not before) all amplitude envelopes have been applied.
	removeDC(a)
	if err := normalizePeak(a, spec.targetPeak); err != nil {
		return nil, err
	}
	return a, nil
}

func effectSpecs() map[string]effectSpec {
	return map[string]effectSpec{
		"racket_soft": {
			seconds: 0.30, seed: 0x1001, pan: -0.08, space: 0.75, targetPeak: 0.46,
			bursts: []noiseBurst{
				{decay: 0.0045, attack: 0.00035, amplitude: 0.34, lowCutoff: 280, highCutoff: 4900},
				{decay: 0.022, attack: 0.0005, amplitude: 0.12, lowCutoff: 90, highCutoff: 1150},
			},
			modes: []modalLayer{
				{frequency: 238, decay: 0.047, amplitude: 0.13},
				{frequency: 465, decay: 0.055, amplitude: 0.24},
				{frequency: 792, decay: 0.037, amplitude: 0.18},
				{frequency: 1260, decay: 0.024, amplitude: 0.12},
				{frequency: 2180, decay: 0.013, amplitude: 0.055},
				{frequency: 3370, decay: 0.007, amplitude: 0.022},
			},
		},
		"racket_drive": {
			seconds: 0.38, seed: 0x1002, pan: 0.06, space: 0.85, targetPeak: 0.64,
			bursts: []noiseBurst{
				{decay: 0.0032, attack: 0.00018, amplitude: 0.46, lowCutoff: 430, highCutoff: 6900},
				{decay: 0.018, attack: 0.0004, amplitude: 0.14, lowCutoff: 100, highCutoff: 1600},
			},
			modes: []modalLayer{
				{frequency: 188, decay: 0.049, amplitude: 0.15},
				{frequency: 392, decay: 0.064, amplitude: 0.23},
				{frequency: 735, decay: 0.050, amplitude: 0.30},
				{frequency: 1190, decay: 0.034, amplitude: 0.23},
				{frequency: 1830, decay: 0.022, amplitude: 0.15},
				{frequency: 2770, decay: 0.013, amplitude: 0.075},
				{frequency: 4180, decay: 0.007, amplitude: 0.030},
			},
		},
		"racket_smash": {
			seconds: 0.52, seed: 0x1003, pan: 0.10, space: 0.95, targetPeak: 0.82,
			bursts: []noiseBurst{
				{decay: 0.0028, attack: 0.00012, amplitude: 0.58, lowCutoff: 570, highCutoff: 8600},
				{decay: 0.014, attack: 0.0003, amplitude: 0.17, lowCutoff: 120, highCutoff: 1900},
			},
			modes: []modalLayer{
				{frequency: 164, decay: 0.043, amplitude: 0.17},
				{frequency: 342, decay: 0.048, amplitude: 0.23},
				{frequency: 688, decay: 0.052, amplitude: 0.32},
				{frequency: 1080, decay: 0.035, amplitude: 0.26},
				{frequency: 1660, decay: 0.024, amplitude: 0.18},
				{frequency: 2480, decay: 0.015, amplitude: 0.115},
				{frequency: 3700, decay: 0.008, amplitude: 0.050},
				{frequency: 5200, decay: 0.005, amplitude: 0.020},
			},
		},
		"table": {
			seconds: 0.44, seed: 0x1004, pan: -0.03, space: 0.90, targetPeak: 0.60,
			bursts: []noiseBurst{
				{decay: 0.0021, attack: 0.0001, amplitude: 0.43, lowCutoff: 620, highCutoff: 7900},
				{decay: 0.008, attack: 0.0002, amplitude: 0.13, lowCutoff: 75, highCutoff: 1450},
			},
			modes: []modalLayer{
				{frequency: 112, decay: 0.088, amplitude: 0.12},
				{frequency: 226, decay: 0.074, amplitude: 0.17},
				{frequency: 478, decay: 0.056, amplitude: 0.23},
				{frequency: 925, decay: 0.040, amplitude: 0.25},
				{frequency: 1420, decay: 0.027, amplitude: 0.17},
				{frequency: 2210, decay: 0.017, amplitude: 0.10},
				{frequency: 3180, decay: 0.010, amplitude: 0.045},
			},
		},
		"net": {
			seconds: 0.42, seed: 0x1005, pan: 0.02, space: 0.65, targetPeak: 0.36,
			bursts: []noiseBurst{
				{decay: 0.036, attack: 0.0035, amplitude: 0.25, lowCutoff: 460, highCutoff: 4700},
				{delay: 0.021, decay: 0.021, attack: 0.0018, amplitude: 0.16, lowCutoff: 650, highCutoff: 4200},
				{delay: 0.049, decay: 0.017, attack: 0.0014, amplitude: 0.11, lowCutoff: 720, highCutoff: 3900},
				{delay: 0.083, decay: 0.013, attack: 0.0012, amplitude: 0.065, lowCutoff: 800, highCutoff: 3500},
			},
			modes: []modalLayer{
				{frequency: 176, decay: 0.054, amplitude: 0.035},
				{frequency: 410, decay: 0.075, amplitude: 0.060},
				{frequency: 690, decay: 0.049, amplitude: 0.052},
				{frequency: 1150, decay: 0.032, amplitude: 0.032},
			},
		},
		"click": {
			seconds: 0.14, seed: 0x1006, pan: 0, space: 0.35, targetPeak: 0.26,
			bursts: []noiseBurst{
				{decay: 0.0018, attack: 0.00018, amplitude: 0.16, lowCutoff: 760, highCutoff: 5700},
			},
			modes: []modalLayer{
				{frequency: 620, decay: 0.013, amplitude: 0.12},
				{frequency: 1180, decay: 0.010, amplitude: 0.085},
				{frequency: 2040, decay: 0.006, amplitude: 0.035},
			},
		},
	}
}

func midi(note float64) float64 { return 440 * math.Pow(2, (note-69)/12) }

func loopFrequency(frequency float64) float64 {
	return math.Round(frequency*musicTime) / musicTime
}

func positiveMod(value, modulus float64) float64 {
	result := math.Mod(value, modulus)
	if result < 0 {
		result += modulus
	}
	return result
}

// chordEnvelope overlaps neighboring chords with complementary sin^2/cos^2
// crossfades. The first/last chord crossfade straddles the loop boundary.
func chordEnvelope(t, start, end, crossfade float64) float64 {
	activeStart := start - crossfade/2
	activeLength := end - start + crossfade
	position := positiveMod(t-activeStart, musicTime)
	if position >= activeLength {
		return 0
	}
	if position < crossfade {
		phase := (math.Pi / 2) * position / crossfade
		sine := math.Sin(phase)
		return sine * sine
	}
	if position > activeLength-crossfade {
		phase := (math.Pi / 2) * (activeLength - position) / crossfade
		sine := math.Sin(phase)
		return sine * sine
	}
	return 1
}

type pluck struct {
	time      float64
	note      float64
	amplitude float64
	pan       float64
}

func addMusicPluck(a *audio, event pluck) {
	frequency := loopFrequency(midi(event.note))
	leftGain := math.Cos((event.pan + 1) * math.Pi / 4)
	rightGain := math.Sin((event.pan + 1) * math.Pi / 4)
	for frame := 0; frame < a.frames; frame++ {
		t := float64(frame) / float64(a.rate)
		age := positiveMod(t-event.time, musicTime)
		envelope := (1 - math.Exp(-age/0.018)) * math.Exp(-age/1.85)
		if envelope < 1e-10 {
			continue
		}
		phase := 2 * math.Pi * frequency * age
		body := math.Sin(phase) * math.Exp(-age/3.8)
		body += 0.19 * math.Sin(2*phase+0.18) * math.Exp(-age/0.72)
		body += 0.045 * math.Sin(3*phase+0.42) * math.Exp(-age/0.34)
		sample := event.amplitude * envelope * body
		a.samples[frame*2] += leftGain * sample
		a.samples[frame*2+1] += rightGain * sample
	}
}

// addCircularAmbience uses wrap-around delays, so even the ambient tail at the
// end is exactly the tail that belongs at the beginning of the next pass.
func addCircularAmbience(a *audio) {
	dry := append([]float64(nil), a.samples...)
	rng := newRandom(0x5a17c0de)
	for tap := 0; tap < 56; tap++ {
		delaySeconds := 0.027 + 4.35*rng.unit()
		delay := int(math.Round(delaySeconds * float64(a.rate)))
		gain := 0.028 * math.Exp(-delaySeconds/3.6)
		pan := rng.signed()
		leftGain := math.Cos((pan+1)*math.Pi/4) * gain
		rightGain := math.Sin((pan+1)*math.Pi/4) * gain
		cross := 0.18 + 0.12*rng.unit()
		for frame := 0; frame < a.frames; frame++ {
			source := frame - delay
			if source < 0 {
				source += a.frames
			}
			left := dry[source*2]
			right := dry[source*2+1]
			a.samples[frame*2] += leftGain * (left + cross*right)
			a.samples[frame*2+1] += rightGain * (right + cross*left)
		}
	}
}

func synthesizeMusic() (*audio, error) {
	a := newAudio(loopRate, musicTime)
	chords := [][]float64{
		{50, 57, 61, 64, 66}, // Dmaj9: warm, open starting voicing.
		{47, 54, 57, 61, 64}, // Bm9(add11), sharing four upper colors.
		{43, 50, 54, 57, 59}, // Gmaj9.
		{45, 52, 57, 59, 62}, // Asus2(add4), resolving gently to D.
	}
	const bar = musicTime / 4
	const crossfade = 1.8
	for chordIndex, chord := range chords {
		start := float64(chordIndex) * bar
		end := start + bar
		for voice, note := range chord {
			baseFrequency := midi(note)
			frequencyA := loopFrequency(baseFrequency * 0.9992)
			frequencyB := loopFrequency(baseFrequency * 1.0008)
			phase := 0.37*float64(voice) + 0.19*float64(chordIndex)
			pan := -0.52 + 1.04*float64(voice)/float64(len(chord)-1)
			leftGain := math.Cos((pan+1)*math.Pi/4) * 0.052
			rightGain := math.Sin((pan+1)*math.Pi/4) * 0.052
			for frame := 0; frame < a.frames; frame++ {
				t := float64(frame) / float64(a.rate)
				envelope := chordEnvelope(t, start, end, crossfade)
				if envelope == 0 {
					continue
				}
				// Integer-cycle LFOs and quantized oscillators keep both value and
				// musical phase continuous when the 28-second file repeats.
				breath := 0.965 + 0.035*math.Sin(2*math.Pi*float64(chordIndex+1)*t/musicTime+phase)
				phaseA := 2*math.Pi*frequencyA*t + phase
				phaseB := 2*math.Pi*frequencyB*t + phase + 0.31
				waveA := math.Sin(phaseA) + 0.13*math.Sin(2*phaseA+0.2) + 0.032*math.Sin(3*phaseA+0.4)
				waveB := math.Sin(phaseB) + 0.10*math.Sin(2*phaseB+0.5)
				sample := envelope * breath * (0.68*waveA + 0.32*waveB)
				a.samples[frame*2] += leftGain * sample
				a.samples[frame*2+1] += rightGain * sample
			}
		}
	}

	// One unobtrusive plucked chord tone per harmony; no drums or lead melody.
	plucks := []pluck{
		{time: 1.65, note: 62, amplitude: 0.050, pan: -0.24},
		{time: 9.05, note: 57, amplitude: 0.044, pan: 0.22},
		{time: 16.20, note: 59, amplitude: 0.046, pan: -0.12},
		{time: 23.10, note: 57, amplitude: 0.040, pan: 0.18},
	}
	for _, event := range plucks {
		addMusicPluck(a, event)
	}
	addCircularAmbience(a)
	removeDC(a)
	if err := normalizeRMS(a, fromDB(-24), 0.34); err != nil {
		return nil, err
	}
	return a, nil
}

// fft is an iterative radix-2 transform. It is used only by the offline asset
// generator; room noise is filtered in the frequency domain to be truly cyclic.
func fft(values []complex128, inverse bool) error {
	n := len(values)
	if n == 0 || n&(n-1) != 0 {
		return errors.New("FFT length must be a power of two")
	}
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			values[i], values[j] = values[j], values[i]
		}
	}
	sign := -1.0
	if inverse {
		sign = 1
	}
	for length := 2; length <= n; length <<= 1 {
		root := cmplx.Rect(1, sign*2*math.Pi/float64(length))
		for start := 0; start < n; start += length {
			factor := complex(1.0, 0)
			for j := 0; j < length/2; j++ {
				even := values[start+j]
				odd := values[start+j+length/2] * factor
				values[start+j] = even + odd
				values[start+j+length/2] = even - odd
				factor *= root
			}
		}
	}
	if inverse {
		scale := complex(float64(n), 0)
		for i := range values {
			values[i] /= scale
		}
	}
	return nil
}

func coloredRoomNoise(frames, rate int, seed uint64) ([]float64, error) {
	rng := newRandom(seed)
	spectrum := make([]complex128, frames)
	for i := range spectrum {
		spectrum[i] = complex(rng.signed(), 0)
	}
	if err := fft(spectrum, false); err != nil {
		return nil, err
	}
	for bin := 0; bin <= frames/2; bin++ {
		frequency := float64(bin) * float64(rate) / float64(frames)
		// No DC or narrow tones: broad, dark air with a gentle low-frequency
		// cutoff and a smooth fourth-order high-frequency roll-off.
		highPass := frequency * frequency / (frequency*frequency + 48*48)
		lowPass := 1 / math.Sqrt(1+math.Pow(frequency/2500, 4))
		warmth := 1 / math.Sqrt(1+math.Pow(frequency/760, 2))
		response := highPass * lowPass * warmth
		spectrum[bin] *= complex(response, 0)
		if bin > 0 && bin < frames/2 {
			spectrum[frames-bin] *= complex(response, 0)
		}
	}
	if err := fft(spectrum, true); err != nil {
		return nil, err
	}
	result := make([]float64, frames)
	for i, value := range spectrum {
		result[i] = real(value)
	}
	return result, nil
}

func synthesizeRoom() (*audio, error) {
	a := newAudio(loopRate, roomTime)
	middle, err := coloredRoomNoise(a.frames, a.rate, 0xdecaf01)
	if err != nil {
		return nil, err
	}
	side, err := coloredRoomNoise(a.frames, a.rate, 0xdecaf02)
	if err != nil {
		return nil, err
	}
	for frame := 0; frame < a.frames; frame++ {
		a.samples[frame*2] = middle[frame] + 0.55*side[frame]
		a.samples[frame*2+1] = middle[frame] - 0.55*side[frame]
	}
	removeDC(a)
	if err := normalizeRMS(a, fromDB(-42), 0.12); err != nil {
		return nil, err
	}
	return a, nil
}

func run(output string) error {
	specs := effectSpecs()
	names := []string{"racket_soft", "racket_drive", "racket_smash", "table", "net", "click"}
	for _, name := range names {
		a, err := synthesizeEffect(specs[name])
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if err := writeAudio(output, filepath.Join("enhanced", name+".wav"), a); err != nil {
			return err
		}
	}
	room, err := synthesizeRoom()
	if err != nil {
		return fmt.Errorf("room: %w", err)
	}
	if err := writeAudio(output, "room.wav", room); err != nil {
		return err
	}
	music, err := synthesizeMusic()
	if err != nil {
		return fmt.Errorf("music: %w", err)
	}
	if err := writeAudio(output, "music.wav", music); err != nil {
		return err
	}
	return nil
}

func main() {
	output := flag.String("out", "assets/audio", "audio output directory, relative to the repository root by default")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/generate-audio [-out assets/audio]")
		os.Exit(2)
	}
	if err := run(*output); err != nil {
		fmt.Fprintln(os.Stderr, "generate-audio:", err)
		os.Exit(1)
	}
}
