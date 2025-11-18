package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/ignisrex/scratch/internal/database"
)

func (apiCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request){

	type parameters struct {
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(r.Body)

	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil{
		log.Fatal("Error parsing json",err)
		respondWithError(w, 500, "Error parsing json")
		return
	}

	user, err := apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:	uuid.New(),
		CreatedAt:	time.Now().UTC(),
		UpdatedAt:	time.Now().UTC(),
		Name:	params.Name,
	})
	if err != nil{
		respondWithError(w, 400, fmt.Sprintf("Couldn't creating user: %v",err))
		return
	}

	respondWithJSON(w, 201, databaseUserToUser(user))
	
}

func handlerGetUser(w http.ResponseWriter, r *http.Request, user database.User){
	respondWithJSON(w,200, databaseUserToUser(user))
}

func (apiCfg *apiConfig) handlerGetPostsForUser(w http.ResponseWriter, r *http.Request, user database.User){
	posts, err := apiCfg.DB.GetPostsForUser(r.Context(),database.GetPostsForUserParams{
		UserID: user.ID,
		Limit: 15,
	})
	if err != nil{
		respondWithError(w, 400, fmt.Sprintf("Couldn't fetch posts for user: %v",err))
		return
	}

	respondWithJSON(w, 200, databasePostsToPosts(posts))
}
