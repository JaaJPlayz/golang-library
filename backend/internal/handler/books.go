package handler

import (
	"net/http"
	"time"

	"jaajplayz/backend/internal/domain"
	"jaajplayz/backend/internal/service"
)

type bookPayload struct {
	Title         string `json:"title"`
	ISBN          string `json:"isbn"`
	PublishedYear int    `json:"published_year"`
	TotalCopies   int    `json:"total_copies"`
	AuthorID      string `json:"author_id"`
}

func (a *API) listBooks(w http.ResponseWriter, r *http.Request) {
	page, limit, err := parsePagination(r)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	books, total, err := a.service.ListBooks(
		r.Context(),
		r.URL.Query().Get("search"),
		page,
		limit,
	)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	if books == nil {
		books = []domain.Book{}
	}

	writeJSON(w, http.StatusOK, listResponse[domain.Book]{
		Data:  books,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

func (a *API) getBook(w http.ResponseWriter, r *http.Request) {
	book, err := a.service.GetBook(r.Context(), pathID(r))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, book)
}

func (a *API) createBook(w http.ResponseWriter, r *http.Request) {
	var payload bookPayload
	if err := decodeJSON(w, r, &payload); err != nil {
		a.writeError(w, r, err)
		return
	}

	book, err := a.service.CreateBook(r.Context(), service.CreateBookInput{
		Title:         payload.Title,
		ISBN:          payload.ISBN,
		PublishedYear: payload.PublishedYear,
		TotalCopies:   payload.TotalCopies,
		AuthorID:      payload.AuthorID,
	})
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, book)
}

func (a *API) updateBook(w http.ResponseWriter, r *http.Request) {
	var payload bookPayload
	if err := decodeJSON(w, r, &payload); err != nil {
		a.writeError(w, r, err)
		return
	}

	book, err := a.service.UpdateBook(r.Context(), pathID(r), service.UpdateBookInput{
		Title:         payload.Title,
		ISBN:          payload.ISBN,
		PublishedYear: payload.PublishedYear,
		TotalCopies:   payload.TotalCopies,
		AuthorID:      payload.AuthorID,
	})
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, book)
}

func (a *API) deleteBook(w http.ResponseWriter, r *http.Request) {
	if err := a.service.DeleteBook(r.Context(), pathID(r)); err != nil {
		a.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) borrowBook(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		MemberName  string `json:"member_name"`
		MemberEmail string `json:"member_email"`
		DueDate     string `json:"due_date"`
	}
	if err := decodeJSON(w, r, &payload); err != nil {
		a.writeError(w, r, err)
		return
	}

	dueDate, err := parseDate(payload.DueDate)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	loan, err := a.service.BorrowBook(r.Context(), pathID(r), service.BorrowInput{
		MemberName:  payload.MemberName,
		MemberEmail: payload.MemberEmail,
		DueDate:     dueDate,
	})
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, loan)
}

func parseDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, domain.Invalid("due_date must use the YYYY-MM-DD format.")
	}
	return parsed, nil
}
