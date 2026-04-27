package service

import "github.com/FahrezaAja/belajar-golang-unit-test/repository"
import "github.com/FahrezaAja/belajar-golang-unit-test/entity"
import "errors"

type CategoryService struct {
	Repository repository.CategoryRepository
}

func (service CategoryService) Get(id string) (*entity.Category, error) {
	category := service.Repository.FindByID(id)
	if category == nil {
		return category, errors.New("Category not found")
	} else {
		return category, nil
	}
}