package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"rest/book"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	bookList *book.List
}

func NewHTTPHandlers(bookList *book.List) *HTTPHandlers {
	return &HTTPHandlers{
		bookList: bookList,
	}
}

/*
pattern: /books
method: POST
info: JSON in HTTP request body

succeed:
 - status code: 201 Created
 - response body: JSON represent created book

failed:
 - status code: 400, 409, 500, ...
 - response body: JSON with error + time
*/

func (h *HTTPHandlers) HandleCreateBook(w http.ResponseWriter, r *http.Request) {
	var bookDTO BookDTO
	if err := json.NewDecoder(r.Body).Decode(&bookDTO); err != nil {
		errDTO := NewErrorDTO(err.Error())
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}
	if err := bookDTO.ValidateForCreate(); err != nil {
		errDTO := NewErrorDTO(err.Error())
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}
	newBook := book.NewBook(bookDTO.Title, bookDTO.Author, bookDTO.Pages)
	if err := h.bookList.AddBook(newBook); err != nil {
		errDTO := NewErrorDTO(err.Error())

		if errors.Is(err, book.ErrBookAlreadyExists) {
			http.Error(w, errDTO.ToString(), http.StatusConflict)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}
	b, err := json.MarshalIndent(newBook, "", "	")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}

/*
pattern: /books/{title}
method: GET
info: pattern

succeed:
 - status code: 200 Ok
 - respnse body: JSON represented found book

 failed:
 - status code: 400, 404, 500, ...
 - response body: JSON with error + time

*/

func (h *HTTPHandlers) HandleGetBook(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]
	currentBook, err := h.bookList.GetBook(title)
	if err != nil {
		errDTO := NewErrorDTO(err.Error())
		if errors.Is(err, book.ErrBookNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}
	b, err := json.MarshalIndent(currentBook, "", "    ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}

/*
pattern: /books
method: GET
info: -

succeed:
 - status code: 200 Ok
 - response body: JSON represented found books

 failed:
 - status code: 400, 500, ...
 - response body: JSON with error + time
*/

func (h *HTTPHandlers) HandleGetAllBooks(w http.ResponseWriter, r *http.Request) {
	books := h.bookList.ListBooks()
	b, err := json.MarshalIndent(books, "", "    ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}

/*
pattern: /books?completed=false
method: GET
info: query params

succeed:
 - status code: 200 Ok
 - response body: JSON represented found books

 failed:
 - status code: 400, 500, ...
 - response body: JSON with error + time

*/

func (h *HTTPHandlers) HandleGetAllUncompletedBooks(w http.ResponseWriter, r *http.Request) {
	uncompletedBooks := h.bookList.ListUncompletedBooks()
	b, err := json.MarshalIndent(uncompletedBooks, "", "    ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}
func (h *HTTPHandlers) HandleGetAllCompletedBooks(w http.ResponseWriter, r *http.Request) {
	completedBooks := h.bookList.ListCompletedBooks()
	b, err := json.MarshalIndent(completedBooks, "", "    ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}
func (h *HTTPHandlers) HandleGetAllAuthorBooks(w http.ResponseWriter, r *http.Request) {
	authorParam := r.URL.Query().Get("author")
	books := make(map[string]book.Book)
	if authorParam == "" {
		books = h.bookList.ListBooks()
	} else {
		books=h.bookList.ListAuthorBooks(authorParam)
	}
	
	b, err := json.MarshalIndent(books, "", "    ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}

/*
pattern: /books/{title}
method: PATCH
info: pattern + JSON in request body

succeed:
 - status code: 200 Ok
 - response body: JSON represented changed books

 failed:
 - status code: 400, 409, 500, ...
 - response body: JSON with error + time

*/

func (h *HTTPHandlers) HandleCompleteBook(w http.ResponseWriter, r *http.Request) {
	var completedDTO CompletedDTO
	if err := json.NewDecoder(r.Body).Decode(&completedDTO); err != nil {
		errDTO := NewErrorDTO(err.Error())
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}
	title := mux.Vars(r)["title"]
	var (
		changedBook book.Book
		err         error
	)
	if completedDTO.Complete {
		changedBook, err = h.bookList.CompleteBook(title)
	} else {
		changedBook, err = h.bookList.UncompleteBook(title)
	}
	if err != nil {
		errDTO := NewErrorDTO(err.Error())
		if errors.Is(err, book.ErrBookNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}
	b, err := json.MarshalIndent(changedBook, "", "    ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}

}

/*
pattern: /books/{title}
method: DELETE
info: pattern

succeed:
 - status code: 204 No Content
 - response body: -

 failed:
 - status code: 400, 404, 500, ...
 - response body: JSON with error + time

*/

func (h *HTTPHandlers) HandleDeleteBook(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]
	if err := h.bookList.DeleteBook(title); err != nil {
		errDTO := NewErrorDTO(err.Error())
		if errors.Is(err, book.ErrBookNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)

}
