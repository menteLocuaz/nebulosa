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
		b := model.Book{} // Inicializado como valor, no puntero nil
		if err := rows.Scan(&b.ID, &b.Title, &b.Author); err != nil {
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
	q := `SELECT id, title, author FROM books WHERE id = $1`

	b := model.Book{} // Inicializado como valor
	err := s.db.QueryRow(q, id).Scan(&b.ID, &b.Title, &b.Author)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (s *store) Create(book *model.Book) (*model.Book, error) {
	// PostgreSQL no expone LastInsertId: el id se recupera con RETURNING.
	q := `INSERT INTO books (title, author) VALUES ($1, $2) RETURNING id`

	var id int
	if err := s.db.QueryRow(q, book.Title, book.Author).Scan(&id); err != nil {
		return nil, err
	}

	book.ID = id
	return book, nil
}

func (s *store) Update(id int, book *model.Book) (*model.Book, error) {
	q := `UPDATE books SET title = $1, author = $2 WHERE id = $3`

	_, err := s.db.Exec(q, book.Title, book.Author, id)
	if err != nil {
		return nil, err
	}
	book.ID = id
	return book, nil
}

func (s *store) Delete(id int) error {
	q := `DELETE FROM books WHERE id = $1`

	_, err := s.db.Exec(q, id)
	if err != nil {
		return err
	}
	return nil
}
