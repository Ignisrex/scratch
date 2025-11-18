package main

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/ignisrex/scratch/internal/database"
)

type SafeURLSet struct {
    mu sync.RWMutex
    m  map[string]struct{}
}


func startScrapping(db *database.Queries, concurrency int, timeBetweenRequest time.Duration){
	log.Printf("Scrapping on %v goroutines ever %v duration", concurrency, timeBetweenRequest)
	saved := initSavedPosts(db)
	
	ticker := time.NewTicker(timeBetweenRequest)
	for ; ; <-ticker.C {
		feeds, err := db.GetNextFeedsToFetch(context.Background(), int32(concurrency))
		if err != nil{
			log.Println("error fetching feeds:", err)
			continue
		}

		wg := &sync.WaitGroup{}
		for _, feed:= range feeds {
			wg.Add(1)
			go scrapFeed(db, saved, wg, feed)
		}
		wg.Wait()
	}
}

func scrapFeed(db *database.Queries, saved *SafeURLSet, wg *sync.WaitGroup, feed database.Feed){
	defer wg.Done()

	_,err := db.MarkFeedAsFetched(context.Background(), feed.ID)
	if err != nil{
		log.Println("Error marking feed as fetched:",err)
		return
	}

	rssFeed, err := urlToFeed(feed.Url)
	if err != nil{
		log.Println("Error fetching feed:",err)
		return
	}

	for _, item := range rssFeed.Channel.Item{

		//check if post already save
		if !saved.Add(item.Link){
			//already saved so skip
			continue
		}

		description := sql.NullString{}
		if item.Description != ""{
			description.String = item.Description
			description.Valid = true
		}

		pubAt, err:= time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil{
			log.Printf("Unable to parse publish data -> %v and err -> %v \n",item.PubDate, err)
			continue
		}

		_, err = db.CreatePost(context.Background(), database.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Title: item.Title,
			Description:description,
			PublishedAt: pubAt,
			Url: item.Link,
			FeedID: feed.ID,
		})
		if err != nil{
			log.Println("Couldnt create post")
		}
	}

	log.Printf("Feed %s collected, %v posts found", feed.Name, len(rssFeed.Channel.Item))

}

func initSavedPosts(db *database.Queries) *SafeURLSet{
	urls, err := db.GetPostsUrl(context.Background())
	if err!= nil{
		log.Println("Couldnt initialize list of saved posts")
	}
	
	saved := &SafeURLSet{
		mu: sync.RWMutex{},
		m: make(map[string]struct{}, len(urls)+10),
	}


	for _, url := range urls{
		saved.m[url] = struct{}{}
	}

	return saved;
}


func (s *SafeURLSet) Add(url string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.m[url]

	if  exists {
		return false
	}

	s.m[url] = struct{}{}
	return true
}
