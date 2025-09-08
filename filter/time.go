package filter

import (
	"time"

	"github.com/sarthakahuja07/reviews/entities"
)

type TimeFilter struct {
	start time.Time
	end   time.Time
}

func (f *TimeFilter) Apply(reviews []entities.Review, product int) []entities.Review {
	var filteredReviews []entities.Review
	for _, r := range reviews {
		if r.Timestamp.After(f.start) && r.Timestamp.Before(f.end) {
			filteredReviews = append(filteredReviews, r)
		}
	}

	return filteredReviews
}
