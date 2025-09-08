package filter

import (
	"github.com/sarthakahuja07/reviews/entities"
)

type IFilter interface {
	Apply(reviews []entities.Review, product int) []entities.Review
}
