// Create-spreads lists spread markets on a basketball or football game as
// your app: the full game, the 1st half and the 1st quarter, each line being
// the home team's spread. It runs as a dry run (every check, nothing
// created) unless you pass -create. See
// https://docs.stxapp.io/apps/creating-markets/.
//
// It needs an OAuth app that STX has granted the markets.write scope, run from
// an address on the app's IP allow-list:
//
//	STX_HOST=demo.stxapp.io STX_OAUTH_CLIENT_ID=... STX_OAUTH_CLIENT_SECRET=... \
//	  go run ./examples/create-spreads [-event EVENT_ID] [-create]
//
// Without -event it uses the first scheduled game, starting in more than an
// hour, that takes spreads.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	stx "github.com/stxapp/stx-go"
	"github.com/stxapp/stx-go/oauth"
)

func main() {
	eventID := flag.String("event", "", "the game to create spreads on (default: the next one that takes them)")
	create := flag.Bool("create", false, "create the markets; without it, a dry run")
	flag.Parse()
	ctx := context.Background()

	app, err := oauth.New(oauth.ConfigFromEnv())
	if err != nil {
		log.Fatal(err)
	}
	client, err := app.AppClient([]string{oauth.ScopeEvents, oauth.ScopeMarketsWrite})
	if err != nil {
		log.Fatal(err)
	}

	// Which event types take spreads, from the exchange's market types.
	types, err := client.Markets.Types(ctx)
	if err != nil {
		log.Fatal(err)
	}
	spread := types[stx.RuleSpread]
	if !spread.CanCreateOn("basketball_game") && !spread.CanCreateOn("football_game") {
		log.Fatal("this exchange does not create spread markets")
	}

	game, err := findGame(ctx, client, *eventID, spread)
	if err != nil {
		log.Fatal(err)
	}
	if game == nil {
		fmt.Println("No scheduled basketball or football game takes spreads right now.")
		return
	}
	fmt.Printf("%s (%s), home team %s\n", game.Title, game.Competition, homeTeam(game))

	// Each line is the home team's spread: -6.5 means the home team wins by 7
	// or more, 4.5 that it wins or loses by 4 or fewer. A whole number can
	// push, so -6 is refused. Some competitions take the full game only; the
	// 1st half and quarter then come back unsupported_rule.
	markets := []stx.NewMarket{
		{Rule: stx.RuleSpread, Line: -6.5},
		{Rule: stx.RuleSpread, Line: 4.5},
		{Rule: stx.RuleSpreadFirstHalf, Line: -3.5},
		{Rule: stx.RuleSpreadQuarter1, Line: -1.5},
		{Rule: stx.RuleSpread, Line: -6},
	}
	opts := &stx.CreateMarketsOptions{DryRun: !*create}
	results, err := client.Markets.Create(ctx, game.EventID, markets, opts)
	if err != nil {
		log.Fatal(err)
	}
	if opts.DryRun {
		fmt.Println("Dry run, nothing created (pass -create to create):")
	}
	for _, r := range results {
		fmt.Printf("  %-11s %+5.1f  %-8s %s%s\n", r.Market.Rule, r.Market.Line, r.Status, r.MarketID, r.Reason)
	}
}

// findGame returns the event named by id, or the first scheduled game
// starting in more than an hour that takes spreads.
func findGame(ctx context.Context, client *stx.Client, id string, spread stx.MarketType) (*stx.Event, error) {
	q := &stx.EventsQuery{Status: "scheduled", SortBy: "start_time", SortDirection: "asc"}
	if id != "" {
		q = &stx.EventsQuery{EventIDs: []string{id}}
	}
	soon := time.Now().Add(time.Hour)
	for e, err := range client.Events.All(ctx, q) {
		if err != nil {
			return nil, err
		}
		if id != "" || (e.StartTimeISO.After(soon) && spread.CanCreateOn(e.EventType)) {
			return &e, nil
		}
	}
	return nil, nil
}

// homeTeam is the participant with role "home", whose spread each line is.
func homeTeam(e *stx.Event) string {
	for _, p := range e.Participants {
		if p["role"] == "home" {
			if name, ok := p["name"].(string); ok {
				return name
			}
		}
	}
	return "?"
}
