package nrs

type Player struct {
	ID             string
	Rating         float64
	ContestsPlayed int
}

func NewPlayer(id string) *Player {
	return &Player{
		ID:             id,
		Rating:         1000,
		ContestsPlayed: 0,
	}
}
