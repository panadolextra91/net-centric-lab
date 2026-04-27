package database

import (
	"database/sql"
	"fmt"
	"log"

	"bookstore-api/pkg/models"
	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() error {
	var err error
	DB, err = sql.Open("sqlite3", "./bookstore.db")
	if err != nil {
		return err
	}

	createTables()
	seedData()

	return nil
}

func createTables() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS authors (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			bio TEXT,
			birth_year INTEGER,
			country TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS books (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			author_id INTEGER,
			isbn TEXT UNIQUE,
			price REAL NOT NULL CHECK(price > 0),
			stock INTEGER DEFAULT 0,
			published_year INTEGER,
			description TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(author_id) REFERENCES authors(id)
		);`,
		`CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE
		);`,
		`CREATE TABLE IF NOT EXISTS book_categories (
			book_id INTEGER,
			category_id INTEGER,
			PRIMARY KEY(book_id, category_id),
			FOREIGN KEY(book_id) REFERENCES books(id) ON DELETE CASCADE,
			FOREIGN KEY(category_id) REFERENCES categories(id) ON DELETE CASCADE
		);`,
	}

	for _, query := range queries {
		_, err := DB.Exec(query)
		if err != nil {
			log.Fatalf("Failed to create table: %v\nQuery: %s", err, query)
		}
	}
	fmt.Println("✓ Database tables ready")
}

func seedData() {
	var count int
	DB.QueryRow("SELECT COUNT(*) FROM authors").Scan(&count)
	if count > 0 {
		return
	}

	authors := []models.Author{
		{Name: "Alan Donovan", Bio: "Go team member", BirthYear: 1970, Country: "USA"},
		{Name: "Robert C. Martin", Bio: "Software engineer and author", BirthYear: 1952, Country: "USA"},
		{Name: "Gang of Four", Bio: "Design patterns pioneers", BirthYear: 0, Country: "Various"},
	}

	for _, a := range authors {
		DB.Exec("INSERT INTO authors (name, bio, birth_year, country) VALUES (?, ?, ?, ?)",
			a.Name, a.Bio, a.BirthYear, a.Country)
	}

	categories := []string{"Programming", "Software Engineering", "Design", "Go"}
	for _, c := range categories {
		DB.Exec("INSERT INTO categories (name) VALUES (?)", c)
	}

	books := []models.Book{
		{Title: "The Go Programming Language", AuthorID: 1, ISBN: "978-0134190440", Price: 39.99, Stock: 15, PublishedYear: 2015, Description: "Complete guide to Go"},
		{Title: "Clean Code", AuthorID: 2, ISBN: "978-0132350884", Price: 42.50, Stock: 45, PublishedYear: 2008, Description: "Handbook of Agile Software Craftsmanship"},
		{Title: "Design Patterns", AuthorID: 3, ISBN: "978-0201633610", Price: 54.99, Stock: 8, PublishedYear: 1994, Description: "Elements of Reusable Object-Oriented Software"},
		{Title: "Clean Architecture", AuthorID: 2, ISBN: "978-0134494166", Price: 39.99, Stock: 12, PublishedYear: 2017, Description: "A Craftsman's Guide to Software Structure and Design"},
		{Title: "Learning Go", AuthorID: 1, ISBN: "978-1492077213", Price: 19.99, Stock: 20, PublishedYear: 2021, Description: "An Idiomatic Approach to Real-World Go Programming"},
	}

	for _, b := range books {
		result, err := DB.Exec(
			"INSERT INTO books (title, author_id, isbn, price, stock, published_year, description) VALUES (?, ?, ?, ?, ?, ?, ?)",
			b.Title, b.AuthorID, b.ISBN, b.Price, b.Stock, b.PublishedYear, b.Description,
		)
		if err == nil {
			id, _ := result.LastInsertId()
			if b.AuthorID == 1 {
				DB.Exec("INSERT INTO book_categories (book_id, category_id) VALUES (?, ?)", id, 1)
				DB.Exec("INSERT INTO book_categories (book_id, category_id) VALUES (?, ?)", id, 4)
			} else if b.AuthorID == 2 {
				DB.Exec("INSERT INTO book_categories (book_id, category_id) VALUES (?, ?)", id, 2)
			} else {
				DB.Exec("INSERT INTO book_categories (book_id, category_id) VALUES (?, ?)", id, 3)
			}
		}
	}

	fmt.Println("✓ Sample data seeded")
}
