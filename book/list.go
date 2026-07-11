package book

import (
	"strings"
	"sync"
)

type List struct {
	books map[string]Book
	mtx   sync.RWMutex
}

func NewList() *List {
	return &List{
		books: make(map[string]Book),
	}
}
func (l *List) AddBook(book Book) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	if _, ok := l.books[book.Title]; ok {
		return ErrBookAlreadyExists
	}
	l.books[book.Title] = book
	return nil
}
func (l *List) GetBook(title string) (Book, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	task, ok := l.books[title]
	if !ok {
		return Book{}, ErrBookNotFound
	}
	return task, nil
}
func (l *List) ListBooks() map[string]Book {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	tmp := make(map[string]Book, len(l.books))
	for k, v := range l.books {
		tmp[k] = v
	}
	return tmp
}
func (l *List) ListUncompletedBooks() map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()
	uncompletedBooks := make(map[string]Book)
	for title, book := range l.books {
		if !book.Completed {
			uncompletedBooks[title] = book
		}
	}
	return uncompletedBooks
}
func (l *List) ListCompletedBooks() map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()
	completedBooks := make(map[string]Book)
	for title, book := range l.books {
		if book.Completed {
			completedBooks[title] = book
		}
	}
	return completedBooks
}

func (l *List) ListAuthorBooks(author string) map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()
	authorBooks := make(map[string]Book)
	for title, book := range l.books {
		if strings.Contains(strings.ToLower(book.Author), strings.ToLower(author)) {
			authorBooks[title] = book
		}
	}
	return authorBooks
}
func (l *List) CompleteBook(title string) (Book, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	book, ok := l.books[title]
	if !ok {
		return Book{}, ErrBookNotFound
	}
	book.Complete()
	l.books[title] = book
	return book, nil
}

func (l *List) UncompleteBook(title string) (Book, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	book, ok := l.books[title]
	if !ok {
		return Book{}, ErrBookNotFound
	}
	book.Uncomplete()
	l.books[title] = book
	return book, nil
}
func (l *List) DeleteBook(title string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	_, ok := l.books[title]
	if !ok {
		return ErrBookNotFound
	}
	delete(l.books, title)
	return nil
}
