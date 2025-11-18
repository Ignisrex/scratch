package main

import (
	"net/http"
	"fmt"

	"github.com/ignisrex/scratch/internal/database"
	"github.com/ignisrex/scratch/internal/auth"
)

type authedHandler func(http.ResponseWriter, *http.Request, database.User)

func (apiCfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request){
		 apiKey, err := auth.GetAPIKey(r.Header)
		if err != nil{
			respondWithError(w,400,err.Error())
			return
		}

		user,err := apiCfg.DB.GetUserByAPIKey(r.Context(), apiKey)
		if err != nil{
			respondWithError(w, 400, fmt.Sprintf("Couldn't find user details: %v",err))
			return
		}

		handler(w, r, user)
	}
}