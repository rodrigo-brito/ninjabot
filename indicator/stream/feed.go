package stream

import (
	"math"

	talib "ta-lib.github.io/go"
)

// core is read-only once created, so every indicator can share it.
var core = talib.NewCore()

// stepper is a TA-Lib stream with its inputs and outputs in fixed arrays.
type stepper interface {
	update(in [3]float64) ([3]float64, error)
	peek(in [3]float64) ([3]float64, error)
}

// opener opens a TA-Lib stream on a history, one slice per input, and returns
// it with its values at the last bar of the history.
type opener func(history [3][]float64) (stepper, [3]float64, error)

// feed runs one TA-Lib stream. TA-Lib opens a stream on a history longer than
// its lookback, so feed keeps the first bars until then; the indicator is not
// ready and reads zero meanwhile. Parameters TA-Lib rejects leave the
// indicator reading zero forever, never ready. A bar with a value that is not
// finite is rejected: Update returns NaN and the bar is not counted.
type feed struct {
	inputs, outputs int
	lookback        int // -1 for parameters TA-Lib rejects
	open            opener
	history         [3][]float64
	stream          stepper
	values          [3]float64
}

func newFeed(inputs, outputs int, lookback int, err error, open opener) feed {
	if err != nil {
		lookback = -1
	}
	return feed{inputs: inputs, outputs: outputs, lookback: lookback, open: open}
}

func (f *feed) rejected() [3]float64 {
	var values [3]float64
	for i := 0; i < f.outputs; i++ {
		values[i] = math.NaN()
	}
	return values
}

func (f *feed) finite(in [3]float64) bool {
	for i := 0; i < f.inputs; i++ {
		if math.IsNaN(in[i]) || math.IsInf(in[i], 0) {
			return false
		}
	}
	return true
}

func (f *feed) update(in [3]float64) [3]float64 {
	switch {
	case f.lookback < 0:
		return [3]float64{}
	case f.stream != nil:
		values, err := f.stream.update(in)
		if err != nil {
			return f.rejected()
		}
		f.values = values
		return values
	case !f.finite(in):
		return f.rejected()
	}
	for i := 0; i < f.inputs; i++ {
		f.history[i] = append(f.history[i], in[i])
	}
	if len(f.history[0]) <= f.lookback {
		return [3]float64{}
	}
	stream, values, err := f.open(f.history)
	if err != nil {
		return [3]float64{}
	}
	// the stream may keep the history: never reuse it
	f.stream, f.values, f.history = stream, values, [3][]float64{}
	return values
}

func (f *feed) preview(in [3]float64) [3]float64 {
	switch {
	case f.lookback < 0:
		return [3]float64{}
	case f.stream != nil:
		values, err := f.stream.peek(in)
		if err != nil {
			return f.rejected()
		}
		return values
	case !f.finite(in):
		return f.rejected()
	case len(f.history[0])+1 <= f.lookback:
		return [3]float64{}
	}
	var history [3][]float64
	for i := 0; i < f.inputs; i++ {
		history[i] = append(append(make([]float64, 0, len(f.history[i])+1), f.history[i]...), in[i])
	}
	_, values, err := f.open(history)
	if err != nil {
		return [3]float64{}
	}
	return values
}

func (f *feed) ready() bool { return f.stream != nil }

func (f *feed) warmup() int { return max(f.lookback, 0) }

func (f *feed) reset() {
	for i := range f.history {
		f.history[i] = f.history[i][:0]
	}
	f.stream, f.values = nil, [3]float64{}
}

// lineStep adapts a stream over one value per bar with one output.
type lineStep[S interface {
	Update(float64) (float64, error)
	Peek(float64) (float64, error)
}] struct{ s S }

func (l lineStep[S]) update(in [3]float64) ([3]float64, error) {
	v, err := l.s.Update(in[0])
	return [3]float64{v}, err
}

func (l lineStep[S]) peek(in [3]float64) ([3]float64, error) {
	v, err := l.s.Peek(in[0])
	return [3]float64{v}, err
}

func openLine[S interface {
	Update(float64) (float64, error)
	Peek(float64) (float64, error)
}](open func(history []float64) (S, float64, error)) opener {
	return func(history [3][]float64) (stepper, [3]float64, error) {
		s, v, err := open(history[0])
		return lineStep[S]{s}, [3]float64{v}, err
	}
}

// candleStep adapts a stream over high, low and close with one output.
type candleStep[S interface {
	Update(float64, float64, float64) (float64, error)
	Peek(float64, float64, float64) (float64, error)
}] struct{ s S }

func (c candleStep[S]) update(in [3]float64) ([3]float64, error) {
	v, err := c.s.Update(in[0], in[1], in[2])
	return [3]float64{v}, err
}

func (c candleStep[S]) peek(in [3]float64) ([3]float64, error) {
	v, err := c.s.Peek(in[0], in[1], in[2])
	return [3]float64{v}, err
}

func openCandle[S interface {
	Update(float64, float64, float64) (float64, error)
	Peek(float64, float64, float64) (float64, error)
}](open func(high, low, close []float64) (S, float64, error)) opener {
	return func(history [3][]float64) (stepper, [3]float64, error) {
		s, v, err := open(history[0], history[1], history[2])
		return candleStep[S]{s}, [3]float64{v}, err
	}
}

// tripleStep adapts a stream over one value per bar with three outputs.
type tripleStep[S interface {
	Update(float64) (float64, float64, float64, error)
	Peek(float64) (float64, float64, float64, error)
}] struct{ s S }

func (t tripleStep[S]) update(in [3]float64) ([3]float64, error) {
	a, b, c, err := t.s.Update(in[0])
	return [3]float64{a, b, c}, err
}

func (t tripleStep[S]) peek(in [3]float64) ([3]float64, error) {
	a, b, c, err := t.s.Peek(in[0])
	return [3]float64{a, b, c}, err
}

func openTriple[S interface {
	Update(float64) (float64, float64, float64, error)
	Peek(float64) (float64, float64, float64, error)
}](open func(history []float64) (S, float64, float64, float64, error)) opener {
	return func(history [3][]float64) (stepper, [3]float64, error) {
		s, a, b, c, err := open(history[0])
		return tripleStep[S]{s}, [3]float64{a, b, c}, err
	}
}
