package store

import (
	"database/sql"

	"github.com/nebulosa/nebulosa/internal/model"
)

type Store interface {
	GetAll() ([]*model.Book, error)
	GetById(id int) (*model.Book, error)
	Create(book *model.Book) (*model.Book, error)
	Update(id int, book *model.Book) (*model.Book, error)
	Delete(id int) error
}

type store struct {
	db *sql.DB
}

func New(db *sql.DB) Store {
	return &store{db: db}
}

func (s *store) GetAll() ([]*model.Book, error) {
	q := `SELECT id, title, author FROM books`
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []*model.Book
	for rows.Next() {
		var b model.Book // Inicializado como valor, no puntero nil
		if err := rows.Scan(b.id, b.title, b.author); err != nil {
			return nil, err
		}
		books = append(books, &b)
	}

	// Verificar errores ocurridos durante la iteración
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return books, nil
}

func (s *store) GetById(id int) (*model.Book, error) {
	q := `SELECT id, title, author FROM books WHERE id = ?`

	var b model.Book // Inicializado como valor
	err := s.db.QueryRow(q, id).Scan(&b.ID, &b.Title, &b.Author)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (s *store) Create(book *model.Book) (*model.Book, error) {
	q := `INSERT INTO books (title, author) VALUES (?, ?)`

	resp, err := s.db.Exec(q, book.title, book.author)
	if err != nil {
		return nil, err
	}

	id, err := resp.LastInsertId()
	if err != nil {
		return nil, err
	}

	book.ID = int(id)
	return book, nil
}

func (s *store) Update(id int, book *model.Book) (*model.Book, error) {
	// TODO: HACER ESTO
	return nil, nil
}

func (s *store) Delete(id int) error {
	// TODO: HACER ESTO
	return nil
}
