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

func (apiCfg *apiConfig) handlerCreatePersonalNote(w http.ResponseWriter, r *http.Request, user database.User) {
	type Parameters struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in decoding json:%v", err))
		return
	}

	uidNull := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}

	note, err := apiCfg.DB.CreateNotes(r.Context(), database.CreateNotesParams{
		UserID:  uidNull,
		Title:   params.Title,
		Content: params.Content,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in note creation:%v", err))
		return
	}

	respondWithJson(w, 200, note)
}

func (apiCfg *apiConfig) handlerCreateTeamNote(w http.ResponseWriter, r *http.Request, user database.User) {
	type Parameters struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in decoding json:%v", err))
		return
	}

	tid := chi.URLParam(r, "team_id")
	tID, err := strconv.Atoi(tid)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in note creation:%v", err))
		return
	}

	teams, err := apiCfg.DB.GetTeamByID(r.Context(), int32(tID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("team does not exist:%v", err))
		return
	}

	tidNull := sql.NullInt32{
		Int32: int32(tID),
		Valid: true,
	}

	uidNull := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}

	canPost, err := apiCfg.DB.CheckTeamRole(r.Context(), database.CheckTeamRoleParams{
		TeamID: tidNull,
		UserID: uidNull,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("note addition error:%v", err))
		return
	}
	if canPost == "member" {
		respondWithError(w, 403, fmt.Sprintf("not authorised to edit:%v", err))
		return
	}

	note, err := apiCfg.DB.CreateTeamNotes(r.Context(), database.CreateTeamNotesParams{
		TeamID:  tidNull,
		UserID:  uidNull,
		Title:   params.Title,
		Content: params.Content,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in team note creation:%v", err))
		return
	}

	_, err = createActivityLog(r, apiCfg, teams, user, "added team note", int(note.ID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in activity logging:%v", err))
		return
	}

	respondWithJson(w, 200, note)

}

func (apiCfg *apiConfig) handlerGetAllPersonalNotes(w http.ResponseWriter, r *http.Request, user database.User) {
	uidNull := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}
	notes, err := apiCfg.DB.GetAllPersonalNotes(r.Context(), uidNull)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("notes do not exist:%v", err))
		return
	}
	respondWithJson(w, 200, notes)
}

func (apiCfg *apiConfig) handlerGetAllTeamNotes(w http.ResponseWriter, r *http.Request, user database.User) {
	teamid := chi.URLParam(r, "team_id")
	teamID, err := strconv.Atoi(teamid)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invalid URL:%v", err))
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

	notes, err := apiCfg.DB.GetAllTeamNotes(r.Context(), database.GetAllTeamNotesParams{
		TeamID: tidNull,
		UserID: uidNull,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("notes do not exist:%v", err))
		return
	}
	respondWithJson(w, 200, notes)
}

func (apiCfg *apiConfig) handlerEditTeamNotes(w http.ResponseWriter, r *http.Request, user database.User) {
	type Parameters struct {
		Content string `json:"content"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in decoding json:%v", err))
		return
	}

	noteid := chi.URLParam(r, "note_id")
	noteID, err := strconv.Atoi(noteid)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("invalid URL:%v", err))
		return
	}

	uidNull := sql.NullInt32{
		Int32: user.ID,
		Valid: true,
	}

	teamID, err := apiCfg.DB.GetTeamIdByNoteId(r.Context(), int32(noteID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("note does not exist:%v", err))
		return
	}

	role, err := apiCfg.DB.CheckTeamRole(r.Context(), database.CheckTeamRoleParams{
		TeamID: teamID,
		UserID: uidNull,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("user is not a team member:%v", err))
		return
	}

	if role == "member" {
		respondWithError(w, 403, fmt.Sprintf("not authorized to make edits:%v", err))
		return
	}

	version, err := apiCfg.DB.GetNoteVersion(r.Context(), int32(noteID))
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in getting note version:%v", err))
		return
	}

	version.Int32++

	nidNull := sql.NullInt32{
		Int32: int32(noteID),
		Valid: true,
	}
	_, err = apiCfg.DB.CreateActivityLog(r.Context(), database.CreateActivityLogParams{
		TeamID:   teamID,
		UserID:   uidNull,
		Action:   fmt.Sprintf("%v has added to the note:%v", user.Username, noteID),
		TargetID: nidNull,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in activity logging:%v", err))
		return
	}

	newNote, err := apiCfg.DB.UpdateNoteContent(r.Context(), database.UpdateNoteContentParams{
		Content: params.Content,
		Version: version,
		ID:      int32(noteID),
		TeamID:  teamID,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintln("error in adding note:", err))
		return
	}

	respondWithJson(w, 200, newNote)

}
