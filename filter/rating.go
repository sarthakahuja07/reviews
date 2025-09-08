package filter

import "github.com/sarthakahuja07/reviews/entities"

type RatingFilter struct {
	MinRating int
}

func (f *RatingFilter) Apply(reviews []entities.Review, product int) []entities.Review {
	var filteredReviews []entities.Review
	for _, r := range reviews {
		if r.Rating > f.MinRating {
			filteredReviews = append(filteredReviews, r)
		}
	}

	return filteredReviews
}
