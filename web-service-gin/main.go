package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

// albums slice to seed album data.
var albums = []Album{
	{ID: "1", Title: "Thank You Allah", Artist: "Maher Zain", Price: 10.99},
	{ID: "2", Title: "Forgive Me", Artist: "Maher Zain", Price: 11.99},
	{ID: "3", Title: "One", Artist: "Maher Zain", Price: 12.99},
	{ID: "4", Title: "Rahmatun Lil'Alameen", Artist: "Maher Zain", Price: 13.99},
	{ID: "5", Title: "Qalbi Fil Madinah", Artist: "Maher Zain", Price: 14.99},
	{ID: "6", Title: "Welcome Ramadan", Artist: "Omar Esa", Price: 10.49},
	{ID: "7", Title: "Astagfirullah", Artist: "Omar Esa", Price: 11.49},
	{ID: "8", Title: "The Way of the Tears", Artist: "Muhammad Al Muqit", Price: 9.99},
	{ID: "9", Title: "The Beauty of Existence", Artist: "Muhammad Al Muqit", Price: 10.99},
	{ID: "10", Title: "Soldiers of Allah", Artist: "Muhammad Al Muqit", Price: 11.99},
	// {ID: "11", Title: "Mountains of Friendship", Artist: "Muhammad Al Muqit", Price: 12.49},
	// {ID: "12", Title: "Anasheeds Vol. 10", Artist: "Muhammad Al Muqit", Price: 12.99},
	// {ID: "13", Title: "Allah Made Everything", Artist: "Zain Bhikha", Price: 12.99},
	// {ID: "14", Title: "Salam", Artist: "Ahmed Bukhatir", Price: 13.99},
	// {ID: "15", Title: "Hasanat", Artist: "Ahmed Bukhatir", Price: 14.49},
}

// getAlbums responds with the list of all albums as JSON.
func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// postAlbums adds an album from JSON received in the request body.
func postAlbums(c *gin.Context) {
	var newAlbum Album

	// Call BindJSON to bind the received JSON to newAlbum.
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

// getAlbumByID finds the album with the specified ID and returns it as JSON.
func getAlbumByID(c *gin.Context) {
	id := c.Param("id")

	// Loop through the list of albums.
	// If the album's ID matches the parameter, return it.
	// Otherwise, continue to the next album.
	for _, album := range albums {
		if album.ID == id {
			c.IndentedJSON(http.StatusOK, album)
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "No album found for ID"})
}

// main configures and starts the Gin server.
func main() {
	router := gin.Default()

	router.GET("/albums", getAlbums)
	router.POST("/albums", postAlbums)
	router.GET("/albums/:id", getAlbumByID)

	router.Run("localhost:8080")
}
