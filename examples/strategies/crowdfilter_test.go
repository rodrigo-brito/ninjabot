package strategies

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/rodrigo-brito/ninjabot/model"
	"github.com/rodrigo-brito/ninjabot/testdata/mocks"
)

// crowdSeries answers like get_chart_data: 7 days ending on `end`, oldest
// first. A nil value is a day with too few posts to tell.
func crowdSeries(end time.Time, values []any) []map[string]any {
	series := make([]map[string]any, len(values))
	for i, v := range values {
		day := end.AddDate(0, 0, i-len(values)+1)
		series[i] = map[string]any{"date": day.Format(time.DateOnly), "value": v}
	}
	return series
}

// crowdServer returns a CrowdFilter whose API is mocked, and the number of
// requests it received.
func crowdServer(t *testing.T, end time.Time, mood, mentions []any) (*CrowdFilter, *int) {
	t.Helper()
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		q := r.URL.Query()
		require.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		require.Equal(t, "crypto", q.Get("class"))
		require.Equal(t, "bitcoin", q.Get("identifier"))
		require.Equal(t, "7", q.Get("days"))
		values := mood
		if q.Get("kind") == "mentions" {
			values = mentions
		}
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data":    map[string]any{"series": crowdSeries(end, values)},
		}))
	}))
	t.Cleanup(server.Close)

	c := NewCrowdFilter("test-key")
	c.URL = server.URL
	return c, &requests
}

// a Thursday; the mocked data ends on Tuesday, the day before yesterday
var (
	crowdNow = time.Date(2025, time.March, 13, 8, 0, 0, 0, time.UTC)
	crowdEnd = time.Date(2025, time.March, 11, 0, 0, 0, 0, time.UTC)
)

var (
	goodMood     = []any{40, 45, 48, 52, 55, 58, 61}
	steadyTalk   = []any{1000, 1000, 1000, 400, 400, 1000, 950}
	quietTalk    = []any{1000, 1000, 1000, 400, 400, 1000, 500}
	nullInMiddle = []any{nil, 1000, 1000, 400, 400, nil, 700}
)

func TestCrowdFilter_Allows(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mood     []any
		mentions []any
		allowed  bool
		err      string
	}{
		{name: "good mood, usual mentions", mood: goodMood, mentions: steadyTalk, allowed: true},
		{name: "mood below the limit", mood: []any{60, 60, 60, 60, 60, 60, 45}, mentions: steadyTalk},
		{name: "quiet latest day", mood: goodMood, mentions: quietTalk},
		// the weekend (400) is not part of what is usual for a Tuesday
		// counted as zeros, the nulls would halve the average and allow the buy
		{name: "null days are not zeros", mood: []any{nil, 45, 48, nil, 55, nil, 61}, mentions: nullInMiddle},
		{name: "latest mood is null", mood: []any{60, 60, 60, 60, 60, 60, nil}, mentions: steadyTalk, err: "too few posts"},
		{name: "latest mentions are null", mood: goodMood, mentions: []any{9, 9, 9, 9, 9, 9, nil}, err: "too few posts"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := crowdServer(t, crowdEnd, tc.mood, tc.mentions)
			allowed, _, err := c.Allows("BTCUSDT", crowdNow)
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.allowed, allowed)
		})
	}
}

func TestCrowdFilter_Weekends(t *testing.T) {
	// 1000 mentions on weekdays and 200 on weekends, with the data ending on
	// each day of a week
	for offset := 0; offset < 7; offset++ {
		end := crowdEnd.AddDate(0, 0, offset)
		t.Run(end.Weekday().String(), func(t *testing.T) {
			var talk []any
			for i := -6; i <= 0; i++ {
				if isWeekend(end.AddDate(0, 0, i)) {
					talk = append(talk, 200)
				} else {
					talk = append(talk, 1000)
				}
			}
			c, _ := crowdServer(t, end, goodMood, talk)
			allowed, reason, err := c.Allows("BTCUSDT", end.AddDate(0, 0, 2))
			require.NoError(t, err)
			require.True(t, allowed, reason)
			if isWeekend(end) {
				require.Contains(t, reason, "not compared")
			} else {
				require.Contains(t, reason, "at 1.00 of similar days")
			}
		})
	}
}

func TestCrowdFilter_NoReading(t *testing.T) {
	c, requests := crowdServer(t, crowdEnd, goodMood, steadyTalk)

	_, _, err := c.Allows("DOGEUSDT", crowdNow)
	require.ErrorContains(t, err, "no coin configured")

	c.APIKey = ""
	_, _, err = c.Allows("BTCUSDT", crowdNow)
	require.ErrorContains(t, err, "ASSETFEED_API_KEY")
	require.Zero(t, *requests)

	c.APIKey = "test-key"
	// the data is too old for the candle
	_, _, err = c.Allows("BTCUSDT", crowdNow.AddDate(0, 0, 5))
	require.ErrorContains(t, err, "no recent data")
	// the data is all later than the candle: a backtest must not see it
	_, _, err = c.Allows("BTCUSDT", crowdNow.AddDate(-1, 0, 0))
	require.ErrorContains(t, err, "no recent data")

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
	}))
	defer failing.Close()
	c.URL = failing.URL
	_, _, err = c.Allows("BTCUSDT", crowdNow)
	require.ErrorContains(t, err, "422")
}

func TestCrowdFilter_Days(t *testing.T) {
	for value, days := range map[string]int{"": 7, "30": 30, "45": 7, "many": 7} {
		t.Setenv("ASSETFEED_DAYS", value)
		require.Equal(t, days, NewCrowdFilter("test-key").Days, value)
	}
}

func TestCrowdFilter_KeyProblems(t *testing.T) {
	for _, tc := range []struct {
		status int
		code   string
		want   string
	}{
		{http.StatusUnauthorized, "invalid_api_key", "check ASSETFEED_API_KEY"},
		{http.StatusForbidden, "tier_restricted", "set ASSETFEED_DAYS to 7 or fewer"},
		{http.StatusTooManyRequests, "credits_exhausted", "no requests left for now"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
					"success": false,
					"error":   map[string]any{"code": tc.code, "message": "server text"},
				}))
			}))
			defer server.Close()
			c := NewCrowdFilter("test-key")
			c.URL = server.URL

			allowed, _, err := c.Allows("BTCUSDT", crowdNow)
			require.ErrorContains(t, err, tc.want)
			require.False(t, allowed)
		})
	}
}

// crowdFrame is a dataframe on which the fast average has just crossed the
// slow one, upwards or downwards.
func crowdFrame(up bool) *model.Dataframe {
	fast := model.Series[float64]{9, 11}
	if !up {
		fast = model.Series[float64]{11, 9}
	}
	return &model.Dataframe{
		Pair:     "BTCUSDT",
		Close:    model.Series[float64]{100, 100},
		Time:     []time.Time{crowdNow.Add(-4 * time.Hour), crowdNow},
		Metadata: map[string]model.Series[float64]{"fast": fast, "slow": {10, 10}},
	}
}

func TestCrowdFilter_OnCandle(t *testing.T) {
	t.Run("allowed buy", func(t *testing.T) {
		c, _ := crowdServer(t, crowdEnd, goodMood, steadyTalk)
		c.Params.MinQuote = 10
		broker := mocks.NewBroker(t)
		broker.On("Position", "BTCUSDT").Return(0.0, 1000.0, nil)
		broker.On("CreateOrderMarket", model.SideTypeBuy, "BTCUSDT", 10.0).Return(model.Order{}, nil).Once()
		c.OnCandle(crowdFrame(true), broker)
	})

	t.Run("blocked buy", func(t *testing.T) {
		c, _ := crowdServer(t, crowdEnd, goodMood, quietTalk)
		broker := mocks.NewBroker(t)
		c.OnCandle(crowdFrame(true), broker)
		broker.AssertNotCalled(t, "CreateOrderMarket", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("exit is never filtered", func(t *testing.T) {
		c, requests := crowdServer(t, crowdEnd, goodMood, quietTalk)
		c.Params.MinQuote = 10
		broker := mocks.NewBroker(t)
		broker.On("Position", "BTCUSDT").Return(2.0, 0.0, nil)
		broker.On("CreateOrderMarket", model.SideTypeSell, "BTCUSDT", 2.0).Return(model.Order{}, nil).Once()
		c.OnCandle(crowdFrame(false), broker)
		require.Zero(t, *requests)
	})
}
