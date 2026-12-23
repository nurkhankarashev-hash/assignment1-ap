package main

import (
	"errors"
	"fmt"
	"strings"
)

type Book struct {
	ID        int
	Available bool
}

type NotFoundError struct {
	ID int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("book %d not found", e.ID)
}

type ValidationError struct {
	Field   string
	Problem string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Problem)
}

var ErrUnavailable = errors.New("book is not available")

var catalog = []Book{
	{ID: 1, Available: true},
	{ID: 2, Available: false},
}

func FindBook(id int) (*Book, error) {
	for i := range catalog {
		if catalog[i].ID == id {
			return &catalog[i], nil
		}
	}
	return nil, &NotFoundError{ID: id}
}

func BorrowBook(id int, member string) error {
	if strings.TrimSpace(member) == "" {
		return ValidationError{Field: "member", Problem: "must not be empty"}
	}

	book, err := FindBook(id)
	if err != nil {
		return fmt.Errorf("borrow book %d: %w", id, err)
	}

	if !book.Available {
		return fmt.Errorf("borrow book %d: %w", id, ErrUnavailable)
	}

	book.Available = false
	return nil
}

func Status(err error) (int, string) {
	if err == nil {
		return 200, "OK"
	}

	var nf *NotFoundError
	if errors.As(err, &nf) {
		return 404, "Not Found"
	}

	var ve ValidationError
	if errors.As(err, &ve) {
		return 400, "Bad Request"
	}

	if errors.Is(err, ErrUnavailable) {
		return 409, "Conflict"
	}

	return 500, "Internal Server Error"
}

//checWrong (true) returns an error interface holding a concrete type (*NotFoundError)
//with a nil value. In Go, an interface is == nil only when both its type and value are nil.

func checkWrong(ok bool) error {
	var e *NotFoundError
	if !ok {
		e = &NotFoundError{ID: 0}
	}
	return e
}

func checkRight(ok bool) error {
	if !ok {
		return &NotFoundError{ID: 0}
	}
	return nil
}

func main() {
	requests := []struct {
		id     int
		member string
	}{
		{1, "Aruzhan"},
		{1, "Dias"},
		{42, "Dias"},
		{2, "   "},
	}

	for _, r := range requests {
		err := BorrowBook(r.id, r.member)
		code, text := Status(err)
		if err != nil {
			fmt.Printf("borrow(%d, %q): %d %s: %v\n", r.id, r.member, code, text, err)
		} else {
			fmt.Printf("borrow(%d, %q): %d %s\n", r.id, r.member, code, text)
		}
	}

	code, text := Status(errors.New("unknown"))
	fmt.Printf("unknown error: %d %s\n", code, text)

	fmt.Printf("checkWrong(true) == nil: %v\n", checkWrong(true) == nil)
	fmt.Printf("checkRight(true) == nil: %v\n", checkRight(true) == nil)
}
