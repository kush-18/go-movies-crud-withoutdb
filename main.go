package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Movie struct {
	ID string `json:"id"`
	Isbn string `json:"isbn"`
	Title string `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	Firstname string `json:"firstname"`
	Lastname string `json:"lastname"`
}

func createMovie(w http.ResponseWriter,r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	var movie Movie 
	 json.NewDecoder(r.Body).Decode(&movie)
	movie.ID = strconv.Itoa(rand.Int()% 1000)
	movies = append(movies,movie)
	json.NewEncoder(w).Encode(movies)
}

func updateMovie(w http.ResponseWriter,r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	params := mux.Vars(r)



	for index,item := range movies {
		if(item.ID == params["id"]) {
			movies = append(movies[:index],movies[index + 1:]...)
			var movie Movie 
			json.NewDecoder(r.Body).Decode(&movie)
			movie.ID = params["id"]
			movies = append(movies,movie)
			json.NewEncoder(w).Encode(movies)
			return
		}
	}
}

func deleteMovie(w http.ResponseWriter,r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	params := mux.Vars(r)
	for index,item := range movies {
		if(item.ID == params["id"]) {
			movies = append(movies[:index],movies[index + 1:]...)
			json.NewEncoder(w).Encode(movies)
			return ;
		}
	}
}
func getMovie(w http.ResponseWriter,r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	params := mux.Vars(r)
	for _,item := range movies {
		if(item.ID == params["id"]) {
			json.NewEncoder(w).Encode(item)
			return ;
		}
	}
}
func getMovies(w http.ResponseWriter,r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(movies)
}
var movies[]Movie 
func main() {
	r := mux.NewRouter();
	movies = append(movies, Movie{ID: "1",Isbn: "43242566",Title: "Movie one",Director: &Director{Firstname: "John",Lastname: "Doe"}})
	movies = append(movies, Movie{ID: "2",Isbn: "4324566",Title: "Movie two",Director: &Director{Firstname: "Smith",Lastname: "Doe"}})
	r.HandleFunc("/movies",getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}",getMovie).Methods("GET")
	r.HandleFunc("/movies/{id}",updateMovie).Methods("PUT")
	r.HandleFunc("/movies",createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}",deleteMovie).Methods("DELETE")

	fmt.Printf("Server Starting at Port 8000\n")
	log.Fatal(http.ListenAndServe(":8000",r))

}