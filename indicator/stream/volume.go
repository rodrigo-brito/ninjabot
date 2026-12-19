package stream

import (
	talib "ta-lib.github.io/go"

	"github.com/rodrigo-brito/ninjabot/model"
)

// OBV is the on-balance volume: the running total of the volume, added on
// rising closes and subtracted on falling ones, starting at the first volume.
type OBV struct{ feed }

type obvStep struct{ s *talib.OBVStream }

func (o obvStep) update(in [3]float64) ([3]float64, error) {
	v, err := o.s.Update(in[0], in[1])
	return [3]float64{v}, err
}

func (o obvStep) peek(in [3]float64) ([3]float64, error) {
	v, err := o.s.Peek(in[0], in[1])
	return [3]float64{v}, err
}

// NewOBV creates an on-balance volume.
func NewOBV() *OBV {
	lookback, err := core.OBVLookback()
	return &OBV{newFeed(2, 1, lookback, err, func(h [3][]float64) (stepper, [3]float64, error) {
		s, v, err := core.OBVOpen(h[0], h[1])
		return obvStep{s}, [3]float64{v}, err
	})}
}

func (o *OBV) Update(c *model.Candle) float64  { return o.update([3]float64{c.Close, c.Volume})[0] }
func (o *OBV) Preview(c *model.Candle) float64 { return o.preview([3]float64{c.Close, c.Volume})[0] }
func (o *OBV) Value() float64                  { return o.values[0] }
func (o *OBV) Ready() bool                     { return o.ready() }
func (o *OBV) Warmup() int                     { return o.warmup() }
func (o *OBV) Reset()                          { o.reset() }
