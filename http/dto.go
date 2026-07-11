package http

import (
	"encoding/json"
	"errors"
	"time"
)

type BookDTO struct {
	Title  string
	Author string
	Pages  int
}

type ErrorDTO struct {
	Message string
	Time    time.Time
}
type CompletedDTO struct{
	Complete bool
}

func (b BookDTO) ValidateForCreate() error {
	if b.Title == "" {
		return errors.New("title is empty")
	}
	if b.Author == "" {
		return errors.New("author is empty")
	}
	if b.Pages == 0 {
		return errors.New("pages is empty")
	}
	return nil
}



func NewErrorDTO(message string) ErrorDTO {
	return ErrorDTO{
		Message: message,
		Time: time.Now(),
	}
}

func (e ErrorDTO) ToString() string {
	b, err := json.MarshalIndent(e, "", "	")
	if err != nil {
		panic(err)
	}
	return string(b)
}
