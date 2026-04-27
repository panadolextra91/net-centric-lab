package main

import (
	"fmt"
	"log"

	bookpb "book-catalog-grpc/proto"
	"google.golang.org/protobuf/proto"
)

func main() {
	// Create a Book
	book := &bookpb.Book{
		Id:            1,
		Title:         "The Go Programming Language",
		Author:        "Alan Donovan",
		Isbn:          "978-0134190440",
		Price:         39.99,
		Stock:         15,
		PublishedYear: 2015,
	}

	fmt.Printf("Book: %v\n", book)

	// Create DetailedBook with category and tags
	detailedBook := &bookpb.DetailedBook{
		Book:        book,
		Category:    bookpb.BookCategory_NONFICTION,
		Description: "The definitive guide to Go programming.",
		Tags:        []string{"programming", "go", "technical"},
		Rating:      4.5,
	}

	fmt.Printf("\nDetailed Book: %v\n", detailedBook)
	fmt.Printf("Category: %s\n", detailedBook.Category)
	fmt.Printf("Tags: %v\n", detailedBook.Tags)

	// Serialize to bytes
	data, err := proto.Marshal(book)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nSerialized size: %d bytes\n", len(data))

	// Deserialize from bytes
	newBook := &bookpb.Book{}
	err = proto.Unmarshal(data, newBook)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Deserialized book: %v\n", newBook)

	// Create Author with multiple books
	author := &bookpb.Author{
		Id:        1,
		Name:      "Robert C. Martin",
		Bio:       "Software development expert and author",
		BirthYear: 1952,
		Books: []*bookpb.Book{
			{
				Id:            2,
				Title:         "Clean Code",
				Author:        "Robert C. Martin",
				Isbn:          "978-0132350884",
				Price:         42.50,
				Stock:         20,
				PublishedYear: 2008,
			},
			{
				Id:            3,
				Title:         "Clean Architecture",
				Author:        "Robert C. Martin",
				Isbn:          "978-0132350990",
				Price:         44.99,
				Stock:         12,
				PublishedYear: 2017,
			},
		},
	}

	fmt.Printf("\nAuthor: %s\n", author.Name)
	fmt.Printf("Books written: %d\n", len(author.Books))
	for i, b := range author.Books {
		fmt.Printf("  %d. %s\n", i+1, b.Title)
	}
}
