package main

import (
	"fmt"

	"github.com/sarthakahuja07/reviews/entities"
	"github.com/sarthakahuja07/reviews/filter"
	"github.com/sarthakahuja07/reviews/service"
	"github.com/sarthakahuja07/reviews/sort"
	"github.com/sarthakahuja07/reviews/storage"
)

func main() {

	user1 := entities.User{
		ID:   1,
		Name: "Test user 1",
	}
	user2 := entities.User{
		ID:   2,
		Name: "Test user 2",
	}

	product1 := entities.Product{
		ID:   1,
		Name: "Test product 1",
	}
	// product2 := entities.Product{
	// 	ID:   2,
	// 	Name: "Test product 2",
	// }

	reviewStorage := storage.NewReviewStorage()
	reviewManager := service.NewReviewManager(reviewStorage)

	reviewManager.Create(product1, user1, 4, "test review")
	reviewManager.Create(product1, user2, 3, "test review 2")

	timeFilter := &filter.RatingFilter{
		MinRating: 2,
	}
	sort := &sort.TimeSort{}

	reviews := reviewManager.List(timeFilter, sort, product1.ID)
	fmt.Println(reviews)
	fmt.Println("-----------------")

	reviewManager.Delete(1)

	reviews = reviewManager.List(timeFilter, sort, product1.ID)
	fmt.Println(reviews)

}
