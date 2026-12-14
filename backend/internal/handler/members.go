package handler

import (
	"net/http"

	"jaajplayz/backend/internal/domain"
	"jaajplayz/backend/internal/service"
)

type memberPayload struct {
	Name  string  `json:"name"`
	Email string  `json:"email"`
	Phone *string `json:"phone"`
}

func (a *API) listMembers(w http.ResponseWriter, r *http.Request) {
	page, limit, err := parsePagination(r)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	members, total, err := a.service.ListMembers(
		r.Context(),
		r.URL.Query().Get("search"),
		page,
		limit,
	)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	if members == nil {
		members = []domain.Member{}
	}

	writeJSON(w, http.StatusOK, listResponse[domain.Member]{
		Data:  members,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

func (a *API) getMember(w http.ResponseWriter, r *http.Request) {
	member, err := a.service.GetMember(r.Context(), pathID(r))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, member)
}

func (a *API) createMember(w http.ResponseWriter, r *http.Request) {
	var payload memberPayload
	if err := decodeJSON(w, r, &payload); err != nil {
		a.writeError(w, r, err)
		return
	}

	member, err := a.service.CreateMember(r.Context(), service.CreateMemberInput{
		Name:  payload.Name,
		Email: payload.Email,
		Phone: payload.Phone,
	})
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, member)
}

func (a *API) updateMember(w http.ResponseWriter, r *http.Request) {
	var payload memberPayload
	if err := decodeJSON(w, r, &payload); err != nil {
		a.writeError(w, r, err)
		return
	}

	member, err := a.service.UpdateMember(r.Context(), pathID(r), service.UpdateMemberInput{
		Name:  payload.Name,
		Email: payload.Email,
		Phone: payload.Phone,
	})
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, member)
}

func (a *API) deleteMember(w http.ResponseWriter, r *http.Request) {
	if err := a.service.DeleteMember(r.Context(), pathID(r)); err != nil {
		a.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
