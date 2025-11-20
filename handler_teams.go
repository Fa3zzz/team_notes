package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Fa3zzz/team_notes/internal/database"
	"github.com/go-chi/chi/v5"
)

func (apiCfg *apiConfig) handlerCreateTeam(w http.ResponseWriter, r *http.Request, user database.User) {
	type Parameters struct {
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in team creation:%v", err))
		return
	}

	team, err := createTeam(r, apiCfg, params.Name, user)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in team creation:%v", err))
		return
	}

	_, err = createTeamMemeber(r, apiCfg, team, user, "admin")

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in member addition:%v", err))
		return
	}

	_, err = createActivityLog(r, apiCfg, team, user, "team created", int(team.ID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in activity logging:%v", err))
		return
	}

	respondWithJson(w, 200, team)

}

func (apiCfg *apiConfig) handlerGetAllTeams(w http.ResponseWriter, r *http.Request, user database.User) {
	uidNull := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}

	teams, err := apiCfg.DB.GetAllTeamsForUser(r.Context(), uidNull)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("user's teams not found:%v", err))
		return
	}

	respondWithJson(w, 200, teams)

}

func (apiCfg *apiConfig) handlerDeleteTeam(w http.ResponseWriter, r *http.Request, user database.User) {
	teamid := chi.URLParam(r, "team_id")
	teamID, err := strconv.Atoi(teamid)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invalid team:%v", err))
		return
	}

	team, err := apiCfg.DB.GetTeamByID(r.Context(), int32(teamID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("team does not exist:%v", err))
		return
	}

	_, err = createActivityLog(r, apiCfg, team, user, "team deletion", teamID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in activity logging:%v", err))
		return
	}

	err = apiCfg.DB.DeleteTeam(r.Context(), int32(teamID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in team deletion:%v", err))
	}

	type Resp struct {
		Msg string
	}

	respondWithJson(w, 200, Resp{
		Msg: fmt.Sprintf("team id:%v was deleted by %v", teamID, user.Username),
	})
}
