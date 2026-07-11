package book

import "time"

type Book struct {
	Title       string
	Author      string
	Pages       int
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}

func NewBook(title string, author string, pages int) Book {
	return Book{
		Title:       title,
		Author:      author,
		Pages:       pages,
		Completed:   false,
		CreatedAt:   time.Now(),
		CompletedAt: nil,
	}
}
func (b *Book) Complete() {
	completeTime := time.Now()
	b.Completed = true
	b.CompletedAt = &completeTime

}
func (b *Book) Uncomplete() {
	b.Completed = false
	b.CompletedAt = nil
}
