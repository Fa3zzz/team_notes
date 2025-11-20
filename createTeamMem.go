package main

import (
	"database/sql"
	"net/http"

	"github.com/Fa3zzz/team_notes/internal/database"
)

func createTeamMemeber(r *http.Request, apiCfg *apiConfig, team database.Team, user database.User, role string) (database.TeamMember, error) {
	uidNull := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}
	tidNull := sql.NullInt32{
		Int32: team.ID,
		Valid: true,
	}
	teamMem, err := apiCfg.DB.AddTeamMember(r.Context(), database.AddTeamMemberParams{
		TeamID: tidNull,
		UserID: uidNull,
		Role:   role,
	})
	return teamMem, err
}
