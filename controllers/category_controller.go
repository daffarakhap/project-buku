package controllers

import (
	"project-buku/config"
	"project-buku/models"

	"github.com/gin-gonic/gin"
)

func GetCategories(c *gin.Context) {
	rows, err := config.DB.Query("SELECT id, name FROM categories")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		rows.Scan(&category.ID, &category.Name)
		categories = append(categories, category)
	}
	c.JSON(200, categories)
}

func CreateCategory(c *gin.Context) {
	var category models.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err := config.DB.QueryRow("INSERT INTO categories (name, created_by) VALUES ($1, $2) RETURNING id",
		category.Name, "admin").Scan(&category.ID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, category)
}

func GetCategoryByID(c *gin.Context) {
	id := c.Param("id")
	var category models.Category
	err := config.DB.QueryRow("SELECT id, name FROM categories WHERE id=$1", id).
		Scan(&category.ID, &category.Name)
	if err != nil {
		c.JSON(404, gin.H{"error": "Category not found"})
		return
	}
	c.JSON(200, category)
}

func DeleteCategory(c *gin.Context) {
	id := c.Param("id")
	res, err := config.DB.Exec("DELETE FROM categories WHERE id=$1", id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		c.JSON(404, gin.H{"error": "Category not found"})
		return
	}
	c.JSON(200, gin.H{"message": "Category deleted"})
}

func GetBooksByCategory(c *gin.Context) {
	id := c.Param("id")
	rows, err := config.DB.Query("SELECT id, title, total_page, thickness FROM books WHERE category_id=$1", id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var book models.Book
		rows.Scan(&book.ID, &book.Title, &book.TotalPage, &book.Thickness)
		books = append(books, book)
	}
	c.JSON(200, books)
}

