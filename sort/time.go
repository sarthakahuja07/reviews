package sort

import (
	"sort"

	"github.com/sarthakahuja07/reviews/entities"
)

type TimeSort struct {
}

func (f *TimeSort) Apply(reviews []entities.Review, product int) []entities.Review {
	// var sortedReviews []entities.Review
	// for _, r := range reviews {
	// 	if r.Timestamp.After(f.start) && r.Timestamp.Before(f.end) {
	// 		filteredReviews = append(filteredReviews, r)
	// 	}
	// }

	// return filteredReviews

	sort.Slice(reviews, func(i, j int) bool {
		return reviews[i].Timestamp.Before(reviews[j].Timestamp)
	})

	return reviews
}
