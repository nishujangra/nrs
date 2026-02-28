# Rating System (NRS)

A competitive rating system for tracking and updating player ratings based on contest results.

## Features

- Track player ratings starting at 1000
- Process contest results and update ratings dynamically
- Volatility scaling based on participation history
- Configurable K-factor for rating adjustment sensitivity

## Rating Formula

Expected rank is calculated from the rating distribution among contest participants. The rating delta applied to each player is:

```
delta = volatility * K * |normalized_rank_diff|^(1+volatility) * sign(normalized_rank_diff)
```

Where:
- `normalized_rank_diff` = (expected_rank - actual_rank) / total_players
- `volatility` = 0.8 (< 5 contests), 1.2 (5-9 contests), or 1.0 (10+ contests)
- `K` = configurable constant from Config

## Usage

```go
// Create engine with configuration
engine := nrs.NewEngine(nrs.Config{K: 32})

// Create players
players := map[string]*nrs.Player{
    "alice": nrs.NewPlayer("alice"),
    "bob":   nrs.NewPlayer("bob"),
}

// Process a contest
contest := nrs.Contest{
    Results: []nrs.Result{
        {PlayerId: "alice", Rank: 1},
        {PlayerId: "bob", Rank: 2},
    },
}
engine.ProcessContest(players, contest)
```