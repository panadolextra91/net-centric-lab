package main

import (
	"context"
	"fmt"
	"log"
	"time"

	bookpb "book-catalog-grpc/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	conn, err := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := bookpb.NewBookCatalogClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Seed some test data first - create a book
	client.CreateBook(ctx, &bookpb.CreateBookRequest{
		Title:         "Clean Architecture",
		Author:        "Robert Martin",
		Isbn:          "978-0132350990",
		Price:         44.99,
		Stock:         12,
		PublishedYear: 2017,
	})

	// Test 1: Search by Title
	fmt.Println("=== Test 1: Search by Title ===")
	searchResp, err := client.SearchBooks(ctx, &bookpb.SearchBooksRequest{
		Query: "go",
		Field: "title",
	})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Error: %s\n", st.Message())
	} else {
		fmt.Printf("Searching for \"go\"...\n")
		fmt.Printf("Found %d books:\n", searchResp.Count)
		for _, book := range searchResp.Books {
			fmt.Printf("- %s by %s\n", book.Title, book.Author)
		}
	}

	// Test 2: Search by Author
	fmt.Println("\n=== Test 2: Search by Author ===")
	searchResp, err = client.SearchBooks(ctx, &bookpb.SearchBooksRequest{
		Query: "Martin",
		Field: "author",
	})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Error: %s\n", st.Message())
	} else {
		fmt.Printf("Searching for \"Martin\"...\n")
		fmt.Printf("Found %d books:\n", searchResp.Count)
		for _, book := range searchResp.Books {
			fmt.Printf("- %s by %s\n", book.Title, book.Author)
		}
	}

	// Test 3: Filter by Price
	fmt.Println("\n=== Test 3: Filter by Price ===")
	filterResp, err := client.FilterBooks(ctx, &bookpb.FilterBooksRequest{
		MinPrice: 20,
		MaxPrice: 45,
	})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Error: %s\n", st.Message())
	} else {
		fmt.Printf("Books between $%.2f and $%.2f:\n", 20.0, 45.0)
		fmt.Printf("Found %d books\n", filterResp.Count)
		for _, book := range filterResp.Books {
			fmt.Printf("- %s - $%.2f\n", book.Title, book.Price)
		}
	}

	// Test 4: Filter by Year
	fmt.Println("\n=== Test 4: Filter by Year ===")
	filterResp, err = client.FilterBooks(ctx, &bookpb.FilterBooksRequest{
		MinYear: 2010,
	})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Error: %s\n", st.Message())
	} else {
		fmt.Printf("Books published after 2010:\n")
		fmt.Printf("Found %d books\n", filterResp.Count)
		for _, book := range filterResp.Books {
			fmt.Printf("- %s (%d)\n", book.Title, book.PublishedYear)
		}
	}

	// Test 5: Get Statistics
	fmt.Println("\n=== Test 5: Get Statistics ===")
	statsResp, err := client.GetStats(ctx, &bookpb.GetStatsRequest{})
	if err != nil {
		log.Printf("GetStats failed: %v", err)
	} else {
		fmt.Printf("Total books: %d\n", statsResp.TotalBooks)
		fmt.Printf("Average price: $%.2f\n", statsResp.AveragePrice)
		fmt.Printf("Total stock: %d\n", statsResp.TotalStock)
		fmt.Printf("Year range: %d - %d\n", statsResp.EarliestYear, statsResp.LatestYear)
	}

	// Test 6: Error Cases
	fmt.Println("\n=== Test 6: Error Cases ===")

	// Empty search query
	_, err = client.SearchBooks(ctx, &bookpb.SearchBooksRequest{
		Query: "",
		Field: "all",
	})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Empty search query: Error: %s\n", st.Message())
	}

	// Invalid price range
	_, err = client.FilterBooks(ctx, &bookpb.FilterBooksRequest{
		MinPrice: 100,
		MaxPrice: 50,
	})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Invalid price range: Error: %s\n", st.Message())
	}

	fmt.Println("\nAll tests completed!")
}