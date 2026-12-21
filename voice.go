package mixer

// setSpeed takes a finite, non-negative speed; zero means 1.
func (v *voice) setSpeed(speed float32) {
	if speed == 0 {
		speed = 1
	}
	v.speed = float64(clamp(speed, 1./16, 16))
	v.ratio = v.speed * v.pitch.value
}

// fadeStep is the change per frame of a fade of the given length.
func (m *Mixer) fadeStep(seconds float32) float64 {
	return 1 / max(1, float64(min(60, seconds))*float64(m.format.Rate))
}

// stop releases a voice. An authored fade keeps it among the mixed voices,
// where it counts with the level it still has, and frees it at the end.
// Repeating a Stop never makes the fade longer.
func (m *Mixer) stop(v *voice, fade float32) {
	if fade <= 0 {
		if v.swellStep < 0 {
			return
		}
		fade = v.FadeOut
	}
	if fade <= 0 || v.envelope == 0 && !v.active || v.swell == 0 {
		v.stopping = true
		v.active = false
		return
	}
	if step := -v.swell * m.fadeStep(fade); v.swellStep >= 0 || step < v.swellStep {
		v.swellStep = step
	}
}

// faded advances an authored fade by one frame and reports its end.
func (v *voice) faded() bool {
	v.swell += v.swellStep
	if v.swell >= 1 {
		v.swell, v.swellStep = 1, 0
	}
	// The last step can land a rounding error above zero.
	return v.swellStep < 0 && v.swell < -v.swellStep/2
}

// cubic reads the clip between frames through a Catmull-Rom spline.
func (v *voice) cubic(channel int) float32 {
	i := int(v.phase)
	t := float32(v.phase - float64(i))
	x0, x1, x2, x3 := v.at(i-1, channel), v.at(i, channel), v.at(i+1, channel), v.at(i+2, channel)
	return x1 + .5*t*(x2-x0+t*(2*x0-5*x1+4*x2-x3+t*(3*(x1-x2)+x3-x0)))
}

// at reads one frame near the cursor, across the loop point.
func (v *voice) at(i, channel int) float32 {
	c := v.Clip
	if span := c.LoopEnd - c.LoopStart; c.LoopEnd > 0 {
		if i >= c.LoopEnd {
			i = c.LoopStart + (i-c.LoopEnd)%span
		} else if i < c.LoopStart && v.looped {
			i += span
		}
	}
	i = min(max(i, 0), len(c.PCM)/c.Channels-1)
	return c.PCM[i*c.Channels+min(channel, c.Channels-1)]
}

// feed sends one frame to the reverb of the voice's room. A level change, and
// the move to another room, take the few milliseconds of a voice fade.
func (m *Mixer) feed(v *voice, j int, l, r float32) {
	goal := v.sendLevel
	if v.sendRoom != v.room {
		if goal = 0; v.send == 0 {
			v.sendRoom, goal = v.room, v.sendLevel
		}
	}
	if v.send < goal {
		v.send = min(goal, v.send+m.fade)
	} else if v.send > goal {
		v.send = max(goal, v.send-m.fade)
	}
	to := m.reverbs[v.sendRoom]
	if to == nil || v.send == 0 {
		return
	}
	if v.Spatial {
		l = .5*l + .5*r
		r = l
	}
	g := v.send * v.envelope * float32(v.swell)
	to.in[2*j] += l * g
	to.in[2*j+1] += r * g
	to.fed = true
}
