package main

import (
	"errors"
	"fmt"
	"strings"
)

type NotFoundError struct {
	ID int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("book %d not found", e.ID)
}

type ValidationError struct {
	Field, Problem string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Problem)
}

var ErrUnavailable = errors.New("book is not available")

type Book struct {
	ID        int
	Available bool
}

var catalog = []Book{{1, true}, {2, false}}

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
		return ValidationError{"member", "must not be empty"}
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
	var nf *NotFoundError
	var ve ValidationError

	switch {
	case err == nil:
		return 200, "OK"
	case errors.As(err, &nf):
		return 404, "Not Found"
	case errors.As(err, &ve):
		return 400, "Bad Request"
	case errors.Is(err, ErrUnavailable):
		return 409, "Conflict"
	default:
		return 500, "Internal Server Error"
	}
}

func checkWrong(ok bool) error {
	var e *NotFoundError
	if !ok {
		e = &NotFoundError{ID: 0}
	}
	// The interface has a type, so it is not nil.
	return e
}

func checkRight(ok bool) error {
	if !ok {
		return &NotFoundError{ID: 0}
	}
	return nil
}

func borrow(id int, member string) {
	err := BorrowBook(id, member)
	code, msg := Status(err)

	fmt.Printf("borrow(%d, %q): %d %s", id, member, code, msg)
	if err != nil {
		fmt.Printf(": %v", err)
	}
	fmt.Println()
}

func main() {
	borrow(1, "Aruzhan")
	borrow(1, "Dias")
	borrow(42, "Dias")
	borrow(2, " ")

	code, msg := Status(errors.New("unknown error"))
	fmt.Printf("unknown error: %d %s\n", code, msg)

	fmt.Println("checkWrong(true) == nil:", checkWrong(true) == nil)
	fmt.Println("checkRight(true) == nil:", checkRight(true) == nil)
}
