package service

import (
	"time"

	"github.com/sarthakahuja07/reviews/entities"
	"github.com/sarthakahuja07/reviews/filter"
	"github.com/sarthakahuja07/reviews/sort"
	"github.com/sarthakahuja07/reviews/storage"
)

// type IReviewMangager interface {
// 	Create(product entities.Product, user entities.User, rating int, review string) error
// 	Update(reviewId int, review entities.Review) error
// 	Delete(reviewId int) error
// }

type ReviewImpl struct {
	reviewRepo storage.ReviewsRepo
}

func NewReviewManager(reviewRepo storage.ReviewsRepo) IReviewMangager {
	return &ReviewImpl{
		reviewRepo: reviewRepo,
	}

}

func (r *ReviewImpl) Create(product entities.Product, user entities.User, rating int, review string) error {
	//  business logic
	reviewEntity := entities.Review{
		Timestamp: time.Now(),
		Review:    review,
		Rating:    rating,
		User:      user,
		Product:   product,
		Media:     []string{},
	}

	err := r.reviewRepo.Create(&reviewEntity)
	if err != nil {
		return err
	}

	return nil
}

func (r *ReviewImpl) Delete(reviewId int) error {
	//  business logic

	err := r.reviewRepo.Delete(reviewId)
	if err != nil {
		return err
	}

	return nil
}

// func (r *ReviewImpl) Update(reviewId int, review entities.Review) error {
// 	//  business logic

// 	err := r.reviewRepo.Update(reviewId)
// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }

func (r *ReviewImpl) List(f filter.IFilter, s sort.ISort, productId int) []entities.Review {
	allReview := r.reviewRepo.Listing(productId)
	// applying filtet

	allReview = f.Apply(allReview, productId)

	// apply sort

	sortedReviews := s.Apply(allReview, productId)

	return sortedReviews
}
