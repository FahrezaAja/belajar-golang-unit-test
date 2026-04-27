package repository

import "github.com/FahrezaAja/belajar-golang-unit-test/entity"

type CategoryRepository interface {
	FindByID(id string) *entity.Category
}
