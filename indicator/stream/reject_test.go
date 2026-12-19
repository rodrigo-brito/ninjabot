package stream

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rodrigo-brito/ninjabot/model"
)

// rejectAt are the bars before which a NaN bar is fed: one during warmup,
// one after the stream opened.
var rejectAt = map[int]bool{3: true, 80: true}

func TestRejectNonFinite_Line(t *testing.T) {
	values := split(randomCandles(200, 7)).close
	for name, open := range map[string]func() Line{
		"SMA": func() Line { return NewSMA(14) }, "EMA": func() Line { return NewEMA(14) },
		"RSI": func() Line { return NewRSI(14) }, "Max": func() Line { return NewMax(14) },
		"Min": func() Line { return NewMin(14) }, "Variance": func() Line { return NewVariance(14) },
		"StdDev": func() Line { return NewStdDev(14, 2) },
	} {
		clean, fed := open(), open()
		for i, v := range values {
			if rejectAt[i] {
				value := fed.Value()
				for _, bad := range []float64{math.NaN(), math.Inf(1)} {
					require.True(t, math.IsNaN(fed.Preview(bad)), name)
					require.True(t, math.IsNaN(fed.Update(bad)), name)
				}
				require.Equal(t, value, fed.Value(), name)
			}
			require.Equal(t, clean.Update(v), fed.Update(v), "%s bar %d", name, i)
			require.Equal(t, clean.Ready(), fed.Ready(), "%s bar %d", name, i)
		}
	}
}

// badCandles spoil each input some indicator reads.
func badCandles(c model.Candle) []model.Candle {
	bad := []model.Candle{c, c, c, c}
	bad[0].Close = math.NaN()
	bad[1].High = math.Inf(1)
	bad[2].Low = math.NaN()
	bad[3].Volume = math.NaN()
	return bad
}

// ignores reports whether the spoiled field of c is not an input of the indicator.
func ignores(name string, c model.Candle) bool {
	switch name {
	case "OBV":
		return math.IsNaN(c.High) || math.IsNaN(c.Low) || math.IsInf(c.High, 0) || math.IsInf(c.Low, 0)
	case "MACD", "BB", "BBEMA":
		return !math.IsNaN(c.Close)
	default:
		return math.IsNaN(c.Volume)
	}
}

func TestRejectNonFinite_Bar(t *testing.T) {
	candles := randomCandles(200, 7)
	for name, open := range map[string]func() Bar{
		"ATR": func() Bar { return NewATR(14) }, "OBV": func() Bar { return NewOBV() },
		"CCI": func() Bar { return NewCCI(14) }, "WillR": func() Bar { return NewWillR(14) },
		"SuperTrend": func() Bar { return NewSuperTrend(10, 3) },
	} {
		clean, fed := open(), open()
		for i := range candles {
			if rejectAt[i] {
				value := fed.Value()
				for _, bad := range badCandles(candles[i]) {
					if !ignores(name, bad) {
						require.True(t, math.IsNaN(fed.Preview(&bad)), name)
						require.True(t, math.IsNaN(fed.Update(&bad)), name)
					}
				}
				require.Equal(t, value, fed.Value(), name)
			}
			require.Equal(t, clean.Update(&candles[i]), fed.Update(&candles[i]), "%s bar %d", name, i)
			require.Equal(t, clean.Ready(), fed.Ready(), "%s bar %d", name, i)
		}
	}
}

func TestRejectNonFinite_Multi(t *testing.T) {
	candles := randomCandles(200, 7)
	for name, open := range map[string]func() Multi{
		"MACD": func() Multi { return NewMACD(12, 26, 9) }, "Stoch": func() Multi { return NewStoch(14, 3, 3) },
		"BB": func() Multi { return NewBB(20, 2) }, "BBEMA": func() Multi { return NewBBEMA(20, 2) },
	} {
		clean, fed := open(), open()
		for i := range candles {
			if rejectAt[i] {
				values := append([]float64(nil), fed.Values()...)
				for _, bad := range badCandles(candles[i]) {
					if ignores(name, bad) {
						continue
					}
					for _, v := range fed.Preview(&bad) {
						require.True(t, math.IsNaN(v), name)
					}
					for _, v := range fed.Update(&bad) {
						require.True(t, math.IsNaN(v), name)
					}
				}
				require.Equal(t, values, fed.Values(), name)
			}
			require.Equal(t, clean.Update(&candles[i]), fed.Update(&candles[i]), "%s bar %d", name, i)
			require.Equal(t, clean.Ready(), fed.Ready(), "%s bar %d", name, i)
		}
	}
}

func TestResetDuringWarmup(t *testing.T) {
	candles := randomCandles(100, 9)
	for name, open := range map[string]func() Multi{
		"MACD": func() Multi { return NewMACD(12, 26, 9) }, "BB": func() Multi { return NewBB(20, 2) },
	} {
		clean, reused := open(), open()
		for i := 0; i < 5; i++ {
			reused.Update(&candles[i])
		}
		reused.Reset()
		for i := range candles {
			require.Equal(t, clean.Update(&candles[i]), reused.Update(&candles[i]), "%s bar %d", name, i)
		}
	}
}
