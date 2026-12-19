package stream

import talib "ta-lib.github.io/go"

// SMA is the simple moving average of the last period values.
type SMA struct{ feed }

// NewSMA creates a simple moving average. Period must be positive.
func NewSMA(period int) *SMA {
	if period < 1 {
		panic("stream: SMA period must be positive")
	}
	lookback, err := core.SMALookback(period)
	return &SMA{newFeed(1, 1, lookback, err, openLine(func(h []float64) (*talib.SMAStream, float64, error) {
		return core.SMAOpen(h, period)
	}))}
}

func (s *SMA) Update(v float64) float64  { return s.update([3]float64{v})[0] }
func (s *SMA) Preview(v float64) float64 { return s.preview([3]float64{v})[0] }
func (s *SMA) Value() float64            { return s.values[0] }
func (s *SMA) Ready() bool               { return s.ready() }
func (s *SMA) Warmup() int               { return s.warmup() }
func (s *SMA) Reset()                    { s.reset() }

// EMA is the exponential moving average, seeded with the simple average of
// the first period values.
type EMA struct{ feed }

// NewEMA creates an exponential moving average with the usual smoothing
// factor 2/(period+1). Period must be positive.
func NewEMA(period int) *EMA {
	if period < 1 {
		panic("stream: EMA period must be positive")
	}
	lookback, err := core.EMALookback(period)
	return &EMA{newFeed(1, 1, lookback, err, openLine(func(h []float64) (*talib.EMAStream, float64, error) {
		return core.EMAOpen(h, period)
	}))}
}

func (e *EMA) Update(v float64) float64  { return e.update([3]float64{v})[0] }
func (e *EMA) Preview(v float64) float64 { return e.preview([3]float64{v})[0] }
func (e *EMA) Value() float64            { return e.values[0] }
func (e *EMA) Ready() bool               { return e.ready() }
func (e *EMA) Warmup() int               { return e.warmup() }
func (e *EMA) Reset()                    { e.reset() }
