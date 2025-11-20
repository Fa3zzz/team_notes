package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/Fa3zzz/team_notes/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("No env file found..")
	}

	portStr := os.Getenv("PORT")
	if portStr == "" {
		log.Fatal("No PORT found in .env file..")
	}

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("No DB_URL found in the .env file")
	}

	conn, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatalf("DB connection unsucessful..:%v", err)
	}
	err = conn.Ping()
	if err != nil {
		log.Fatalf("Couldn't ping server:%v", err)
	}

	apiCfg := apiConfig{
		DB: database.New(conn),
	}

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"LINK"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	notesRouter := chi.NewRouter()

	notesRouter.Get("/healthz", handlerHealthz)
	notesRouter.Post("/register", apiCfg.handlerCreateUser)
	notesRouter.Post("/login", apiCfg.handlerUserLogin)
	notesRouter.Post("/teams", apiCfg.middlewareAuth(apiCfg.handlerCreateTeam))
	notesRouter.Get("/teams", apiCfg.middlewareAuth(apiCfg.handlerGetAllTeams))
	notesRouter.Delete("/teams/{team_id}", apiCfg.middlewareAuth(apiCfg.handlerDeleteTeam))
	notesRouter.Post("/teams/{team_id}/invite", apiCfg.middlewareAuth(apiCfg.handlerInviteUser))
	notesRouter.Post("/teams/{invite_id}/accept", apiCfg.middlewareAuth(apiCfg.handlerAcceptInvitation))
	notesRouter.Post("/teams/{invite_id}/decline", apiCfg.middlewareAuth(apiCfg.handlerDeclineRequest))
	notesRouter.Patch("/teams/{team_id}/members/{user_id}/role", apiCfg.middlewareAuth(apiCfg.handlerChangeRole))
	notesRouter.Post("/notes", apiCfg.middlewareAuth(apiCfg.handlerCreatePersonalNote))
	notesRouter.Post("/teams/{team_id}/notes", apiCfg.middlewareAuth(apiCfg.handlerCreateTeamNote))
	notesRouter.Get("/notes", apiCfg.middlewareAuth(apiCfg.handlerGetAllPersonalNotes))
	notesRouter.Get("/teams/{team_id}/notes", apiCfg.middlewareAuth(apiCfg.handlerGetAllTeamNotes))
	notesRouter.Patch("/notes/{note_id}", apiCfg.middlewareAuth(apiCfg.handlerEditTeamNotes))

	router.Mount("/notes", notesRouter)

	srvr := &http.Server{
		Handler: router,
		Addr:    ":" + portStr,
	}
	log.Printf("Server starting on port:%v", portStr)
	err = srvr.ListenAndServe()
	if err != nil {
		log.Fatalf("Error starting server:%v", err)
	}

}
