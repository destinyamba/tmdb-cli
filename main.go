package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const baseUrl = `https://api.themoviedb.org/3/movie/`

type Movie struct {
	ID          int     `json:"id"`
	Title       string  `json:"original_title"`
	Popularity  float64 `json:"popularity"`
	ReleaseDate string  `json:"release_date"`
}

type TMDBResponse struct {
	Page         int     `json:"page"`
	Results      []Movie `json:"results"`
	TotalPages   int     `json:"total_pages"`
	TotalResults int     `json:"total_results"`
}

func main() {
	_ = godotenv.Load(".env")
	typePtr := flag.String("type", "playing", "Get a list of movies that are currently in theatres.")
	flag.Parse()
	var path string
	switch *typePtr {
	case "playing":
		path = "now_playing"
	case "popular":
		path = "popular"
	case "top":
		path = "top_rated"
	case "upcoming":
		path = "upcoming"
	default:
		os.Exit(1)
	}

	fmt.Println(strings.Repeat("*", 35))
	fmt.Printf("\tGetting %v movies\n", path)
	fmt.Println(strings.Repeat("*", 35))
	movies, err := fetch(path)
	if err != nil {
		log.Fatal(err)
	}

	for _, m := range movies {
		fmt.Printf("ID: %v\nTitle: %s\nPopularity: %.2f\nRelease Date: %s\n\n",
			m.ID, m.Title, m.Popularity, m.ReleaseDate)
	}

}

func fetch(path string) ([]Movie, error) {
	var tr TMDBResponse
	accessToken := os.Getenv("ACCESS_TOKEN")
	url := baseUrl + path

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal(err)
	}

	req.Header.Add("accept", "application/json")

	req.Header.Add("Authorization", "Bearer "+accessToken)

	res, err := http.DefaultClient.Do(req)

	defer res.Body.Close()

	if res.StatusCode != 200 {
		log.Fatal(err)
	}

	if err := json.NewDecoder(res.Body).Decode(&tr); err != nil {
		return nil, err
	}

	return tr.Results, nil
}
