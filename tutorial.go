package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// TutorialHandler reads or updates the signed-in user's preference for one tutorial.
func TutorialHandler(w http.ResponseWriter, r *http.Request) {
	session, err := getSession(r)
	if err != nil {
		SendError(w, SERVER_ERROR_MESSAGE, http.StatusInternalServerError)
		return
	}
	userID, ok := session.Values["user_id"].(int64)
	if !ok {
		SendError(w, PERMISSION_ERROR_MESSAGE, http.StatusUnauthorized)
		return
	}
	page := mux.Vars(r)["page"]
	w.Header().Set("Cache-Control", "no-store")

	if r.Method == "GET" {
		status := struct {
			UserID  int64 `json:"user_id"`
			Enabled bool  `json:"enabled"`
			Saved   bool  `json:"saved"`
		}{UserID: userID, Enabled: true}

		err := db.QueryRowContext(r.Context(),
			"SELECT enabled FROM tutorial_preferences WHERE user_id = $1 AND page = $2",
			userID, page).Scan(&status.Enabled)
		if err != nil && err != sql.ErrNoRows {
			log.Printf("Tutorial GET - Unable to load preference: %v", err)
			SendError(w, DATABASE_ERROR_MESSAGE, http.StatusInternalServerError)
			return
		}
		// Distinguish the default from an explicit preference during browser migration.
		status.Saved = err == nil
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(status)
		return
	}

	var update struct {
		Enabled *bool `json:"enabled"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&update) != nil || update.Enabled == nil || decoder.Decode(&struct{}{}) != io.EOF {
		SendError(w, REQUEST_ERROR_MESSAGE, http.StatusBadRequest)
		return
	}

	_, err = db.ExecContext(r.Context(), `INSERT INTO tutorial_preferences (user_id, page, enabled)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, page) DO UPDATE SET enabled = EXCLUDED.enabled`,
		userID, page, *update.Enabled)
	if err != nil {
		log.Printf("Tutorial PUT - Unable to save preference: %v", err)
		SendError(w, DATABASE_ERROR_MESSAGE, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
