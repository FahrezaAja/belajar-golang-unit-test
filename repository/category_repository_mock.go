package repository

import "github.com/stretchr/testify/mock"
import "github.com/FahrezaAja/belajar-golang-unit-test/entity"


type CategoryRepositoryMock struct {
	Mock mock.Mock
}

func (repository *CategoryRepositoryMock) FindByID(Id string) *entity.Category {
	arguments := repository.Mock.Called(Id)
	if arguments.Get(0) == nil {
		return nil
	} else {
		category := arguments.Get(0).(entity.Category)
		return &category
	}
}