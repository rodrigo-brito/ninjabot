package stream

import (
	talib "ta-lib.github.io/go"

	"github.com/rodrigo-brito/ninjabot/model"
)

// RSI is the relative strength index with Wilder smoothing.
type RSI struct{ feed }

// NewRSI creates a relative strength index. Like talib, a period below 2
// always yields zero.
func NewRSI(period int) *RSI {
	lookback, err := core.RSILookback(period)
	return &RSI{newFeed(1, 1, lookback, err, openLine(func(h []float64) (*talib.RSIStream, float64, error) {
		return core.RSIOpen(h, period)
	}))}
}

func (r *RSI) Update(v float64) float64  { return r.update([3]float64{v})[0] }
func (r *RSI) Preview(v float64) float64 { return r.preview([3]float64{v})[0] }
func (r *RSI) Value() float64            { return r.values[0] }
func (r *RSI) Ready() bool               { return r.ready() }
func (r *RSI) Warmup() int               { return r.warmup() }
func (r *RSI) Reset()                    { r.reset() }

// MACD is the moving average convergence divergence. Its outputs are the
// MACD line, the signal line and the histogram.
type MACD struct{ feed }

// NewMACD creates a MACD. Like talib, the fast and slow periods are swapped
// when given in the wrong order.
func NewMACD(fastPeriod, slowPeriod, signalPeriod int) *MACD {
	lookback, err := core.MACDLookback(fastPeriod, slowPeriod, signalPeriod)
	return &MACD{newFeed(1, 3, lookback, err, openTriple(func(h []float64) (*talib.MACDStream, float64, float64, float64, error) {
		return core.MACDOpen(h, fastPeriod, slowPeriod, signalPeriod)
	}))}
}

func (m *MACD) Outputs() []string { return []string{"macd", "signal", "hist"} }

// UpdateValue adds the close of a new bar.
func (m *MACD) UpdateValue(v float64) []float64 {
	values := m.update([3]float64{v})
	return values[:]
}

func (m *MACD) Update(c *model.Candle) []float64 { return m.UpdateValue(c.Close) }

func (m *MACD) Preview(c *model.Candle) []float64 {
	values := m.preview([3]float64{c.Close})
	return values[:]
}

func (m *MACD) Values() []float64 {
	values := m.values
	return values[:]
}
func (m *MACD) Ready() bool { return m.ready() }
func (m *MACD) Warmup() int { return m.warmup() }
func (m *MACD) Reset()      { m.reset() }

// Stoch is the slow stochastic oscillator with simple moving averages. Its
// outputs are %K and %D.
type Stoch struct{ feed }

type stochStep struct{ s *talib.STOCHStream }

func (s stochStep) update(in [3]float64) ([3]float64, error) {
	k, d, err := s.s.Update(in[0], in[1], in[2])
	return [3]float64{k, d}, err
}

func (s stochStep) peek(in [3]float64) ([3]float64, error) {
	k, d, err := s.s.Peek(in[0], in[1], in[2])
	return [3]float64{k, d}, err
}

// NewStoch creates a slow stochastic: the fast %K over fastK bars, smoothed
// by a simple average of slowK bars, and %D, its simple average of slowD bars.
func NewStoch(fastK, slowK, slowD int) *Stoch {
	lookback, err := core.STOCHLookback(fastK, slowK, talib.MATypeSMA, slowD, talib.MATypeSMA)
	return &Stoch{newFeed(3, 2, lookback, err, func(h [3][]float64) (stepper, [3]float64, error) {
		s, k, d, err := core.STOCHOpen(h[0], h[1], h[2], fastK, slowK, talib.MATypeSMA, slowD, talib.MATypeSMA)
		return stochStep{s}, [3]float64{k, d}, err
	})}
}

func (s *Stoch) Outputs() []string { return []string{"k", "d"} }

func (s *Stoch) Update(c *model.Candle) []float64 {
	values := s.update([3]float64{c.High, c.Low, c.Close})
	return values[:2]
}

func (s *Stoch) Preview(c *model.Candle) []float64 {
	values := s.preview([3]float64{c.High, c.Low, c.Close})
	return values[:2]
}

func (s *Stoch) Values() []float64 {
	values := s.values
	return values[:2]
}
func (s *Stoch) Ready() bool { return s.ready() }
func (s *Stoch) Warmup() int { return s.warmup() }
func (s *Stoch) Reset()      { s.reset() }

// CCI is the commodity channel index over the typical price.
type CCI struct{ feed }

// NewCCI creates a commodity channel index. Period must be positive; like
// talib, a period of one always yields zero.
func NewCCI(period int) *CCI {
	if period < 1 {
		panic("stream: CCI period must be positive")
	}
	lookback, err := core.CCILookback(period)
	return &CCI{newFeed(3, 1, lookback, err, openCandle(func(high, low, close []float64) (*talib.CCIStream, float64, error) {
		return core.CCIOpen(high, low, close, period)
	}))}
}

func (c *CCI) Update(candle *model.Candle) float64 {
	return c.update([3]float64{candle.High, candle.Low, candle.Close})[0]
}

func (c *CCI) Preview(candle *model.Candle) float64 {
	return c.preview([3]float64{candle.High, candle.Low, candle.Close})[0]
}

func (c *CCI) Value() float64 { return c.values[0] }
func (c *CCI) Ready() bool    { return c.ready() }
func (c *CCI) Warmup() int    { return c.warmup() }
func (c *CCI) Reset()         { c.reset() }

// WillR is the Williams %R: where the close sits in the range of the last
// period bars, from 0 (highest) to -100 (lowest).
type WillR struct{ feed }

// NewWillR creates a Williams %R. Period must be positive.
func NewWillR(period int) *WillR {
	if period < 1 {
		panic("stream: WillR period must be positive")
	}
	lookback, err := core.WILLRLookback(period)
	return &WillR{newFeed(3, 1, lookback, err, openCandle(func(high, low, close []float64) (*talib.WILLRStream, float64, error) {
		return core.WILLROpen(high, low, close, period)
	}))}
}

func (w *WillR) Update(candle *model.Candle) float64 {
	return w.update([3]float64{candle.High, candle.Low, candle.Close})[0]
}

func (w *WillR) Preview(candle *model.Candle) float64 {
	return w.preview([3]float64{candle.High, candle.Low, candle.Close})[0]
}

func (w *WillR) Value() float64 { return w.values[0] }
func (w *WillR) Ready() bool    { return w.ready() }
func (w *WillR) Warmup() int    { return w.warmup() }
func (w *WillR) Reset()         { w.reset() }
