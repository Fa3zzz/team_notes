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

func (apiCfg *apiConfig) handlerInviteUser(w http.ResponseWriter, r *http.Request, user database.User) {
	tid := chi.URLParam(r, "team_id")
	teamID, err := strconv.Atoi(tid)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invalid team:%v", err))
		return
	}

	tidNull := sql.NullInt32{
		Int32: int32(teamID),
		Valid: true,
	}

	uidNull := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}

	team, err := apiCfg.DB.GetTeamByID(r.Context(), int32(teamID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("team does not exist:%v", err))
		return
	}

	type Parameters struct {
		Email string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)

	params := Parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 40, fmt.Sprintf("error in parsing json:%v", err))
		return
	}

	invitedUser, err := apiCfg.DB.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("user does not exist:%v", err))
		return
	}

	_, err = apiCfg.DB.CreateInvitation(r.Context(), database.CreateInvitationParams{
		TeamID:          tidNull,
		InvitedEmail:    params.Email,
		InvitedByUserID: uidNull,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in sending invite:%v", err))
		return
	}

	_, err = createActivityLog(r, apiCfg, team, user, "invitation sent", int(invitedUser.ID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in activity logging:%v", err))
		return
	}

	type Resp struct {
		Msg string
	}

	respondWithJson(w, 200, Resp{
		Msg: fmt.Sprintf("%v invited by %v", invitedUser.Username, user.Username),
	})

}

func (apiCfg *apiConfig) handlerAcceptInvitation(w http.ResponseWriter, r *http.Request, user database.User) {
	invId := chi.URLParam(r, "invite_id")
	invID, err := strconv.Atoi(invId)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invalid URL:%v", err))
		return
	}
	invite, err := apiCfg.DB.GetInvitationById(r.Context(), int32(invID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invite does not exist:%v", err))
		return
	}

	team, err := apiCfg.DB.GetTeamByID(r.Context(), invite.TeamID.Int32)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("inviting team does not exist:%v", err))
		return
	}

	err = apiCfg.DB.AcceptOrDeclineInvitation(r.Context(), invite.InvitedEmail)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invite resolution error:%v", err))
		return
	}
	_, err = createTeamMemeber(r, apiCfg, team, user, "member")
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("member c=creation error:%v", err))
		return
	}
	_, err = createActivityLog(r, apiCfg, team, user, "invite accepted", int(invite.TeamID.Int32))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error logging activity:%v", err))
		return
	}

	type Resp struct {
		Msg string
	}
	respondWithJson(w, 200, Resp{
		Msg: "invite accepted",
	})
}

func (apiCfg *apiConfig) handlerDeclineRequest(w http.ResponseWriter, r *http.Request, user database.User) {
	invid := chi.URLParam(r, "invite_id")
	invID, err := strconv.Atoi(invid)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invalid URL:%v", err))
		return
	}

	invite, err := apiCfg.DB.GetInvitationById(r.Context(), int32(invID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invitation does not exist:%v", err))
		return
	}

	team, err := apiCfg.DB.GetTeamByID(r.Context(), invite.TeamID.Int32)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("team does not exist:%v", err))
		return
	}

	invitedUser, err := apiCfg.DB.GetUserByEmail(r.Context(), invite.InvitedEmail)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("user does not exist:%v", err))
		return
	}

	_, err = createActivityLog(r, apiCfg, team, invitedUser, "invite accepted", int(invitedUser.ID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in activity logging:%v", err))
		return
	}

	_, err = createTeam(r, apiCfg, team.Name, invitedUser)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in member creation:%v", err))
		return
	}

	err = apiCfg.DB.AcceptOrDeclineInvitation(r.Context(), invite.InvitedEmail)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invite resolution error:%v", err))
		return
	}
	type Resp struct {
		Msg string
	}

	respondWithJson(w, 200, Resp{
		Msg: "invite rejected",
	})

}

func (apiCfg *apiConfig) handlerChangeRole(w http.ResponseWriter, r *http.Request, user database.User) {
	teamid := chi.URLParam(r, "team_id")
	teamID, err := strconv.Atoi(teamid)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invalid URL:%v", err))
		return
	}

	uid := chi.URLParam(r, "user_id")
	uID, err := strconv.Atoi(uid)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invalid URL:%v", err))
		return
	}

	type Paramaters struct {
		Role string `json:"role"`
	}
	decoder := json.NewDecoder(r.Body)

	params := Paramaters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in decoding json:%v", err))
		return
	}

	team, err := apiCfg.DB.GetTeamByID(r.Context(), int32(teamID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("team does not exist:%v", err))
		return
	}

	userCh, err := apiCfg.DB.GetUserByID(r.Context(), int32(uID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("user does not exist:%v", err))
		return
	}

	tidNull := sql.NullInt32{
		Int32: int32(teamID),
		Valid: true,
	}

	uidNull := sql.NullInt32{
		Int32: int32(uID),
		Valid: true,
	}

	mem, err := apiCfg.DB.ChangeTeamMemberRole(r.Context(), database.ChangeTeamMemberRoleParams{
		TeamID: tidNull,
		UserID: uidNull,
		Role:   params.Role,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in role change:%v", err))
		return
	}
	_, err = createActivityLog(r, apiCfg, team, userCh, fmt.Sprintf("changed user role to :%v", params.Role), int(userCh.ID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error ing activity logging:%v", err))
		return
	}

	respondWithJson(w, 200, mem)
}
