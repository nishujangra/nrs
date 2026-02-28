package nrs

type PlayerResult struct {
	PlayerId string
	Rank     int
}

type Contest struct {
	Results []PlayerResult
}
