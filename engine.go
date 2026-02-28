package nrs

import (
	"math"
	"sort"
)

type Engine struct {
	config Config
}

func NewEngine(cfg Config) *Engine {
	return &Engine{
		config: cfg,
	}
}

func (e *Engine) volatitlity(contests int) float64 {
	if contests < 5 {
		return 0.8
	}
	if contests < 10 {
		return 1.2
	}
	return 1
}

func (e *Engine) ProcessContest(players map[string]*Player, contest Contest) {
	totalPlayers := float64(len(players))

	participants := make([]*Player, 0, len(contest.Results))
	for _, r := range contest.Results {
		participants = append(participants, players[r.PlayerId])
	}

	// sort based on rating -> descending order for expected rank
	sort.Slice(participants, func(i, j int) bool {
		return participants[i].Rating > participants[j].Rating
	})

	maxRating := participants[0].Rating
	minRating := participants[len(participants)-1].Rating

	ratingRange := maxRating - minRating
	if ratingRange == 0 {
		ratingRange = 1
	}

	expectedRank := make(map[string]float64)
	for _, p := range participants {
		expectedRank[p.ID] = 1 + (maxRating-p.Rating)/ratingRange*(totalPlayers-1)
	}

	// Compute rating updates
	for _, r := range contest.Results {

		p := players[r.PlayerId]

		rankDiff := expectedRank[p.ID] - float64(r.Rank)
		normalized := rankDiff / totalPlayers

		volatility := e.volatitlity(p.ContestsPlayed)

		delta := volatility *
			e.config.K *
			math.Pow(math.Abs(normalized), 1+volatility) *
			// math.Pow(2.71, 1+math.Abs(normalized)) *
			// math.Log(1+math.Abs(normalized)) *
			sign(normalized)

		p.Rating += delta
		p.ContestsPlayed++
	}
}
