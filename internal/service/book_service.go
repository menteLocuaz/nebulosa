package service

import (
	"errors"

	"github.com/nebulosa/nebulosa/internal/model"
	"github.com/nebulosa/nebulosa/internal/store"
)

type service_book struct {
	store store.Store
}

func New(s store.Store) *service_book {
	return &service_book{store: s}
}

func (s *service_book) ObtenTodoLibros() ([]*model.Book, error) {
	return s.store.GetAll()
}

func (s *service_book) ObtenLibroId(id int) (*model.Book, error) {
	return s.store.GetById(id)
}

func (s *service_book) CrearLibro(libro model.Book) (*model.Book, error) {
	if libro.Title == "" {
		return nil, errors.New("necesita el titulo")
	}
	return s.store.Create(&libro)
}

func (s *service_book) ActulizarLibro(id int, libro model.Book) (*model.Book, error) {
	if libro.Title == "" {
		return nil, errors.New("necesita el titulo")
	}

	return s.store.Update(id, &libro)
}

func (s *service_book) EliminarLibro(id int) error {
	return s.store.Delete(id)
}
