package main

import (
	"net/http"

	"chirpy/internal/auth"
)


func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "400: couldn't find token")
		return
	}
	err = cfg.db.RevokeToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "500: something went wrong")
		return
	}

	w.WriteHeader(204)
}