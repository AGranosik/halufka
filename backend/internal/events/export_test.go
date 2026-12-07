package events

// SplitTeams exposes splitTeams to the tests of the draw (REQ-T024 to REQ-T026, AC-T011).
var SplitTeams = splitTeams

// CryptoIntn exposes the random source of the production service (REQ-T026).
var CryptoIntn = cryptoIntn

// SetIntn replaces the random source of s, so that a test can script a draw or make it fail.
func (s *Service) SetIntn(intn func(n int) (int, error)) {
	s.intn = intn
}
