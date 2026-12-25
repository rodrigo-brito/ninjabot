package main

import (
	"context"
	"os"

	"github.com/rodrigo-brito/ninjabot"
	"github.com/rodrigo-brito/ninjabot/examples/strategies"
	"github.com/rodrigo-brito/ninjabot/exchange"
	"github.com/rodrigo-brito/ninjabot/storage"
	"github.com/rodrigo-brito/ninjabot/tools/log"
	"github.com/rodrigo-brito/ninjabot/ui"
)

// This example runs strategies.CrowdFilter on a paper wallet with live data:
// the EMA cross buys only when the crowd reading of the coin allows it.
//
//	ASSETFEED_API_KEY=your-key go run ./examples/crowdfilter
//
// The filter reads 7 days of history. ASSETFEED_DAYS (3, 7, 14, 30, 90, 180 or
// 365) asks for another length, if the key includes it.
func main() {
	ctx := context.Background()

	apiKey := os.Getenv("ASSETFEED_API_KEY")
	if apiKey == "" {
		log.Fatal("set ASSETFEED_API_KEY")
	}

	settings := ninjabot.Settings{
		Pairs: []string{
			"BTCUSDT",
			"ETHUSDT",
		},
	}

	binance, err := exchange.NewBinance(ctx)
	if err != nil {
		log.Fatal(err)
	}

	storage, err := storage.FromMemory()
	if err != nil {
		log.Fatal(err)
	}

	paperWallet := exchange.NewPaperWallet(
		ctx,
		"USDT",
		exchange.WithPaperFee(0.001, 0.001),
		exchange.WithPaperAsset("USDT", 10000),
		exchange.WithDataFeed(binance),
	)

	strategy := strategies.NewCrowdFilter(apiKey)

	chart, err := ui.New(ui.WithStrategyIndicators(strategy), ui.WithPaperWallet(paperWallet))
	if err != nil {
		log.Fatal(err)
	}

	bot, err := ninjabot.NewBot(
		ctx,
		settings,
		paperWallet,
		strategy,
		ninjabot.WithStorage(storage),
		ninjabot.WithPaperWallet(paperWallet),
		ninjabot.WithCandleSubscription(chart),
		ninjabot.WithOrderSubscription(chart),
	)
	if err != nil {
		log.Fatal(err)
	}

	chart.SetOrderController(bot.Controller())

	go func() {
		if err := chart.Start(); err != nil {
			log.Fatal(err)
		}
	}()

	if err := bot.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
