package handler

import (
	"net/http"

	"jaajplayz/backend/internal/domain"
	"jaajplayz/backend/internal/service"
)

type authorPayload struct {
	Name string  `json:"name"`
	Bio  *string `json:"bio"`
}

func (a *API) listAuthors(w http.ResponseWriter, r *http.Request) {
	page, limit, err := parsePagination(r)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	authors, total, err := a.service.ListAuthors(
		r.Context(),
		r.URL.Query().Get("search"),
		page,
		limit,
	)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	if authors == nil {
		authors = []domain.Author{}
	}

	writeJSON(w, http.StatusOK, listResponse[domain.Author]{
		Data:  authors,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

func (a *API) getAuthor(w http.ResponseWriter, r *http.Request) {
	author, err := a.service.GetAuthor(r.Context(), pathID(r))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, author)
}

func (a *API) createAuthor(w http.ResponseWriter, r *http.Request) {
	var payload authorPayload
	if err := decodeJSON(w, r, &payload); err != nil {
		a.writeError(w, r, err)
		return
	}

	author, err := a.service.CreateAuthor(r.Context(), service.CreateAuthorInput{
		Name: payload.Name,
		Bio:  payload.Bio,
	})
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, author)
}

func (a *API) updateAuthor(w http.ResponseWriter, r *http.Request) {
	var payload authorPayload
	if err := decodeJSON(w, r, &payload); err != nil {
		a.writeError(w, r, err)
		return
	}

	author, err := a.service.UpdateAuthor(r.Context(), pathID(r), service.UpdateAuthorInput{
		Name: payload.Name,
		Bio:  payload.Bio,
	})
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, author)
}

func (a *API) deleteAuthor(w http.ResponseWriter, r *http.Request) {
	if err := a.service.DeleteAuthor(r.Context(), pathID(r)); err != nil {
		a.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
