package spacedrep

import (
	"math"
	"time"

	"github.com/selamet/vocabkit-api/internal/domain"
)

var ratingQuality = map[string]int{
	"again": 0,
	"hard":  2,
	"good":  4,
	"easy":  5,
}

var ratingXP = map[string]int{
	"again": 0,
	"hard":  2,
	"good":  5,
	"easy":  8,
}

// Review applies the SM-2 spaced repetition algorithm to the card in-place.
// Returns the XP earned for this review.
func Review(card *domain.Card, rating string) int {
	quality := ratingQuality[rating]

	if quality < 3 {
		card.IntervalDays = 1
		// ease_factor is unchanged on failure
	} else {
		switch card.ReviewCount {
		case 0:
			card.IntervalDays = 1
		case 1:
			card.IntervalDays = 6
		default:
			card.IntervalDays = int(math.Round(float64(card.IntervalDays) * card.EaseFactor))
		}

		ef := card.EaseFactor + (0.1 - float64(5-quality)*(0.08+float64(5-quality)*0.02))
		if ef < 1.3 {
			ef = 1.3
		}
		card.EaseFactor = math.Round(ef*100) / 100
	}

	card.NextReviewAt = time.Now().Add(time.Duration(card.IntervalDays) * 24 * time.Hour)
	card.MasteryLevel = masteryFromInterval(card.IntervalDays)
	card.ReviewCount++
	card.UpdatedAt = time.Now()

	return ratingXP[rating]
}

func masteryFromInterval(days int) int {
	switch {
	case days == 0:
		return 0
	case days < 3:
		return 1
	case days < 7:
		return 2
	case days < 14:
		return 3
	case days < 21:
		return 4
	default:
		return 5
	}
}
