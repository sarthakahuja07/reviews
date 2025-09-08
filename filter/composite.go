package filter

import (
	"github.com/sarthakahuja07/reviews/entities"
)

type CompositeFilter struct {
	filters []IFilter
}

func (f *CompositeFilter) Apply(reviews []entities.Review, product int) []entities.Review {
	// var filteredReviews []entities.Review
	// for _, r := range reviews {
	// 	if r.Timestamp.After(f.start) && r.Timestamp.Before(f.end) {
	// 		filteredReviews = append(filteredReviews, r)
	// 	}
	// }

	for _, f := range f.filters {
		reviews = f.Apply(reviews, product)
	}

	return reviews
}
