package storage

import "github.com/sarthakahuja07/reviews/entities"

// Create (rating + review => product)
// Update (rating + review => product)
// Delete (soft delete)
// Listing (sort this by rating / timestamp filter by rating, timestamp....)

type ReviewsRepo interface {
	Create(review *entities.Review) error
	Update(updatedReview *entities.Review, id int) error
	Delete(id int) error
	// GetById(id int) *entities.Review
	Listing(productId int) []entities.Review
}
