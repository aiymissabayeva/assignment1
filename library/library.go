package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	_, exists := l.Books[b.ID]
	if exists {
		return fmt.Errorf("Book with ID %s already exists", b.ID)
	}
	l.Books[b.ID] = b
	return nil
}
