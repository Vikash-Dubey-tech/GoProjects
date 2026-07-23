package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"log"
	"math/rand"

	"github.com/gorilla/mux"
)

type Movie struct {
	ID       string    `json:"id"`
	Isbn     string    `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
}

var Movies []Movie

func getMovies(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("content-type", "application/json")
	json.NewEncoder(w).Encode(Movies)
	return

}

func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")
	params := mux.Vars(r) //to access the vodyand urls

	for _, item := range Movies {
		if item.ID == params["id"] {
			json.NewEncoder(w).Encode(item)
			return
		}
	}
}

func createMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")
	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie)

	movie.ID = strconv.Itoa(rand.Intn(10000000))
	Movies = append(Movies, movie)
	json.NewEncoder(w).Encode(movie)

}

func deleteMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")
	params := mux.Vars(r) //to access the vodyand urls
	for ind, item := range Movies {
		if item.ID == params["id"] {
			Movies = append(Movies[:ind], Movies[ind+1:]...)
			json.NewEncoder(w).Encode(Movies) //send back the remaining movies
			return
		}
	}

	//no movie matched the id in the url
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "movie not found"})
}

func UpdateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json") //set json content type
	params := mux.Vars(r)

	//delete
	for ind, item := range Movies {
		if item.ID == params["id"] {
			Movies = append(Movies[:ind], Movies[ind+1:]...)

			//add
			var movie Movie
			_ = json.NewDecoder(r.Body).Decode(&movie)

			movie.ID = strconv.Itoa(rand.Intn(10000000))
			Movies = append(Movies, movie)
			json.NewEncoder(w).Encode(movie)
			return
		}
	}

}

func main() {
	//databse setup we are using

	Movies = append(Movies, Movie{ID: "1", Isbn: "438227", Title: "MOvieOne", Director: &Director{Firstname: "Vikassh", Lastname: "Dubey"}})

	r := mux.NewRouter() //initialise  a router in r

	//all 5 routes  are registerrend now
	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movies", createMovies).Methods("POST")
	r.HandleFunc("/movies/{id}", UpdateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovie).Methods("DELETE")

	fmt.Printf("server is running on port : 8080")
	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}

}
