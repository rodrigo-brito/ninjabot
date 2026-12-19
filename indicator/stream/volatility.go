package stream

import (
	"math"

	talib "ta-lib.github.io/go"

	"github.com/rodrigo-brito/ninjabot/model"
)

// ATR is the average true range with Wilder smoothing.
type ATR struct{ feed }

// NewATR creates an average true range. A period of one yields the true
// range; a period below one always yields zero.
func NewATR(period int) *ATR {
	lookback, err := core.ATRLookback(period)
	return &ATR{newFeed(3, 1, lookback, err, openCandle(func(high, low, close []float64) (*talib.ATRStream, float64, error) {
		return core.ATROpen(high, low, close, period)
	}))}
}

func (a *ATR) Update(c *model.Candle) float64 { return a.update([3]float64{c.High, c.Low, c.Close})[0] }
func (a *ATR) Preview(c *model.Candle) float64 {
	return a.preview([3]float64{c.High, c.Low, c.Close})[0]
}
func (a *ATR) Value() float64 { return a.values[0] }
func (a *ATR) Ready() bool    { return a.ready() }
func (a *ATR) Warmup() int    { return a.warmup() }
func (a *ATR) Reset()         { a.reset() }

// Variance is the population variance of the last period values.
type Variance struct{ feed }

// NewVariance creates a rolling population variance.
func NewVariance(period int) *Variance {
	if period < 1 {
		panic("stream: variance period must be positive")
	}
	lookback, err := core.VARLookback(period, 1)
	return &Variance{newFeed(1, 1, lookback, err, openLine(func(h []float64) (*talib.VARStream, float64, error) {
		return core.VAROpen(h, period, 1)
	}))}
}

func (v *Variance) Update(x float64) float64  { return v.update([3]float64{x})[0] }
func (v *Variance) Preview(x float64) float64 { return v.preview([3]float64{x})[0] }
func (v *Variance) Value() float64            { return v.values[0] }
func (v *Variance) Ready() bool               { return v.ready() }
func (v *Variance) Warmup() int               { return v.warmup() }
func (v *Variance) Reset()                    { v.reset() }

// StdDev is the population standard deviation of the last period values,
// scaled by a number of deviations. Like talib, a period below 2 always
// yields zero.
type StdDev struct{ feed }

// NewStdDev creates a rolling standard deviation times deviations.
func NewStdDev(period int, deviations float64) *StdDev {
	lookback, err := core.STDDEVLookback(period, deviations)
	return &StdDev{newFeed(1, 1, lookback, err, openLine(func(h []float64) (*talib.STDDEVStream, float64, error) {
		return core.STDDEVOpen(h, period, deviations)
	}))}
}

func (s *StdDev) Update(x float64) float64  { return s.update([3]float64{x})[0] }
func (s *StdDev) Preview(x float64) float64 { return s.preview([3]float64{x})[0] }
func (s *StdDev) Value() float64            { return s.values[0] }
func (s *StdDev) Ready() bool               { return s.ready() }
func (s *StdDev) Warmup() int               { return s.warmup() }
func (s *StdDev) Reset()                    { s.reset() }

// BB is the Bollinger Bands over the close: a simple moving average and the
// bands deviations standard deviations above and below it. Its outputs are
// the upper, middle and lower bands. Like talib, a period below 2 always
// yields zero.
type BB struct{ feed }

// NewBB creates Bollinger Bands with a simple moving average.
func NewBB(period int, deviations float64) *BB { return newBB(period, deviations, talib.MATypeSMA) }

// NewBBEMA creates Bollinger Bands whose middle band is an exponential
// moving average.
func NewBBEMA(period int, deviations float64) *BB { return newBB(period, deviations, talib.MATypeEMA) }

func newBB(period int, deviations float64, maType talib.MAType) *BB {
	lookback, err := core.BBANDSLookback(period, deviations, deviations, maType)
	return &BB{newFeed(1, 3, lookback, err, openTriple(func(h []float64) (*talib.BBANDSStream, float64, float64, float64, error) {
		return core.BBANDSOpen(h, period, deviations, deviations, maType)
	}))}
}

func (b *BB) Outputs() []string { return []string{"upper", "middle", "lower"} }

// UpdateValue adds the value of a new bar.
func (b *BB) UpdateValue(v float64) []float64 {
	values := b.update([3]float64{v})
	return values[:]
}

func (b *BB) Update(c *model.Candle) []float64 { return b.UpdateValue(c.Close) }

func (b *BB) Preview(c *model.Candle) []float64 {
	values := b.preview([3]float64{c.Close})
	return values[:]
}

func (b *BB) Values() []float64 {
	values := b.values
	return values[:]
}
func (b *BB) Ready() bool { return b.ready() }
func (b *BB) Warmup() int { return b.warmup() }
func (b *BB) Reset()      { b.reset() }

// SuperTrend follows the trend with ATR bands around the median price. It
// reproduces indicator.SuperTrend.
type SuperTrend struct {
	atr                    ATR
	factor                 float64
	count                  int
	previousClose          float64
	finalUpper, finalLower float64
	value                  float64
}

// NewSuperTrend creates a SuperTrend with an ATR of atrPeriod bars.
func NewSuperTrend(atrPeriod int, factor float64) *SuperTrend {
	return &SuperTrend{atr: *NewATR(atrPeriod), factor: factor}
}

// next returns the bands and the value with c as the next bar, given its ATR.
func (s *SuperTrend) next(c *model.Candle, atr float64) (finalUpper, finalLower, value float64) {
	if s.count == 0 {
		return 0, 0, 0
	}
	basicUpper := (c.High+c.Low)/2.0 + atr*s.factor
	basicLower := (c.High+c.Low)/2.0 - atr*s.factor

	finalUpper = s.finalUpper
	if basicUpper < s.finalUpper || s.previousClose > s.finalUpper {
		finalUpper = basicUpper
	}
	finalLower = s.finalLower
	if basicLower > s.finalLower || s.previousClose < s.finalLower {
		finalLower = basicLower
	}

	if s.finalUpper == s.value {
		if c.Close > finalUpper {
			value = finalLower
		} else {
			value = finalUpper
		}
	} else {
		if c.Close < finalLower {
			value = finalUpper
		} else {
			value = finalLower
		}
	}
	return finalUpper, finalLower, value
}

func (s *SuperTrend) Update(c *model.Candle) float64 {
	atr := s.atr.Update(c)
	if math.IsNaN(atr) {
		return atr
	}
	finalUpper, finalLower, value := s.next(c, atr)
	s.count++
	s.previousClose = c.Close
	s.finalUpper, s.finalLower, s.value = finalUpper, finalLower, value
	return value
}

func (s *SuperTrend) Preview(c *model.Candle) float64 {
	atr := s.atr.Preview(c)
	if math.IsNaN(atr) {
		return atr
	}
	_, _, value := s.next(c, atr)
	return value
}

func (s *SuperTrend) Value() float64 { return s.value }
func (s *SuperTrend) Ready() bool    { return s.atr.Ready() }
func (s *SuperTrend) Warmup() int    { return s.atr.Warmup() }

func (s *SuperTrend) Reset() {
	s.atr.Reset()
	s.count, s.previousClose, s.finalUpper, s.finalLower, s.value = 0, 0, 0, 0, 0
}
