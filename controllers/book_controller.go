package controllers

import (
	"project-buku/config"
	"project-buku/models"

	"github.com/gin-gonic/gin"
)

func GetBooks(c *gin.Context) {
	rows, err := config.DB.Query("SELECT id, title, release_year, total_page, thickness FROM books")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var book models.Book
		rows.Scan(&book.ID, &book.Title, &book.ReleaseYear, &book.TotalPage, &book.Thickness)
		books = append(books, book)
	}
	c.JSON(200, books)
}

func CreateBook(c *gin.Context) {
	var book models.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if book.ReleaseYear < 1980 || book.ReleaseYear > 2024 {
		c.JSON(400, gin.H{"error": "release_year must be between 1980 and 2024"})
		return
	}

	if book.TotalPage > 100 {
		book.Thickness = "tebal"
	} else {
		book.Thickness = "tipis"
	}

	err := config.DB.QueryRow(
		`INSERT INTO books (title, description, image_url, release_year, price, total_page, thickness, category_id, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
		book.Title, book.Description, book.ImageURL, book.ReleaseYear, book.Price, book.TotalPage,
		book.Thickness, book.CategoryID, "admin").Scan(&book.ID)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, book)
}

func GetBookByID(c *gin.Context) {
	id := c.Param("id")
	var book models.Book
	err := config.DB.QueryRow("SELECT id, title, release_year, total_page, thickness FROM books WHERE id=$1", id).
		Scan(&book.ID, &book.Title, &book.ReleaseYear, &book.TotalPage, &book.Thickness)
	if err != nil {
		c.JSON(404, gin.H{"error": "Book not found"})
		return
	}
	c.JSON(200, book)
}

func DeleteBook(c *gin.Context) {
	id := c.Param("id")
	res, err := config.DB.Exec("DELETE FROM books WHERE id=$1", id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		c.JSON(404, gin.H{"error": "Book not found"})
		return
	}
	c.JSON(200, gin.H{"message": "Book deleted"})
}
