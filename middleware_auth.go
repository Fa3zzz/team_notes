package main

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/Fa3zzz/team_notes/internal/auth"
	"github.com/Fa3zzz/team_notes/internal/database"
)

type authedHandler func(http.ResponseWriter, *http.Request, database.User)

func (apiCfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetApikey(r.Header)
		if err != nil {
			respondWithError(w, 400, fmt.Sprintln("Auth error:", err))
			return
		}

		nullApikey := sql.NullString{
			String: apiKey,
			Valid:  true,
		}

		user, err := apiCfg.DB.GetUserByApiKey(r.Context(), nullApikey)
		if err != nil {
			respondWithError(w, 400, fmt.Sprintln("Couldn't get user:", err))
			return
		}
		handler(w, r, user)
	}
}
