package main

import "math"

// BS.1770 双声道 K 加权。每 100 毫秒累积一次能量，保留四段组成 400 毫秒的分析窗。
type loudnessMeter struct {
	shelf, highpass [5]float64
	state           [2][4]float64
	energy          float64
	ring            [4]float64
	step, n, blocks int
	windows         []float64
}

func newMeter(rate int) *loudnessMeter {
	if rate < 8000 {
		return nil
	}
	k := math.Tan(math.Pi * 1681.974450955532 / float64(rate))
	q := k / .7071752369554193
	h := math.Pow(10, 3.99984385397/20)
	b := math.Pow(h, .499666774155)
	norm := 1 + k*k + q
	m := &loudnessMeter{step: rate / 10}
	m.shelf = [5]float64{(h + b*q + k*k) / norm, 2 * (k*k - h) / norm, (h - b*q + k*k) / norm, 2 * (k*k - 1) / norm, (1 - q + k*k) / norm}
	k = math.Tan(math.Pi * 38.13547087613982 / float64(rate))
	q = k / .5003270373253953
	norm = 1 + q + k*k
	m.highpass = [5]float64{1, -2, 1, 2 * (k*k - 1) / norm, (1 - q + k*k) / norm}
	return m
}
func (m *loudnessMeter) feed(buf []float32) {
	if m == nil {
		return
	}
	a, b := m.shelf, m.highpass
	for i, x := range buf {
		z := &m.state[i&1]
		v := float64(x)
		y := v*a[0] + z[0]
		z[0], z[1] = v*a[1]-y*a[3]+z[1], v*a[2]-y*a[4]
		f := y + z[2]
		z[2], z[3] = -2*y-f*b[3]+z[3], y-f*b[4]
		m.energy += f * f
		m.n++
		if m.n == 2*m.step {
			m.ring[m.blocks%4] = m.energy / float64(4*m.step)
			m.n, m.energy = 0, 0
			m.blocks++
			if m.blocks >= 4 {
				avg := m.ring[0] + m.ring[1] + m.ring[2] + m.ring[3]
				if avg >= math.Pow(10, (-70+.691)/10) {
					m.windows = append(m.windows, avg)
				}
			}
		}
	}
}
func (m *loudnessMeter) integrated() float64 {
	if m == nil || len(m.windows) == 0 {
		return math.Inf(-1)
	}
	var total float64
	for _, e := range m.windows {
		total += e
	}
	gate := total / float64(len(m.windows)) * .1
	total = 0
	n := 0
	for _, e := range m.windows {
		if e >= gate {
			total += e
			n++
		}
	}
	if n == 0 {
		return math.Inf(-1)
	}
	return -.691 + 10*math.Log10(total/float64(n))
}
func attenuation(lufs float64) float32 {
	if lufs > -14 {
		return float32(math.Pow(10, (-14-lufs)/20))
	}
	return 1
}
func (a *player) gainFor(t *track) float32 {
	if a.normalize && t != nil {
		if t.hasGain {
			return float32(math.Pow(10, t.replay/20))
		}
		if t.measured {
			return attenuation(t.loudness)
		}
	}
	return 1
}
func (a *player) applyLevel() { setGain(a.gainFor(a.current()), !a.playing) }
