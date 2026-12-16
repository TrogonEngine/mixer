package mixer

import (
	"math"
	"testing"

	a "github.com/trogonengine/core/contracts/audio"
)

func TestAuthoredFades(t *testing.T) {
	for _, rate := range []int{16000, 48000} {
		m := New(a.Format{Rate: rate, Channels: 2}, 2)
		c := play(1, a.SFX, tone(0))
		c.Sound.FadeIn, c.Sound.FadeOut = .5, .25
		m.Submit(c)
		b := make([]float32, 2*rate)
		m.Render(b)
		for _, at := range []float64{.1, .25, .4} {
			if got := float64(b[2*int(at*float64(rate))]); math.Abs(got-.25*at/.5) > 1e-4 {
				t.Errorf("%d Hz: fade in at %g s: %g", rate, at, got)
			}
		}
		if b[rate+4] != .25 {
			t.Error("fade in did not end", b[rate+4])
		}
		// A Stop sent every block must not stretch the fade.
		step := rate / 50
		var out []float32
		for range 15 {
			m.Submit(a.Command{Kind: a.Stop, ID: 1})
			m.Render(b[:2*step])
			out = append(out, b[:2*step]...)
			if len(out) == 2*step && !m.Audible(1) {
				t.Error("a fading sound is still mixed")
			}
		}
		if got := float64(out[2*int(.125*float64(rate))]); math.Abs(got-.125) > 1e-3 {
			t.Errorf("%d Hz: half way out at %g", rate, got)
		}
		end := int(.25 * float64(rate))
		if out[2*(end-2)] == 0 || out[2*(end+1)] != 0 || m.voices[0].Clip != nil {
			t.Errorf("%d Hz: fade out did not end on time", rate)
		}
	}
}

func TestStopOverridesFade(t *testing.T) {
	m := New(stereo, 2)
	b := make([]float32, 2*480)
	c := play(1, a.SFX, tone(0))
	c.Sound.FadeOut = 10
	m.Submit(c)
	m.Render(b)
	m.Submit(a.Command{Kind: a.Stop, ID: 1})
	m.Render(b)
	m.Submit(a.Command{Kind: a.Stop, ID: 1, Sound: a.Sound{FadeOut: .01}})
	m.Render(b)
	m.Render(b)
	if m.voices[0].Clip != nil {
		t.Fatal("a faster stop did not win")
	}
	// The end of a fade reaches a stolen voice too, and a voice that never
	// sounded just goes.
	m = New(stereo, 1)
	m.Submit(c)
	m.Render(b)
	loud := play(2, a.SFX, tone(0))
	loud.Sound.Priority = 1
	m.Submit(a.Command{Kind: a.Stop, ID: 1, Sound: a.Sound{FadeOut: .1}})
	m.Submit(loud)
	for range 12 {
		m.Render(b)
	}
	if m.voices[0].Clip != nil || m.voices[1].Clip == nil {
		t.Fatal("stolen voice outlived its fade")
	}
	m.Submit(c)
	m.Submit(a.Command{Kind: a.Stop, ID: 1})
	m.Render(b)
	if m.voices[0].Clip != nil {
		t.Fatal("silent voice fades")
	}
}

// frequency measures a tone by the phase it gains over the buffer.
func frequency(x []float32, near float64, rate int) float64 {
	phase := func(x []float32) float64 {
		var s, c float64
		for i, v := range x {
			w := .5 - .5*math.Cos(2*math.Pi*float64(i)/float64(len(x)))
			sin, cos := math.Sincos(2 * math.Pi * near * float64(i) / float64(rate))
			s, c = s-float64(v)*w*sin, c+float64(v)*w*cos
		}
		return math.Atan2(s, c)
	}
	hop := len(x) / 4
	turn := phase(x[hop:3*hop]) - phase(x[:2*hop]) - 2*math.Pi*near*float64(hop)/float64(rate)
	return near + math.Remainder(turn, 2*math.Pi)*float64(rate)/(2*math.Pi*float64(hop))
}

func TestSpeedPitch(t *testing.T) {
	const source = 44100
	for _, rate := range []int{16000, 44100, 48000} {
		for _, speed := range []float32{.25, .5, 1, 1.0594631, 1.5, 4} {
			for _, streamed := range []bool{false, true} {
				clip := &a.Clip{Format: a.Format{Rate: source, Channels: 1}, PCM: sine(441, .25, source, source), LoopEnd: source}
				if streamed {
					s, err := NewStream(clip.Format)
					if err != nil {
						t.Fatal(err)
					}
					copy(s.data, sine(441, .25, source, len(s.data)))
					s.write.Store(uint64(len(s.data)))
					clip = &a.Clip{Stream: s}
				}
				m := New(a.Format{Rate: rate, Channels: 2}, 1)
				c := play(1, a.SFX, clip)
				c.Sound.Speed = speed
				m.Submit(c)
				b := make([]float32, rate) // half a second
				m.Render(b[:rate/8*2])
				m.Render(b)
				x := make([]float32, rate/2)
				for i := range x {
					x[i] = b[2*i]
				}
				want := 441 * float64(speed)
				cents := 1200 * math.Log2(frequency(x, want, rate)/want)
				if math.IsNaN(cents) || math.Abs(cents) > .1 {
					t.Errorf("%d Hz, speed %g, stream %v: off by %.3f cents", rate, speed, streamed, cents)
				}
				if got := amplitude(x, want, rate); math.Abs(got-.25) > .005 {
					t.Errorf("%d Hz, speed %g, stream %v: amplitude %.4f", rate, speed, streamed, got)
				}
			}
		}
	}
}

// Half speed lands on and between frames. The spline passes through the
// samples, is exact for a parabola and continues across the loop point.
func TestSpeedInterpolation(t *testing.T) {
	m := New(stereo, 1)
	const n = 64
	clip := &a.Clip{Format: a.Format{Rate: 48000, Channels: 1}, PCM: make([]float32, n), LoopEnd: n}
	at := func(x float64) float64 { return .4 * math.Sin(2*math.Pi*x/n) }
	for i := range clip.PCM {
		clip.PCM[i] = float32(at(float64(i)))
	}
	c := play(1, a.SFX, clip)
	c.Sound.Speed = .5
	m.Submit(c)
	b := make([]float32, 2*1024)
	m.Render(b)
	for i := 256; i < 1024; i++ {
		if got := float64(b[2*i]); math.Abs(got-at(float64(i)/2)) > 2e-5 {
			t.Fatalf("frame %d: %g, want %g", i, got, at(float64(i)/2))
		}
	}
	v := voice{Sound: a.Sound{Clip: &a.Clip{Format: a.Format{Rate: 1, Channels: 2}, PCM: []float32{0, 5, 1, 5, 4, 5, 9, 5}}}, phase: 1.5}
	if l, r := v.cubic(0), v.cubic(1); l != 2.25 || r != 5 {
		t.Fatal(l, r)
	}
}

// Move retunes a running sound, and zero means the clip's own speed.
func TestMoveSpeedAndSend(t *testing.T) {
	m := New(stereo, 1)
	c := play(1, a.SFX, tone(0))
	c.Sound.Speed, c.Sound.Send = 100, .5
	m.Submit(c)
	b := make([]float32, 2*480)
	m.Render(b)
	if v := &m.voices[0]; v.speed != 16 || v.phase != 480*16-4800 {
		t.Fatal("clamped speed", v.speed, v.phase)
	}
	c.Kind, c.Sound.Speed, c.Sound.Send = a.Move, 0, .25
	m.Submit(c)
	m.Render(b)
	if v := &m.voices[0]; v.speed != 1 || v.phase != 480*17-4800 || v.Send != .25 {
		t.Fatal("moved", v.speed, v.phase, v.Send)
	}
}

// A fade keeps its length in seconds when the device rate changes under it.
func TestFadeAcrossRateChange(t *testing.T) {
	m := New(stereo, 1)
	c := play(1, a.SFX, tone(0))
	c.Sound.FadeIn = 1
	m.Submit(c)
	m.Render(make([]float32, 2*12000))
	if err := m.SetRate(8000); err != nil {
		t.Fatal(err)
	}
	b := make([]float32, 2*4000)
	m.Render(b)
	if got := float64(b[len(b)-1]); math.Abs(got-.75*.25) > 1e-4 {
		t.Fatal("three quarters in at", got)
	}
}
