package storage

import (
	"github.com/sarthakahuja07/reviews/entities"
)

// type ReviewsRepo interface {
// 	Create(review *entities.Review) error
// 	Update(updatedReview *entities.Review, id int) error
// 	Delete(id int) error
// 	// GetById(id int) *entities.Review
// 	// Listing(sort, filtering, pagination (l + o) ) []entities.Reviews
// }

type StorageImpl struct {
	reviews map[int]entities.Review
	nextId  int
}

func NewReviewStorage() ReviewsRepo {
	return &StorageImpl{
		reviews: make(map[int]entities.Review),

		nextId: 1,
	}

}

func (s *StorageImpl) Create(review *entities.Review) error {
	review.ID = s.nextId
	s.nextId++

	s.reviews[review.ID] = *review

	return nil
}

func (s *StorageImpl) Update(updatedReview *entities.Review, id int) error {
	// productId := review.Product.ID
	// review.ID = s.nextId
	// s.nextId++

	s.reviews[id] = *updatedReview

	// s.reviews[productId] = append(s.reviews[productId], *review)

	return nil
}

func (s *StorageImpl) Delete(id int) error {
	delete(s.reviews, id)
	return nil
}

func (s *StorageImpl) Listing(productId int) []entities.Review {
	var reviews []entities.Review

	for _, r := range s.reviews {
		if r.Product.ID == productId {
			reviews = append(reviews, r)
		}
	}

	return reviews
}
