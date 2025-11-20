package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Fa3zzz/team_notes/internal/database"
)

func (apiCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type Parameters struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)

	params := Parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("error parsing json:%v", err))
		return
	}

	pass, err := hashPassword(params.Password)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("error setting password:%v", err))
		return
	}

	user, err := apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		Username:     params.Username,
		Email:        params.Email,
		PasswordHash: pass,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error in user creation;%v", err))
		return
	}
	respondWithJson(w, 201, user)
}

func (apiCfg *apiConfig) handlerUserLogin(w http.ResponseWriter, r *http.Request) {
	type Parameters struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)

	params := Parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("json decode error:%v", err))
		return
	}

	user, err := apiCfg.DB.GetUserByUsername(r.Context(), params.Username)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintln("Inavlid username / password:", err))
		return
	}

	correctPass := checkPassword(user.PasswordHash, params.Password)

	if correctPass {
		respondWithError(w, 400, fmt.Sprintln("Invalid credentials, please try again.."))
		return
	}
	loggedInUser, err := apiCfg.DB.UserLogin(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintln("login error:", err))
		return
	}
	respondWithJson(w, 200, loggedInUser)
}
