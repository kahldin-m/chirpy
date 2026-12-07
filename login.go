package main

import (
	"encoding/json"
	"net/http"
	"time"

	"chirpy/internal/auth"
	"chirpy/internal/database"
)


func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters")
		return
	}

	user, err := cfg.db.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, 401, "Incorrect email or password")
		return
	}


	pass, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if !pass || err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	token, err := auth.MakeJWT(user.ID, cfg.serverSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error ocurred")
		return
	}

	refreshTknStr := auth.MakeRefreshToken()
	_, err = cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token: refreshTknStr,
		UserID: user.ID,
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating refresh token")
		return
	}
	
	respondWithJSON(w, http.StatusOK, User{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
		Token: token,
		RefreshToken: refreshTknStr,
	})
}


func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	tokenStr, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "401: authorization failed to get bearer token from header")
		return
	}
	user, err := cfg.db.GetUserFromRefreshToken(r.Context(), tokenStr)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "401: authorization server failed to match bearer token")
		return
	}

	newAccessToken, err := auth.MakeJWT(user.ID, cfg.serverSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "server-side failure")
		return
	}

	type response struct {
		Payload string `json:"token"`
	}
	respondWithJSON(w, http.StatusOK, response{newAccessToken})
}