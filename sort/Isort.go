package sort

import (
	"github.com/sarthakahuja07/reviews/entities"
)

type ISort interface {
	Apply(reviews []entities.Review, product int) []entities.Review
}
