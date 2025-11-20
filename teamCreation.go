package main

import (
	"database/sql"
	"net/http"

	"github.com/Fa3zzz/team_notes/internal/database"
)

func createTeam(r *http.Request, apiCfg *apiConfig, teamName string, user database.User) (database.Team, error) {
	uidNull := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}

	team, err := apiCfg.DB.CreateTeam(r.Context(), database.CreateTeamParams{
		OwnerID: uidNull,
		Name:    teamName,
	})
	return team, err
}
