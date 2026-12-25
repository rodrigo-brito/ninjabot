package strategies

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/rodrigo-brito/ninjabot"
	"github.com/rodrigo-brito/ninjabot/service"
	"github.com/rodrigo-brito/ninjabot/tools/log"
)

const (
	assetFeedURL = "https://api.assetfeed.com/api/v2/get_chart_data"
	// crowdDays is the window requested from the API unless ASSETFEED_DAYS says
	// otherwise.
	crowdDays = 7
	// crowdMaxAge is how many days a reading may trail the candle. The data of a
	// free key can end the day before yesterday.
	crowdMaxAge = 3
	// crowdMinBaseline is the number of earlier days of the same type (weekday or
	// weekend) needed to say what a usual number of mentions is.
	crowdMinBaseline = 2
)

// crowdDayOptions are the windows the API accepts.
var crowdDayOptions = []int{3, 7, 14, 30, 90, 180, 365}

// historyDays reads ASSETFEED_DAYS and falls back to 7.
func historyDays() int {
	days, err := strconv.Atoi(os.Getenv("ASSETFEED_DAYS"))
	if err != nil || !slices.Contains(crowdDayOptions, days) {
		return crowdDays
	}
	return days
}

// keyProblem explains a response that the user can act on, or returns "".
func keyProblem(res *http.Response) string {
	switch res.StatusCode {
	case http.StatusUnauthorized:
		return "the key was not accepted, check ASSETFEED_API_KEY"
	case http.StatusForbidden:
		var body struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if json.NewDecoder(res.Body).Decode(&body) == nil && body.Error.Code == "tier_restricted" {
			return "this key does not include that many days, set ASSETFEED_DAYS to 7 or fewer"
		}
	case http.StatusTooManyRequests:
		return "this key has no requests left for now, try again later"
	}
	return ""
}

// CrowdFilter is CrossEMA with a filter on its entries, based on what people
// say about the coin: daily mentions and the AssetFeed Sentiment Index, from 0
// (very bearish) to 100 (very bullish). Exits are never filtered.
//
// A buy needs the latest index to reach MinMood and the latest mentions to
// reach MinMentionsRatio times the average of the earlier days of the same
// type. Weekdays are compared with weekdays and weekends with weekends. When
// there are fewer than two such days, only the index is checked. Without a
// reading (no key, unknown pair, request error, null or old data) nothing is
// bought.
//
// Only days before the candle are read, and only recent ones, so the filter
// works with live data (paper wallet or real account). In a backtest over old
// candles it blocks every buy.
//
// API: https://assetfeed.com/market-data/api?utm_source=github&utm_medium=pr&utm_campaign=integrations&utm_content=ninjabot
type CrowdFilter struct {
	CrossEMA

	APIKey           string
	Coins            map[string]string // pair to coin slug, eg: BTCUSDT to bitcoin
	MinMood          float64
	MinMentionsRatio float64
	Days             int // days of history per request, 7 unless ASSETFEED_DAYS is set

	URL    string
	Client *http.Client
}

// NewCrowdFilter creates the strategy for BTCUSDT and ETHUSDT with default
// thresholds. Add entries to Coins to trade other pairs.
func NewCrowdFilter(apiKey string) *CrowdFilter {
	return &CrowdFilter{
		APIKey:           apiKey,
		Coins:            map[string]string{"BTCUSDT": "bitcoin", "ETHUSDT": "ethereum"},
		MinMood:          50,
		MinMentionsRatio: 0.8,
		Days:             historyDays(),
		URL:              assetFeedURL,
		Client:           &http.Client{Timeout: 10 * time.Second},
	}
}

// OnCandle asks for a reading only when CrossEMA is about to buy.
func (c *CrowdFilter) OnCandle(df *ninjabot.Dataframe, broker service.Broker) {
	if df.Metadata["fast"].Crossover(df.Metadata["slow"]) {
		allowed, reason, err := c.Allows(df.Pair, df.Time[len(df.Time)-1])
		if err != nil {
			log.Warnf("crowd filter: %s: no buy: %v", df.Pair, err)
			return
		}
		log.Infof("crowd filter: %s: buy allowed=%t, %s", df.Pair, allowed, reason)
		if !allowed {
			return
		}
	}

	c.CrossEMA.OnCandle(df, broker)
}

type crowdPoint struct {
	day   time.Time
	value *float64 // nil: too few posts that day to tell, not a zero
}

// Allows reports whether the crowd reading known before the day of `at` lets
// the strategy buy the pair, with the numbers behind the answer.
func (c *CrowdFilter) Allows(pair string, at time.Time) (bool, string, error) {
	coin, ok := c.Coins[pair]
	if !ok {
		return false, "", fmt.Errorf("no coin configured for pair %s", pair)
	}
	if c.APIKey == "" {
		return false, "", errors.New("ASSETFEED_API_KEY is not set")
	}

	today := at.UTC().Truncate(24 * time.Hour)
	mood, err := c.latest(coin, "index", today)
	if err != nil {
		return false, "", err
	}
	last := mood[len(mood)-1]
	if *last.value < c.MinMood {
		return false, fmt.Sprintf("index %.0f on %s is below %.0f",
			*last.value, last.day.Format(time.DateOnly), c.MinMood), nil
	}
	reason := fmt.Sprintf("index %.0f on %s", *last.value, last.day.Format(time.DateOnly))

	mentions, err := c.latest(coin, "mentions", today)
	if err != nil {
		return false, "", err
	}
	last = mentions[len(mentions)-1]

	var sum float64
	var days int
	for _, p := range mentions[:len(mentions)-1] {
		if p.value != nil && isWeekend(p.day) == isWeekend(last.day) {
			sum += *p.value
			days++
		}
	}
	if days < crowdMinBaseline || sum == 0 {
		return true, reason + ", mentions not compared (too few similar days)", nil
	}

	ratio := *last.value / (sum / float64(days))
	reason = fmt.Sprintf("%s, mentions on %s at %.2f of similar days",
		reason, last.day.Format(time.DateOnly), ratio)
	return ratio >= c.MinMentionsRatio, reason, nil
}

// latest returns the series of the given kind up to the day before today. Its
// last point is recent and has a value, otherwise an error is returned.
func (c *CrowdFilter) latest(coin, kind string, today time.Time) ([]crowdPoint, error) {
	query := url.Values{
		"class":      {"crypto"},
		"identifier": {coin},
		"kind":       {kind},
		"days":       {fmt.Sprint(c.Days)},
	}
	req, err := http.NewRequest(http.MethodGet, c.URL+"?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	res, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("assetfeed %s: %w", kind, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		if problem := keyProblem(res); problem != "" {
			return nil, fmt.Errorf("assetfeed %s: %s (HTTP %d)", kind, problem, res.StatusCode)
		}
		return nil, fmt.Errorf("assetfeed %s: %s", kind, res.Status)
	}

	var body struct {
		Success bool `json:"success"`
		Data    struct {
			Series []struct {
				Date  string   `json:"date"`
				Value *float64 `json:"value"`
			} `json:"series"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("assetfeed %s: %w", kind, err)
	}
	if !body.Success {
		return nil, fmt.Errorf("assetfeed %s: request not successful", kind)
	}

	// the series is ordered from the oldest day to the newest
	var points []crowdPoint
	for _, item := range body.Data.Series {
		day, err := time.Parse(time.DateOnly, item.Date)
		if err != nil {
			return nil, fmt.Errorf("assetfeed %s: %w", kind, err)
		}
		if day.Before(today) {
			points = append(points, crowdPoint{day: day, value: item.Value})
		}
	}

	if len(points) == 0 || today.Sub(points[len(points)-1].day) > crowdMaxAge*24*time.Hour {
		return nil, fmt.Errorf("assetfeed %s: no recent data before %s", kind, today.Format(time.DateOnly))
	}
	if points[len(points)-1].value == nil {
		return nil, fmt.Errorf("assetfeed %s: too few posts on the latest day to tell", kind)
	}
	return points, nil
}

func isWeekend(day time.Time) bool {
	return day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
}
