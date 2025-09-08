package service

import (
	"github.com/sarthakahuja07/reviews/entities"
	"github.com/sarthakahuja07/reviews/filter"
	"github.com/sarthakahuja07/reviews/sort"
)

type IReviewMangager interface {
	Create(product entities.Product, user entities.User, rating int, review string) error
	// Update(reviewId int, review entities.Review) error
	Delete(reviewId int) error
	List(f filter.IFilter, s sort.ISort, productId int) []entities.Review
}
