package indicator

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	talib "ta-lib.github.io/go"
)

// Sample OHLCV series shared by every wrapper test. The series is long enough
// (100 bars) for the Hilbert Transform indicators, which need a large warmup.
var (
	sampleOpen   = sampleSeries(0.0)
	sampleHigh   = sampleSeries(1.0)
	sampleLow    = sampleSeries(-1.0)
	sampleClose  = sampleSeries(0.5)
	sampleVolume = sampleVolumes()
	samplePeriod = samplePeriods()
)

const sampleSize = 100

// sampleSeries builds a deterministic oscillating price series shifted by
// offset, so that high > close > open > low holds on every bar.
func sampleSeries(offset float64) []float64 {
	values := make([]float64, sampleSize)
	for i := range values {
		values[i] = 100 + 10*math.Sin(float64(i)/5) + float64(i)/4 + offset
	}
	return values
}

func sampleVolumes() []float64 {
	values := make([]float64, sampleSize)
	for i := range values {
		values[i] = 1000 + 300*math.Cos(float64(i)/3)
	}
	return values
}

// samplePeriods feeds MaVp, which takes a per-bar period.
func samplePeriods() []float64 {
	values := make([]float64, sampleSize)
	for i := range values {
		values[i] = float64(2 + i%4)
	}
	return values
}

var tc = talib.NewCore()

// wantN runs a TA-Lib call over the sample bars and puts each value at its
// bar, zero before the first one, as the wrappers return them.
func wantN(k int, call func(o [][]float64) (talib.OutRange, error)) [][]float64 {
	raw := make([][]float64, k)
	for i := range raw {
		raw[i] = make([]float64, sampleSize)
	}
	r, err := call(raw)
	if err != nil {
		panic(err)
	}
	res := make([][]float64, k)
	for i := range res {
		res[i] = make([]float64, sampleSize)
		for j := 0; j < r.NBElement; j++ {
			res[i][r.BegIdx+j] = raw[i][j]
		}
	}
	return res
}

func want1(call func(o [][]float64) (talib.OutRange, error)) []float64 { return wantN(1, call)[0] }

// wantInts is wantN for the functions whose outputs are bar indices.
func wantInts(k int, call func(o [][]int32) (talib.OutRange, error)) [][]float64 {
	raw := make([][]int32, k)
	for i := range raw {
		raw[i] = make([]int32, sampleSize)
	}
	r, err := call(raw)
	if err != nil {
		panic(err)
	}
	res := make([][]float64, k)
	for i := range res {
		res[i] = make([]float64, sampleSize)
		for j := 0; j < r.NBElement; j++ {
			res[i][r.BegIdx+j] = float64(raw[i][j])
		}
	}
	return res
}

// oneSeries asserts that a wrapper returning a single series delegates to the
// expected TA-Lib function.
func oneSeries(t *testing.T, got, want []float64) {
	t.Helper()
	require.Len(t, got, len(sampleClose))
	require.Equal(t, want, got)
}

func TestTalibWrappersSingleSeries(t *testing.T) {
	tests := []struct {
		name string
		got  func() []float64
		want func() []float64
	}{
		// Overlap studies
		{"DEMA", func() []float64 { return DEMA(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.DEMA(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"EMA", func() []float64 { return EMA(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.EMA(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"HTTrendline", func() []float64 { return HTTrendline(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) {
				return tc.HT_TRENDLINE(0, sampleSize-1, sampleClose, o[0])
			})
		}},
		{"KAMA", func() []float64 { return KAMA(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.KAMA(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"MA", func() []float64 { return MA(sampleClose, 3, TypeSMA) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) {
				return tc.MA(0, sampleSize-1, sampleClose, 3, talib.MATypeSMA, o[0])
			})
		}},
		{"MaVp", func() []float64 { return MaVp(sampleClose, samplePeriod, 2, 5, TypeSMA) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.MAVP(0, sampleSize-1, sampleClose, samplePeriod, 2, 5, talib.MATypeSMA, o[0])
				})
			}},
		{"MidPoint", func() []float64 { return MidPoint(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.MIDPOINT(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"MidPrice", func() []float64 { return MidPrice(sampleHigh, sampleLow, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.MIDPRICE(0, sampleSize-1, sampleHigh, sampleLow, 3, o[0])
				})
			}},
		{"SAR", func() []float64 { return SAR(sampleHigh, sampleLow, 0.02, 0.2) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.SAR(0, sampleSize-1, sampleHigh, sampleLow, 0.02, 0.2, o[0])
				})
			}},
		{"SARExt", func() []float64 { return SARExt(sampleHigh, sampleLow, 0, 0, 0.02, 0.02, 0.2, 0.02, 0.02, 0.2) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.SAREXT(0, sampleSize-1, sampleHigh, sampleLow, 0, 0, 0.02, 0.02, 0.2, 0.02, 0.02, 0.2, o[0])
				})
			}},
		{"SMA", func() []float64 { return SMA(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.SMA(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"T3", func() []float64 { return T3(sampleClose, 3, 0.7) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.T3(0, sampleSize-1, sampleClose, 3, 0.7, o[0]) })
		}},
		{"TEMA", func() []float64 { return TEMA(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.TEMA(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"TRIMA", func() []float64 { return TRIMA(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.TRIMA(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"WMA", func() []float64 { return WMA(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.WMA(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},

		// Momentum indicators
		{"ADX", func() []float64 { return ADX(sampleHigh, sampleLow, sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.ADX(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 3, o[0])
				})
			}},
		{"ADXR", func() []float64 { return ADXR(sampleHigh, sampleLow, sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.ADXR(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 3, o[0])
				})
			}},
		{"APO", func() []float64 { return APO(sampleClose, 3, 6, TypeSMA) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.APO(0, sampleSize-1, sampleClose, 3, 6, talib.MATypeSMA, o[0])
				})
			}},
		{"AroonOsc", func() []float64 { return AroonOsc(sampleHigh, sampleLow, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.AROONOSC(0, sampleSize-1, sampleHigh, sampleLow, 3, o[0])
				})
			}},
		{"BOP", func() []float64 { return BOP(sampleOpen, sampleHigh, sampleLow, sampleClose) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.BOP(0, sampleSize-1, sampleOpen, sampleHigh, sampleLow, sampleClose, o[0])
				})
			}},
		{"CMO", func() []float64 { return CMO(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.CMO(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"CCI", func() []float64 { return CCI(sampleHigh, sampleLow, sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.CCI(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 3, o[0])
				})
			}},
		{"DX", func() []float64 { return DX(sampleHigh, sampleLow, sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.DX(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 3, o[0])
				})
			}},
		{"MinusDI", func() []float64 { return MinusDI(sampleHigh, sampleLow, sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.MINUS_DI(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 3, o[0])
				})
			}},
		{"MinusDM", func() []float64 { return MinusDM(sampleHigh, sampleLow, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.MINUS_DM(0, sampleSize-1, sampleHigh, sampleLow, 3, o[0])
				})
			}},
		{"MFI", func() []float64 { return MFI(sampleHigh, sampleLow, sampleClose, sampleVolume, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.MFI(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, sampleVolume, 3, o[0])
				})
			}},
		{"Momentum", func() []float64 { return Momentum(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.MOM(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"PlusDI", func() []float64 { return PlusDI(sampleHigh, sampleLow, sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.PLUS_DI(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 3, o[0])
				})
			}},
		{"PlusDM", func() []float64 { return PlusDM(sampleHigh, sampleLow, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.PLUS_DM(0, sampleSize-1, sampleHigh, sampleLow, 3, o[0])
				})
			}},
		{"PPO", func() []float64 { return PPO(sampleClose, 3, 6, TypeSMA) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.PPO(0, sampleSize-1, sampleClose, 3, 6, talib.MATypeSMA, o[0])
				})
			}},
		{"ROCP", func() []float64 { return ROCP(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.ROCP(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"ROC", func() []float64 { return ROC(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.ROC(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"ROCR", func() []float64 { return ROCR(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.ROCR(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"ROCR100", func() []float64 { return ROCR100(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.ROCR100(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"RSI", func() []float64 { return RSI(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.RSI(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"Trix", func() []float64 { return Trix(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.TRIX(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"UltOsc", func() []float64 { return UltOsc(sampleHigh, sampleLow, sampleClose, 2, 3, 4) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.ULTOSC(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 2, 3, 4, o[0])
				})
			}},
		{"WilliamsR", func() []float64 { return WilliamsR(sampleHigh, sampleLow, sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.WILLR(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 3, o[0])
				})
			}},

		// Volume indicators
		{"Ad", func() []float64 { return Ad(sampleHigh, sampleLow, sampleClose, sampleVolume) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.AD(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, sampleVolume, o[0])
				})
			}},
		{"AdOsc", func() []float64 { return AdOsc(sampleHigh, sampleLow, sampleClose, sampleVolume, 3, 6) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.ADOSC(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, sampleVolume, 3, 6, o[0])
				})
			}},
		{"OBV", func() []float64 { return OBV(sampleClose, sampleVolume) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.OBV(0, sampleSize-1, sampleClose, sampleVolume, o[0])
				})
			}},

		// Volatility indicators
		{"ATR", func() []float64 { return ATR(sampleHigh, sampleLow, sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.ATR(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 3, o[0])
				})
			}},
		{"NATR", func() []float64 { return NATR(sampleHigh, sampleLow, sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.NATR(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 3, o[0])
				})
			}},
		{"TRANGE", func() []float64 { return TRANGE(sampleHigh, sampleLow, sampleClose) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.TRANGE(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, o[0])
				})
			}},

		// Price transforms
		{"AvgPrice", func() []float64 { return AvgPrice(sampleOpen, sampleHigh, sampleLow, sampleClose) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.AVGPRICE(0, sampleSize-1, sampleOpen, sampleHigh, sampleLow, sampleClose, o[0])
				})
			}},
		{"MedPrice", func() []float64 { return MedPrice(sampleHigh, sampleLow) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.MEDPRICE(0, sampleSize-1, sampleHigh, sampleLow, o[0])
				})
			}},
		{"TypPrice", func() []float64 { return TypPrice(sampleHigh, sampleLow, sampleClose) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.TYPPRICE(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, o[0])
				})
			}},
		{"WCLPrice", func() []float64 { return WCLPrice(sampleHigh, sampleLow, sampleClose) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.WCLPRICE(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, o[0])
				})
			}},

		// Cycle indicators
		{"HTDcPeriod", func() []float64 { return HTDcPeriod(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.HT_DCPERIOD(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"HTDcPhase", func() []float64 { return HTDcPhase(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.HT_DCPHASE(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"HTTrendMode", func() []float64 { return HTTrendMode(sampleClose) }, func() []float64 {
			return wantInts(1, func(o [][]int32) (talib.OutRange, error) { return tc.HT_TRENDMODE(0, sampleSize-1, sampleClose, o[0]) })[0]
		}},

		// Statistic functions
		{"Beta", func() []float64 { return Beta(sampleClose, sampleOpen, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.BETA(0, sampleSize-1, sampleClose, sampleOpen, 3, o[0])
				})
			}},
		{"Correl", func() []float64 { return Correl(sampleClose, sampleOpen, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.CORREL(0, sampleSize-1, sampleClose, sampleOpen, 3, o[0])
				})
			}},
		{"LinearReg", func() []float64 { return LinearReg(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) {
				return tc.LINEARREG(0, sampleSize-1, sampleClose, 3, o[0])
			})
		}},
		{"LinearRegAngle", func() []float64 { return LinearRegAngle(sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.LINEARREG_ANGLE(0, sampleSize-1, sampleClose, 3, o[0])
				})
			}},
		{"LinearRegIntercept", func() []float64 { return LinearRegIntercept(sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.LINEARREG_INTERCEPT(0, sampleSize-1, sampleClose, 3, o[0])
				})
			}},
		{"LinearRegSlope", func() []float64 { return LinearRegSlope(sampleClose, 3) },
			func() []float64 {
				return want1(func(o [][]float64) (talib.OutRange, error) {
					return tc.LINEARREG_SLOPE(0, sampleSize-1, sampleClose, 3, o[0])
				})
			}},
		{"StdDev", func() []float64 { return StdDev(sampleClose, 3, 1) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) {
				return tc.STDDEV(0, sampleSize-1, sampleClose, 3, 1, o[0])
			})
		}},
		{"TSF", func() []float64 { return TSF(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.TSF(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"Var", func() []float64 { return Var(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.VAR(0, sampleSize-1, sampleClose, 3, 1, o[0]) })
		}},

		// Math transforms
		{"Acos", func() []float64 { return Acos(sampleUnit()) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.ACOS(0, sampleSize-1, sampleUnit(), o[0]) })
		}},
		{"Asin", func() []float64 { return Asin(sampleUnit()) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.ASIN(0, sampleSize-1, sampleUnit(), o[0]) })
		}},
		{"Atan", func() []float64 { return Atan(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.ATAN(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"Ceil", func() []float64 { return Ceil(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.CEIL(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"Cos", func() []float64 { return Cos(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.COS(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"Cosh", func() []float64 { return Cosh(sampleUnit()) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.COSH(0, sampleSize-1, sampleUnit(), o[0]) })
		}},
		{"Exp", func() []float64 { return Exp(sampleUnit()) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.EXP(0, sampleSize-1, sampleUnit(), o[0]) })
		}},
		{"Floor", func() []float64 { return Floor(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.FLOOR(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"Ln", func() []float64 { return Ln(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.LN(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"Log10", func() []float64 { return Log10(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.LOG10(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"Sin", func() []float64 { return Sin(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.SIN(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"Sinh", func() []float64 { return Sinh(sampleUnit()) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.SINH(0, sampleSize-1, sampleUnit(), o[0]) })
		}},
		{"Sqrt", func() []float64 { return Sqrt(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.SQRT(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"Tan", func() []float64 { return Tan(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.TAN(0, sampleSize-1, sampleClose, o[0]) })
		}},
		{"Tanh", func() []float64 { return Tanh(sampleClose) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.TANH(0, sampleSize-1, sampleClose, o[0]) })
		}},

		// Math operators
		{"Add", func() []float64 { return Add(sampleHigh, sampleLow) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) {
				return tc.ADD(0, sampleSize-1, sampleHigh, sampleLow, o[0])
			})
		}},
		{"Div", func() []float64 { return Div(sampleHigh, sampleLow) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) {
				return tc.DIV(0, sampleSize-1, sampleHigh, sampleLow, o[0])
			})
		}},
		{"Max", func() []float64 { return Max(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.MAX(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"MaxIndex", func() []float64 { return MaxIndex(sampleClose, 3) }, func() []float64 {
			return wantInts(1, func(o [][]int32) (talib.OutRange, error) { return tc.MAXINDEX(0, sampleSize-1, sampleClose, 3, o[0]) })[0]
		}},
		{"Min", func() []float64 { return Min(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.MIN(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
		{"MinIndex", func() []float64 { return MinIndex(sampleClose, 3) }, func() []float64 {
			return wantInts(1, func(o [][]int32) (talib.OutRange, error) { return tc.MININDEX(0, sampleSize-1, sampleClose, 3, o[0]) })[0]
		}},
		{"Mult", func() []float64 { return Mult(sampleHigh, sampleLow) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) {
				return tc.MULT(0, sampleSize-1, sampleHigh, sampleLow, o[0])
			})
		}},
		{"Sub", func() []float64 { return Sub(sampleHigh, sampleLow) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) {
				return tc.SUB(0, sampleSize-1, sampleHigh, sampleLow, o[0])
			})
		}},
		{"Sum", func() []float64 { return Sum(sampleClose, 3) }, func() []float64 {
			return want1(func(o [][]float64) (talib.OutRange, error) { return tc.SUM(0, sampleSize-1, sampleClose, 3, o[0]) })
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oneSeries(t, tt.got(), tt.want())
		})
	}
}

func TestTalibWrappersMultiSeries(t *testing.T) {
	t.Run("BB returns upper, middle and lower bands", func(t *testing.T) {
		upper, middle, lower := BB(sampleClose, 5, 2, TypeSMA)
		want := wantN(3, func(o [][]float64) (talib.OutRange, error) {
			return tc.BBANDS(0, sampleSize-1, sampleClose, 5, 2, 2, talib.MATypeSMA, o[0], o[1], o[2])
		})
		wantUpper, wantMiddle, wantLower := want[0], want[1], want[2]

		require.Equal(t, wantUpper, upper)
		require.Equal(t, wantMiddle, middle)
		require.Equal(t, wantLower, lower)
		require.Greater(t, upper[len(upper)-1], lower[len(lower)-1])
	})

	t.Run("MAMA", func(t *testing.T) {
		mama, fama := MAMA(sampleClose, 0.5, 0.05)
		want := wantN(2, func(o [][]float64) (talib.OutRange, error) {
			return tc.MAMA(0, sampleSize-1, sampleClose, 0.5, 0.05, o[0], o[1])
		})
		wantMama, wantFama := want[0], want[1]

		require.Equal(t, wantMama, mama)
		require.Equal(t, wantFama, fama)
	})

	t.Run("Aroon", func(t *testing.T) {
		down, up := Aroon(sampleHigh, sampleLow, 3)
		want := wantN(2, func(o [][]float64) (talib.OutRange, error) {
			return tc.AROON(0, sampleSize-1, sampleHigh, sampleLow, 3, o[0], o[1])
		})
		wantDown, wantUp := want[0], want[1]

		require.Equal(t, wantDown, down)
		require.Equal(t, wantUp, up)
	})

	t.Run("MACD", func(t *testing.T) {
		macd, signal, hist := MACD(sampleClose, 3, 6, 3)
		want := wantN(3, func(o [][]float64) (talib.OutRange, error) {
			return tc.MACD(0, sampleSize-1, sampleClose, 3, 6, 3, o[0], o[1], o[2])
		})
		wantMACD, wantSignal, wantHist := want[0], want[1], want[2]

		require.Equal(t, wantMACD, macd)
		require.Equal(t, wantSignal, signal)
		require.Equal(t, wantHist, hist)
	})

	t.Run("MACDExt", func(t *testing.T) {
		macd, signal, hist := MACDExt(sampleClose, 3, TypeSMA, 6, TypeSMA, 3, TypeSMA)
		want := wantN(3, func(o [][]float64) (talib.OutRange, error) {
			return tc.MACDEXT(0, sampleSize-1, sampleClose, 3, talib.MATypeSMA, 6, talib.MATypeSMA, 3, talib.MATypeSMA, o[0], o[1], o[2])
		})
		wantMACD, wantSignal, wantHist := want[0], want[1], want[2]

		require.Equal(t, wantMACD, macd)
		require.Equal(t, wantSignal, signal)
		require.Equal(t, wantHist, hist)
	})

	t.Run("MACDFix", func(t *testing.T) {
		macd, signal, hist := MACDFix(sampleClose, 3)
		want := wantN(3, func(o [][]float64) (talib.OutRange, error) {
			return tc.MACDFIX(0, sampleSize-1, sampleClose, 3, o[0], o[1], o[2])
		})
		wantMACD, wantSignal, wantHist := want[0], want[1], want[2]

		require.Equal(t, wantMACD, macd)
		require.Equal(t, wantSignal, signal)
		require.Equal(t, wantHist, hist)
	})

	t.Run("Stoch", func(t *testing.T) {
		slowK, slowD := Stoch(sampleHigh, sampleLow, sampleClose, 5, 3, TypeSMA, 3, TypeSMA)
		want := wantN(2, func(o [][]float64) (talib.OutRange, error) {
			return tc.STOCH(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 5, 3, talib.MATypeSMA, 3, talib.MATypeSMA, o[0], o[1])
		})
		wantK, wantD := want[0], want[1]

		require.Equal(t, wantK, slowK)
		require.Equal(t, wantD, slowD)
	})

	t.Run("StochF", func(t *testing.T) {
		fastK, fastD := StochF(sampleHigh, sampleLow, sampleClose, 5, 3, TypeSMA)
		want := wantN(2, func(o [][]float64) (talib.OutRange, error) {
			return tc.STOCHF(0, sampleSize-1, sampleHigh, sampleLow, sampleClose, 5, 3, talib.MATypeSMA, o[0], o[1])
		})
		wantK, wantD := want[0], want[1]

		require.Equal(t, wantK, fastK)
		require.Equal(t, wantD, fastD)
	})

	t.Run("StochRSI", func(t *testing.T) {
		fastK, fastD := StochRSI(sampleClose, 5, 5, 3, TypeSMA)
		want := wantN(2, func(o [][]float64) (talib.OutRange, error) {
			return tc.STOCHRSI(0, sampleSize-1, sampleClose, 5, 5, 3, talib.MATypeSMA, o[0], o[1])
		})
		wantK, wantD := want[0], want[1]

		require.Equal(t, wantK, fastK)
		require.Equal(t, wantD, fastD)
	})

	t.Run("HTPhasor", func(t *testing.T) {
		inPhase, quadrature := HTPhasor(sampleClose)
		want := wantN(2, func(o [][]float64) (talib.OutRange, error) {
			return tc.HT_PHASOR(0, sampleSize-1, sampleClose, o[0], o[1])
		})
		wantInPhase, wantQuadrature := want[0], want[1]

		require.Equal(t, wantInPhase, inPhase)
		require.Equal(t, wantQuadrature, quadrature)
	})

	t.Run("HTSine", func(t *testing.T) {
		sine, leadSine := HTSine(sampleClose)
		want := wantN(2, func(o [][]float64) (talib.OutRange, error) {
			return tc.HT_SINE(0, sampleSize-1, sampleClose, o[0], o[1])
		})
		wantSine, wantLeadSine := want[0], want[1]

		require.Equal(t, wantSine, sine)
		require.Equal(t, wantLeadSine, leadSine)
	})

	t.Run("MinMax", func(t *testing.T) {
		min, max := MinMax(sampleClose, 3)
		want := wantN(2, func(o [][]float64) (talib.OutRange, error) {
			return tc.MINMAX(0, sampleSize-1, sampleClose, 3, o[0], o[1])
		})
		wantMin, wantMax := want[0], want[1]

		require.Equal(t, wantMin, min)
		require.Equal(t, wantMax, max)
	})

	t.Run("MinMaxIndex", func(t *testing.T) {
		minIdx, maxIdx := MinMaxIndex(sampleClose, 3)
		want := wantInts(2, func(o [][]int32) (talib.OutRange, error) {
			return tc.MINMAXINDEX(0, sampleSize-1, sampleClose, 3, o[0], o[1])
		})
		wantMin, wantMax := want[0], want[1]

		require.Equal(t, wantMin, minIdx)
		require.Equal(t, wantMax, maxIdx)
	})
}

// sampleUnit returns the close series normalized to [-1, 1], required by the
// inverse trigonometric wrappers.
func sampleUnit() []float64 {
	values := make([]float64, len(sampleClose))
	for i, v := range sampleClose {
		values[i] = v/200 - 0.5
	}
	return values
}
