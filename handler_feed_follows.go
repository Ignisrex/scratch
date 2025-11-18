package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/ignisrex/scratch/internal/database"
)

func (apiCfg *apiConfig) handlerCreateFeedFollow(w http.ResponseWriter, r *http.Request, user database.User){

	type parameters struct {
		FeedID uuid.UUID `json:"feed_id"`
	}
	decoder := json.NewDecoder(r.Body)

	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil{
		log.Fatal("Error parsing json",err)
		respondWithError(w, 500, "Error parsing json")
		return
	}

	feedFollow, err := apiCfg.DB.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		ID:	uuid.New(),
		CreatedAt:	time.Now().UTC(),
		UpdatedAt:	time.Now().UTC(),
		UserID: user.ID,
		FeedID: params.FeedID,
	})
	if err != nil{
		respondWithError(w, 400, fmt.Sprintf("Couldn't follow feed: %v",err))
		return
	}

	respondWithJSON(w, 201, databaseFeedFollowToFeedFollow(feedFollow))
	
}

func (apiCfg *apiConfig) handlerGetFeedFollows(w http.ResponseWriter, r *http.Request, user database.User){
	feedFollows, err := apiCfg.DB.GetFeedFollows(r.Context(), user.ID)
	if err != nil{
		respondWithError(w, 400, fmt.Sprintf("Couldn't feed user follows: %v",err))
		return
	}

	respondWithJSON(w, 200, databaseFeedFollowsToFeedFollows(feedFollows))

}

func (apiCfg *apiConfig) handlerDeleteFeedFollow(w http.ResponseWriter, r *http.Request, user database.User){

	feedFollowIDStr := chi.URLParam(r,"feedFollowID")
	feedFollowID, err := uuid.Parse(feedFollowIDStr)
	if err != nil{
		log.Fatal("Error parsing feedFollowID",err)
		respondWithError(w, 500, "Error parsing Feed Follow ID")
		return
	}
	
	err = apiCfg.DB.DeleteFeedFollow(r.Context(), feedFollowID)

	if err != nil{
		respondWithError(w, 500, fmt.Sprintf("Couldn't unfollow feed: %v",err))
		return
	}

	respondWithJSON(w,200,struct{msg string}{msg:"Successfully unfollowed feed"})
}