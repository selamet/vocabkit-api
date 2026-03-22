package xp

// Calculate returns the XP earned for a study session.
func Calculate(correctCount, wrongCount, skippedCount int) int {
	baseXP := correctCount * 5

	total := correctCount + wrongCount + skippedCount
	accuracy := 0.0
	if total > 0 {
		accuracy = float64(correctCount) / float64(total)
	}

	bonusXP := 0
	switch {
	case accuracy >= 1.0:
		bonusXP = 20
	case accuracy >= 0.9:
		bonusXP = 15
	case accuracy >= 0.7:
		bonusXP = 10
	case accuracy >= 0.5:
		bonusXP = 5
	}

	return baseXP + bonusXP
}
