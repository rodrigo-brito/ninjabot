package stream

import talib "ta-lib.github.io/go"

// Max is the highest value of the last period values.
type Max struct{ feed }

// Min is the lowest value of the last period values.
type Min struct{ feed }

// NewMax creates a rolling maximum. Like talib, a period below 2 always
// yields zero.
func NewMax(period int) *Max {
	lookback, err := core.MAXLookback(period)
	return &Max{newFeed(1, 1, lookback, err, openLine(func(h []float64) (*talib.MAXStream, float64, error) {
		return core.MAXOpen(h, period)
	}))}
}

// NewMin creates a rolling minimum. Like talib, a period below 2 always
// yields zero.
func NewMin(period int) *Min {
	lookback, err := core.MINLookback(period)
	return &Min{newFeed(1, 1, lookback, err, openLine(func(h []float64) (*talib.MINStream, float64, error) {
		return core.MINOpen(h, period)
	}))}
}

func (m *Max) Update(v float64) float64  { return m.update([3]float64{v})[0] }
func (m *Max) Preview(v float64) float64 { return m.preview([3]float64{v})[0] }
func (m *Max) Value() float64            { return m.values[0] }
func (m *Max) Ready() bool               { return m.ready() }
func (m *Max) Warmup() int               { return m.warmup() }
func (m *Max) Reset()                    { m.reset() }

func (m *Min) Update(v float64) float64  { return m.update([3]float64{v})[0] }
func (m *Min) Preview(v float64) float64 { return m.preview([3]float64{v})[0] }
func (m *Min) Value() float64            { return m.values[0] }
func (m *Min) Ready() bool               { return m.ready() }
func (m *Min) Warmup() int               { return m.warmup() }
func (m *Min) Reset()                    { m.reset() }
