package main

import (
	"database/sql"
	"net/http"

	"github.com/Fa3zzz/team_notes/internal/database"
)

func createActivityLog(r *http.Request, apiCfg *apiConfig, team database.Team, user database.User, action string, targetID int) (database.ActivityLog, error) {

	uidNull := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}
	tidNull := sql.NullInt32{
		Int32: team.ID,
		Valid: true,
	}
	taridNull := sql.NullInt32{
		Int32: int32(targetID),
		Valid: true,
	}

	activityLog, err := apiCfg.DB.CreateActivityLog(r.Context(), database.CreateActivityLogParams{
		TeamID:   tidNull,
		UserID:   uidNull,
		Action:   action,
		TargetID: taridNull,
	})
	return activityLog, err
}
