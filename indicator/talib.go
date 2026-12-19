package indicator

import talib "ta-lib.github.io/go"

// MaType selects the moving average of the functions that take one.
type MaType = talib.MAType

// Kinds of moving averages
const (
	TypeSMA   = talib.MATypeSMA
	TypeEMA   = talib.MATypeEMA
	TypeWMA   = talib.MATypeWMA
	TypeDEMA  = talib.MATypeDEMA
	TypeTEMA  = talib.MATypeTEMA
	TypeTRIMA = talib.MATypeTRIMA
	TypeKAMA  = talib.MATypeKAMA
	TypeMAMA  = talib.MATypeMAMA
	TypeT3MA  = talib.MATypeT3
)

// core is read-only once created, so every goroutine can share it.
var core = talib.NewCore()

// align moves the values TA-Lib wrote at the start of each output to the bars
// they belong to and zeroes the bars before the first one, so every output has
// one value per input bar, zero while the indicator is not ready. An error
// (an invalid parameter, inputs of different lengths) leaves every output zero.
func align(r talib.OutRange, err error, outs ...[]float64) {
	for _, out := range outs {
		if err != nil {
			clear(out)
			continue
		}
		copy(out[r.BegIdx:], out[:r.NBElement])
		clear(out[:r.BegIdx])
	}
}

func alignInts(r talib.OutRange, err error, in []int32) []float64 {
	out := make([]float64, len(in))
	if err != nil {
		return out
	}
	for i := 0; i < r.NBElement; i++ {
		out[r.BegIdx+i] = float64(in[i])
	}
	return out
}

func outputs(n int) ([]float64, []float64, []float64) {
	return make([]float64, n), make([]float64, n), make([]float64, n)
}

// BB - Bollinger Bands
func BB(input []float64, period int, deviation float64, maType MaType) ([]float64, []float64, []float64) {
	upper, middle, lower := outputs(len(input))
	r, err := core.BBANDS(0, len(input)-1, input, period, deviation, deviation, maType, upper, middle, lower)
	align(r, err, upper, middle, lower)
	return upper, middle, lower
}

// DEMA - double exponential moving average
func DEMA(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.DEMA(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// EMA - exponential moving average
func EMA(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.EMA(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

func HTTrendline(input []float64) []float64 {
	out := make([]float64, len(input))
	r, err := core.HT_TRENDLINE(0, len(input)-1, input, out)
	align(r, err, out)
	return out
}

// KAMA - Kaufman Adaptive Moving Average
func KAMA(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.KAMA(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// MA - moving average
func MA(input []float64, period int, maType MaType) []float64 {
	out := make([]float64, len(input))
	r, err := core.MA(0, len(input)-1, input, period, maType, out)
	align(r, err, out)
	return out
}

// MAMA - moving average convergence/divergence
func MAMA(input []float64, fastLimit float64, slowLimit float64) ([]float64, []float64) {
	mama, fama := make([]float64, len(input)), make([]float64, len(input))
	r, err := core.MAMA(0, len(input)-1, input, fastLimit, slowLimit, mama, fama)
	align(r, err, mama, fama)
	return mama, fama
}

func MaVp(input []float64, periods []float64, minPeriod int, maxPeriod int, maType MaType) []float64 {
	out := make([]float64, len(input))
	r, err := core.MAVP(0, len(input)-1, input, periods, minPeriod, maxPeriod, maType, out)
	align(r, err, out)
	return out
}

func MidPoint(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.MIDPOINT(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

func MidPrice(high []float64, low []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.MIDPRICE(0, len(high)-1, high, low, period, out)
	align(r, err, out)
	return out
}

// SAR - parabolic SAR
func SAR(high []float64, low []float64, inAcceleration float64, inMaximum float64) []float64 {
	out := make([]float64, len(high))
	r, err := core.SAR(0, len(high)-1, high, low, inAcceleration, inMaximum, out)
	align(r, err, out)
	return out
}

func SARExt(high []float64, low []float64,
	startValue float64,
	offsetOnReverse float64,
	accelerationInitLong float64,
	accelerationLong float64,
	accelerationMaxLong float64,
	accelerationInitShort float64,
	accelerationShort float64,
	accelerationMaxShort float64) []float64 {
	out := make([]float64, len(high))
	r, err := core.SAREXT(0, len(high)-1, high, low, startValue, offsetOnReverse, accelerationInitLong,
		accelerationLong, accelerationMaxLong, accelerationInitShort, accelerationShort, accelerationMaxShort, out)
	align(r, err, out)
	return out
}

// SMA - simple moving average
func SMA(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.SMA(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// T3 - Triple Exponential Moving Average (T3)
func T3(input []float64, period int, inVFactor float64) []float64 {
	out := make([]float64, len(input))
	r, err := core.T3(0, len(input)-1, input, period, inVFactor, out)
	align(r, err, out)
	return out
}

// TEMA - triple exponential moving average
func TEMA(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.TEMA(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// TRIMA - Triangular Moving Average
func TRIMA(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.TRIMA(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// WMA - weighted moving average
func WMA(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.WMA(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// ADX - relative strength index
func ADX(high []float64, low []float64, close []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.ADX(0, len(high)-1, high, low, close, period, out)
	align(r, err, out)
	return out
}

// ADXR - Average Directional Movement Index Rating
func ADXR(high []float64, low []float64, close []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.ADXR(0, len(high)-1, high, low, close, period, out)
	align(r, err, out)
	return out
}

// APO - Absolute Price Oscillator
func APO(input []float64, fastPeriod int, slowPeriod int, maType MaType) []float64 {
	out := make([]float64, len(input))
	r, err := core.APO(0, len(input)-1, input, fastPeriod, slowPeriod, maType, out)
	align(r, err, out)
	return out
}

func Aroon(high []float64, low []float64, period int) ([]float64, []float64) {
	down, up := make([]float64, len(high)), make([]float64, len(high))
	r, err := core.AROON(0, len(high)-1, high, low, period, down, up)
	align(r, err, down, up)
	return down, up
}

func AroonOsc(high []float64, low []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.AROONOSC(0, len(high)-1, high, low, period, out)
	align(r, err, out)
	return out
}

// BOP - Balance Of Power
func BOP(inOpen []float64, high []float64, low []float64, close []float64) []float64 {
	out := make([]float64, len(inOpen))
	r, err := core.BOP(0, len(inOpen)-1, inOpen, high, low, close, out)
	align(r, err, out)
	return out
}

// CMO - Chande Momentum Oscillator
func CMO(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.CMO(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// CCI - commodity channel index
func CCI(high []float64, low []float64, close []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.CCI(0, len(high)-1, high, low, close, period, out)
	align(r, err, out)
	return out
}

// DX - Directional Movement Index
func DX(high []float64, low []float64, close []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.DX(0, len(high)-1, high, low, close, period, out)
	align(r, err, out)
	return out
}

// MACD - moving average convergence/divergence
func MACD(input []float64, fastPeriod int, slowPeriod int, signalPeriod int) ([]float64, []float64, []float64) {
	macd, signal, hist := outputs(len(input))
	r, err := core.MACD(0, len(input)-1, input, fastPeriod, slowPeriod, signalPeriod, macd, signal, hist)
	align(r, err, macd, signal, hist)
	return macd, signal, hist
}

func MACDExt(input []float64, fastPeriod int, fastMAType MaType, slowPeriod int, inSlowMAType MaType,
	signalPeriod int, signalMAType MaType) ([]float64, []float64, []float64) {
	macd, signal, hist := outputs(len(input))
	r, err := core.MACDEXT(0, len(input)-1, input, fastPeriod, fastMAType, slowPeriod, inSlowMAType,
		signalPeriod, signalMAType, macd, signal, hist)
	align(r, err, macd, signal, hist)
	return macd, signal, hist
}

func MACDFix(input []float64, signalPeriod int) ([]float64, []float64, []float64) {
	macd, signal, hist := outputs(len(input))
	r, err := core.MACDFIX(0, len(input)-1, input, signalPeriod, macd, signal, hist)
	align(r, err, macd, signal, hist)
	return macd, signal, hist
}

func MinusDI(high []float64, low []float64, close []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.MINUS_DI(0, len(high)-1, high, low, close, period, out)
	align(r, err, out)
	return out
}

func MinusDM(high []float64, low []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.MINUS_DM(0, len(high)-1, high, low, period, out)
	align(r, err, out)
	return out
}

// MFI - money flow index
func MFI(high []float64, low []float64, close []float64, volume []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.MFI(0, len(high)-1, high, low, close, volume, period, out)
	align(r, err, out)
	return out
}

func Momentum(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.MOM(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

func PlusDI(high []float64, low []float64, close []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.PLUS_DI(0, len(high)-1, high, low, close, period, out)
	align(r, err, out)
	return out
}

func PlusDM(high []float64, low []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.PLUS_DM(0, len(high)-1, high, low, period, out)
	align(r, err, out)
	return out
}

// PPO - Percentage Price Oscillator
func PPO(input []float64, fastPeriod int, slowPeriod int, maType MaType) []float64 {
	out := make([]float64, len(input))
	r, err := core.PPO(0, len(input)-1, input, fastPeriod, slowPeriod, maType, out)
	align(r, err, out)
	return out
}

// ROCP - Rate of change Percentage: (price-prevPrice)/prevPrice
func ROCP(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.ROCP(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// ROC - Rate of change : ((price/prevPrice)-1)*100
func ROC(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.ROC(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// ROCR - Rate of change ratio: (price/prevPrice)
func ROCR(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.ROCR(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// ROCR100 - Rate of change ratio 100 scale: (price/prevPrice)*100
func ROCR100(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.ROCR100(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// RSI - relative strength index.
func RSI(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.RSI(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

// Stoch is slow stochastic indicator.
func Stoch(high []float64, low []float64, close []float64, fastKPeriod int, slowKPeriod int,
	slowKMAType MaType, slowDPeriod int, slowDMAType MaType) ([]float64, []float64) {
	k, d := make([]float64, len(high)), make([]float64, len(high))
	r, err := core.STOCH(0, len(high)-1, high, low, close, fastKPeriod, slowKPeriod, slowKMAType, slowDPeriod,
		slowDMAType, k, d)
	align(r, err, k, d)
	return k, d
}

// StochF is fast stochastic indicator.
func StochF(high []float64, low []float64, close []float64, fastKPeriod int, fastDPeriod int,
	fastDMAType MaType) ([]float64, []float64) {
	k, d := make([]float64, len(high)), make([]float64, len(high))
	r, err := core.STOCHF(0, len(high)-1, high, low, close, fastKPeriod, fastDPeriod, fastDMAType, k, d)
	align(r, err, k, d)
	return k, d
}

// StochRSI is stochastic RSI indicator.
func StochRSI(input []float64, period int, fastKPeriod int, fastDPeriod int, fastDMAType MaType) ([]float64,
	[]float64) {
	k, d := make([]float64, len(input)), make([]float64, len(input))
	r, err := core.STOCHRSI(0, len(input)-1, input, period, fastKPeriod, fastDPeriod, fastDMAType, k, d)
	align(r, err, k, d)
	return k, d
}

func Trix(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.TRIX(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

func UltOsc(high []float64, low []float64, close []float64, period1 int, period2 int, period3 int) []float64 {
	out := make([]float64, len(high))
	r, err := core.ULTOSC(0, len(high)-1, high, low, close, period1, period2, period3, out)
	align(r, err, out)
	return out
}

// WilliamsR - Williams %R indicator.
func WilliamsR(high []float64, low []float64, close []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.WILLR(0, len(high)-1, high, low, close, period, out)
	align(r, err, out)
	return out
}

func Ad(high []float64, low []float64, close []float64, volume []float64) []float64 {
	out := make([]float64, len(high))
	r, err := core.AD(0, len(high)-1, high, low, close, volume, out)
	align(r, err, out)
	return out
}

func AdOsc(high []float64, low []float64, close []float64, volume []float64, fastPeriod int,
	slowPeriod int) []float64 {
	out := make([]float64, len(high))
	r, err := core.ADOSC(0, len(high)-1, high, low, close, volume, fastPeriod, slowPeriod, out)
	align(r, err, out)
	return out
}

// OBV is the On Balance Volume indicator.
func OBV(input []float64, volume []float64) []float64 {
	out := make([]float64, len(input))
	r, err := core.OBV(0, len(input)-1, input, volume, out)
	align(r, err, out)
	return out
}

// ATR is the Average True Range indicator.
func ATR(high []float64, low []float64, close []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.ATR(0, len(high)-1, high, low, close, period, out)
	align(r, err, out)
	return out
}

// NATR is the normalized Average True Range indicator.
func NATR(high []float64, low []float64, close []float64, period int) []float64 {
	out := make([]float64, len(high))
	r, err := core.NATR(0, len(high)-1, high, low, close, period, out)
	align(r, err, out)
	return out
}

// TRANGE is the True Range indicator.
func TRANGE(high []float64, low []float64, close []float64) []float64 {
	out := make([]float64, len(high))
	r, err := core.TRANGE(0, len(high)-1, high, low, close, out)
	align(r, err, out)
	return out
}

func AvgPrice(inOpen []float64, high []float64, low []float64, close []float64) []float64 {
	out := make([]float64, len(inOpen))
	r, err := core.AVGPRICE(0, len(inOpen)-1, inOpen, high, low, close, out)
	align(r, err, out)
	return out
}

func MedPrice(high []float64, low []float64) []float64 {
	out := make([]float64, len(high))
	r, err := core.MEDPRICE(0, len(high)-1, high, low, out)
	align(r, err, out)
	return out
}

func TypPrice(high []float64, low []float64, close []float64) []float64 {
	out := make([]float64, len(high))
	r, err := core.TYPPRICE(0, len(high)-1, high, low, close, out)
	align(r, err, out)
	return out
}

func WCLPrice(high []float64, low []float64, close []float64) []float64 {
	out := make([]float64, len(high))
	r, err := core.WCLPRICE(0, len(high)-1, high, low, close, out)
	align(r, err, out)
	return out
}

func HTDcPeriod(input []float64) []float64 {
	out := make([]float64, len(input))
	r, err := core.HT_DCPERIOD(0, len(input)-1, input, out)
	align(r, err, out)
	return out
}

func HTDcPhase(input []float64) []float64 {
	out := make([]float64, len(input))
	r, err := core.HT_DCPHASE(0, len(input)-1, input, out)
	align(r, err, out)
	return out
}

func HTPhasor(input []float64) ([]float64, []float64) {
	inPhase, quadrature := make([]float64, len(input)), make([]float64, len(input))
	r, err := core.HT_PHASOR(0, len(input)-1, input, inPhase, quadrature)
	align(r, err, inPhase, quadrature)
	return inPhase, quadrature
}

func HTSine(input []float64) ([]float64, []float64) {
	sine, leadSine := make([]float64, len(input)), make([]float64, len(input))
	r, err := core.HT_SINE(0, len(input)-1, input, sine, leadSine)
	align(r, err, sine, leadSine)
	return sine, leadSine
}

func HTTrendMode(input []float64) []float64 {
	out := make([]int32, len(input))
	r, err := core.HT_TRENDMODE(0, len(input)-1, input, out)
	return alignInts(r, err, out)
}

func Beta(input0 []float64, input1 []float64, period int) []float64 {
	out := make([]float64, len(input0))
	r, err := core.BETA(0, len(input0)-1, input0, input1, period, out)
	align(r, err, out)
	return out
}

func Correl(input0 []float64, input1 []float64, period int) []float64 {
	out := make([]float64, len(input0))
	r, err := core.CORREL(0, len(input0)-1, input0, input1, period, out)
	align(r, err, out)
	return out
}

func LinearReg(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.LINEARREG(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

func LinearRegAngle(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.LINEARREG_ANGLE(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

func LinearRegIntercept(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.LINEARREG_INTERCEPT(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

func LinearRegSlope(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.LINEARREG_SLOPE(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

func StdDev(input []float64, period int, inNbDev float64) []float64 {
	out := make([]float64, len(input))
	r, err := core.STDDEV(0, len(input)-1, input, period, inNbDev, out)
	align(r, err, out)
	return out
}

// TSF - Time Series Forecast
func TSF(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.TSF(0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

func Var(input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := core.VAR(0, len(input)-1, input, period, 1, out)
	align(r, err, out)
	return out
}

/* Math Transform Functions */

type transform func(c *talib.Core, startIdx, endIdx int, inReal, outReal []float64) (talib.OutRange, error)

func apply(f transform, input []float64) []float64 {
	out := make([]float64, len(input))
	r, err := f(core, 0, len(input)-1, input, out)
	align(r, err, out)
	return out
}

func Acos(input []float64) []float64  { return apply((*talib.Core).ACOS, input) }
func Asin(input []float64) []float64  { return apply((*talib.Core).ASIN, input) }
func Atan(input []float64) []float64  { return apply((*talib.Core).ATAN, input) }
func Ceil(input []float64) []float64  { return apply((*talib.Core).CEIL, input) }
func Cos(input []float64) []float64   { return apply((*talib.Core).COS, input) }
func Cosh(input []float64) []float64  { return apply((*talib.Core).COSH, input) }
func Exp(input []float64) []float64   { return apply((*talib.Core).EXP, input) }
func Floor(input []float64) []float64 { return apply((*talib.Core).FLOOR, input) }
func Ln(input []float64) []float64    { return apply((*talib.Core).LN, input) }
func Log10(input []float64) []float64 { return apply((*talib.Core).LOG10, input) }
func Sin(input []float64) []float64   { return apply((*talib.Core).SIN, input) }
func Sinh(input []float64) []float64  { return apply((*talib.Core).SINH, input) }
func Sqrt(input []float64) []float64  { return apply((*talib.Core).SQRT, input) }
func Tan(input []float64) []float64   { return apply((*talib.Core).TAN, input) }
func Tanh(input []float64) []float64  { return apply((*talib.Core).TANH, input) }

/* Math Operator Functions */

type operator func(c *talib.Core, startIdx, endIdx int, inReal0, inReal1, outReal []float64) (talib.OutRange, error)

func combine(f operator, input0, input1 []float64) []float64 {
	out := make([]float64, len(input0))
	r, err := f(core, 0, len(input0)-1, input0, input1, out)
	align(r, err, out)
	return out
}

func Add(input0, input1 []float64) []float64  { return combine((*talib.Core).ADD, input0, input1) }
func Div(input0, input1 []float64) []float64  { return combine((*talib.Core).DIV, input0, input1) }
func Mult(input0, input1 []float64) []float64 { return combine((*talib.Core).MULT, input0, input1) }
func Sub(input0, input1 []float64) []float64  { return combine((*talib.Core).SUB, input0, input1) }

type window func(c *talib.Core, startIdx, endIdx int, inReal []float64, period int, outReal []float64) (talib.OutRange, error)

func rolling(f window, input []float64, period int) []float64 {
	out := make([]float64, len(input))
	r, err := f(core, 0, len(input)-1, input, period, out)
	align(r, err, out)
	return out
}

func Max(input []float64, period int) []float64 { return rolling((*talib.Core).MAX, input, period) }
func Min(input []float64, period int) []float64 { return rolling((*talib.Core).MIN, input, period) }
func Sum(input []float64, period int) []float64 { return rolling((*talib.Core).SUM, input, period) }

func MaxIndex(input []float64, period int) []float64 {
	out := make([]int32, len(input))
	r, err := core.MAXINDEX(0, len(input)-1, input, period, out)
	return alignInts(r, err, out)
}

func MinIndex(input []float64, period int) []float64 {
	out := make([]int32, len(input))
	r, err := core.MININDEX(0, len(input)-1, input, period, out)
	return alignInts(r, err, out)
}

func MinMax(input []float64, period int) ([]float64, []float64) {
	lowest, highest := make([]float64, len(input)), make([]float64, len(input))
	r, err := core.MINMAX(0, len(input)-1, input, period, lowest, highest)
	align(r, err, lowest, highest)
	return lowest, highest
}

func MinMaxIndex(input []float64, period int) ([]float64, []float64) {
	lowest, highest := make([]int32, len(input)), make([]int32, len(input))
	r, err := core.MINMAXINDEX(0, len(input)-1, input, period, lowest, highest)
	return alignInts(r, err, lowest), alignInts(r, err, highest)
}
