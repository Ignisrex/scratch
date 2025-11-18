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

func (apiCfg *apiConfig) handlerCreateFeed(w http.ResponseWriter, r *http.Request, user database.User){

	type parameters struct {
		Name string `json:"name"`
		URL string `json:"url"`
	}
	decoder := json.NewDecoder(r.Body)

	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil{
		log.Fatal("Error parsing json",err)
		respondWithError(w, 500, "Error parsing json")
		return
	}

	feed, err := apiCfg.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID:	uuid.New(),
		CreatedAt:	time.Now().UTC(),
		UpdatedAt:	time.Now().UTC(),
		Name:	params.Name,
		Url: params.URL,
		UserID: user.ID,
	})
	if err != nil{
		respondWithError(w, 400, fmt.Sprintf("Couldn't creating feed: %v",err))
		return
	}

	respondWithJSON(w, 201, databaseFeedToFeed(feed))
	
}

func (apiCfg *apiConfig) handlerGetFeeds(w http.ResponseWriter, r *http.Request){
	feeds, err := apiCfg.DB.GetsFeeds(r.Context())
	if err != nil{
		respondWithError(w, 400, fmt.Sprintf("Couldn't get feeds: %v",err))
		return
	}

	if feeds == nil {
		respondWithError(w,404, "No feeds available")
		return
	}

	respondWithJSON(w, 200, databaseFeedsToFeeds(feeds))
}
