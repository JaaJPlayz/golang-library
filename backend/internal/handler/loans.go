package handler

import (
	"net/http"

	"jaajplayz/backend/internal/domain"
)

func (a *API) listLoans(w http.ResponseWriter, r *http.Request) {
	page, limit, err := parsePagination(r)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	loans, total, err := a.service.ListLoans(
		r.Context(),
		r.URL.Query().Get("search"),
		r.URL.Query().Get("status"),
		page,
		limit,
	)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	if loans == nil {
		loans = []domain.Loan{}
	}

	writeJSON(w, http.StatusOK, listResponse[domain.Loan]{
		Data:  loans,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

func (a *API) returnLoan(w http.ResponseWriter, r *http.Request) {
	loan, err := a.service.ReturnLoan(r.Context(), pathID(r))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, loan)
}
