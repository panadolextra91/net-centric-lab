Lab 04 Web Crawling & HTTP API Integration - Sample Code Guide
Purpose: This guide contains detailed sample code with explanations to help you understand the concepts before attempting the lab tasks.

How to Use This Guide:

Read through each sample carefully
Run the sample code on your machine
Study the explanations to understand how it works
Then attempt the corresponding tasks in Lab_07_Tasks.md
Table of Contents
Part 1: HTTP Basics - Simple Web Scraper
Part 2: Scraping Structured Data
Part 3: REST API Integration
Common Mistakes to Avoid
Quick Reference
Part 1: HTTP Basics - Simple Web Scraper
📖 Sample Code: Understanding HTTP Requests and HTML Parsing
HTTP is the protocol that powers the web. Every time you visit a website, your browser sends HTTP requests and receives HTML responses.

Create simple_scraper.go:

package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	
	"golang.org/x/net/html"
)

// Simple web scraper that fetches a page and extracts all links
func scrapeLinks(url string) ([]string, error) {
	// Step 1: Make HTTP GET request
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch page: %w", err)
	}
	defer resp.Body.Close()
	
	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}
	
	// Step 2: Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}
	
	// Step 3: Parse HTML
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}
	
	// Step 4: Extract all links
	links := extractLinks(doc)
	return links, nil
}

// Recursive function to walk through HTML tree and find all <a> tags
func extractLinks(n *html.Node) []string {
	var links []string
	
	// Define recursive walker function
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		// If this is an <a> element
		if n.Type == html.ElementNode && n.Data == "a" {
			// Look for href attribute
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					links = append(links, attr.Val)
					break
				}
			}
		}
		
		// Recursively walk through child nodes
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	
	walk(n)
	return links
}

// Extract text content from HTML node
func extractText(n *html.Node) string {
	if n.Type == html.TextNode {
		return strings.TrimSpace(n.Data)
	}
	
	var text string
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		text += extractText(c)
	}
	return text
}

func main() {
	// Test with a practice website
	url := "http://quotes.toscrape.com/"
	
	fmt.Printf("Scraping links from: %s\n", url)
	links, err := scrapeLinks(url)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("\nFound %d links:\n", len(links))
	for i, link := range links {
		if i < 10 { // Show first 10
			fmt.Printf("  %d. %s\n", i+1, link)
		}
	}
}
Run:

go run simple_scraper.go
Expected Output:

Scraping links from: http://quotes.toscrape.com/
Found 15 links:
  1. /
  2. /login
  3. /author/Albert-Einstein
  4. /tag/change/page/1/
  5. /tag/deep-thoughts/page/1/
  ...
📝 Detailed Code Explanation:
Understanding the scrapeLinks function:
func scrapeLinks(url string) ([]string, error) {
    // Step 1: Make HTTP GET request
    resp, err := http.Get(url)
http.Get(url) sends an HTTP GET request to the URL
Returns resp (response object) and err (error if any)
This is like opening a webpage in your browser
    if err != nil {
        return nil, fmt.Errorf("failed to fetch page: %w", err)
    }
    defer resp.Body.Close()
Check if request failed (network error, DNS error, etc.)
defer resp.Body.Close() ensures response body is closed when function exits
Critical: Always close response bodies to prevent memory leaks
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("bad status code: %d", resp.StatusCode)
    }
Check HTTP status code (200 = OK, 404 = Not Found, 500 = Server Error)
http.StatusOK is a constant equal to 200
Always verify status before processing response
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read body: %w", err)
    }
Read entire response body into memory
body is a byte slice containing the HTML content
This is the raw HTML you see when you "View Page Source"
    doc, err := html.Parse(bytes.NewReader(body))
    if err != nil {
        return nil, fmt.Errorf("failed to parse HTML: %w", err)
    }
Parse HTML bytes into a tree structure (DOM tree)
bytes.NewReader(body) creates a reader from the byte slice
doc is the root node of the HTML tree
    links := extractLinks(doc)
    return links, nil
}
Call helper function to extract links from the parsed tree
Return the collected links
Understanding the extractLinks function:
func extractLinks(n *html.Node) []string {
    var links []string
    
    var walk func(*html.Node)
Create a slice to store found links
Declare walk as a recursive function variable
Using function variable allows the function to call itself (recursion)
    walk = func(n *html.Node) {
        if n.Type == html.ElementNode && n.Data == "a" {
Check if current node is an HTML element (not text, comment, etc.)
Check if the element is an <a> tag (anchor/link)
n.Data contains the tag name ("a", "div", "p", etc.)
            for _, attr := range n.Attr {
                if attr.Key == "href" {
                    links = append(links, attr.Val)
                    break
                }
            }
Loop through all attributes of the <a> tag
Look for the href attribute (contains the URL)
attr.Key is the attribute name, attr.Val is its value
Example: <a href="/login"> → Key="href", Val="/login"
Add the href value to our links slice
        for c := n.FirstChild; c != nil; c = c.NextSibling {
            walk(c)
        }
Iterate through all child nodes of current node
n.FirstChild gets the first child
c.NextSibling moves to the next sibling node
Recursively call walk on each child (depth-first traversal)
This explores the entire HTML tree
    walk(n)
    return links
}
Start the recursive walk from root node
Return all collected links
HTML Tree Structure Visualization:
html (root)
├── head
│   └── title
└── body
    ├── div
    │   ├── a (href="/login")      ← Found!
    │   └── span
    └── div
        └── a (href="/about")      ← Found!
Key Concepts:
HTTP Request/Response Cycle: Client sends request → Server sends response
HTML Parsing: Converting text into tree structure
Tree Traversal: Visiting every node in the tree
Recursion: Function calling itself to process nested structures
Error Handling: Always check errors and handle them gracefully
Part 2: Scraping Structured Data
📖 Sample Code: Extracting Quotes with Metadata
Create quotes_scraper.go:

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	
	"golang.org/x/net/html"
)

// Quote represents a single quote with metadata
type Quote struct {
	Text   string   `json:"text"`
	Author string   `json:"author"`
	Tags   []string `json:"tags"`
}

// Scrape quotes from quotes.toscrape.com
func scrapeQuotes(url string) ([]Quote, error) {
	// Fetch page
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	
	// Extract quotes
	return extractQuotes(doc), nil
}

func extractQuotes(n *html.Node) []Quote {
	var quotes []Quote
	
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		// Look for quote containers
		if n.Type == html.ElementNode && n.Data == "div" {
			for _, attr := range n.Attr {
				if attr.Key == "class" && strings.Contains(attr.Val, "quote") {
					// Extract quote data
					quote := extractQuoteData(n)
					if quote.Text != "" {
						quotes = append(quotes, quote)
					}
					break
				}
			}
		}
		
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	
	walk(n)
	return quotes
}

func extractQuoteData(n *html.Node) Quote {
	var quote Quote
	
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			// Extract text
			if n.Data == "span" {
				for _, attr := range n.Attr {
					if attr.Key == "class" && strings.Contains(attr.Val, "text") {
						quote.Text = strings.Trim(extractText(n), `"`)
					}
				}
			}
			
			// Extract author
			if n.Data == "small" {
				for _, attr := range n.Attr {
					if attr.Key == "class" && strings.Contains(attr.Val, "author") {
						quote.Author = extractText(n)
					}
				}
			}
			
			// Extract tags
			if n.Data == "a" {
				for _, attr := range n.Attr {
					if attr.Key == "class" && strings.Contains(attr.Val, "tag") {
						tag := extractText(n)
						if tag != "" {
							quote.Tags = append(quote.Tags, tag)
						}
					}
				}
			}
		}
		
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	
	walk(n)
	return quote
}

func extractText(n *html.Node) string {
	if n.Type == html.TextNode {
		return strings.TrimSpace(n.Data)
	}
	
	var text string
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		text += extractText(c)
	}
	return text
}

func main() {
	url := "http://quotes.toscrape.com/"
	
	fmt.Printf("Scraping quotes from: %s\n", url)
	quotes, err := scrapeQuotes(url)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("\nFound %d quotes\n\n", len(quotes))
	
	// Display first 3 quotes
	for i, quote := range quotes {
		if i < 3 {
			fmt.Printf("Quote %d:\n", i+1)
			fmt.Printf("  Text: %s\n", quote.Text)
			fmt.Printf("  Author: %s\n", quote.Author)
			fmt.Printf("  Tags: %v\n\n", quote.Tags)
		}
	}
	
	// Save to JSON
	jsonData, err := json.MarshalIndent(quotes, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling JSON: %v\n", err)
		return
	}
	
	err = os.WriteFile("quotes.json", jsonData, 0644)
	if err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		return
	}
	
	fmt.Printf("Saved %d quotes to quotes.json\n", len(quotes))
}
Run:

go run quotes_scraper.go
Expected Output:

Scraping quotes from: http://quotes.toscrape.com/
Found 10 quotes

Quote 1:
  Text: The world as we have created it is a process of our thinking...
  Author: Albert Einstein
  Tags: [change deep-thoughts thinking world]

Quote 2:
  Text: It is our choices, Harry, that show what we truly are...
  Author: J.K. Rowling
  Tags: [abilities choices]

Saved 10 quotes to quotes.json
📝 Detailed Code Explanation:
Understanding the Quote struct:
type Quote struct {
	Text   string   `json:"text"`
	Author string   `json:"author"`
	Tags   []string `json:"tags"`
}
Defines the structure of a quote with three fields
json:"..." tags specify how field names appear in JSON
When marshaled to JSON: {"text": "...", "author": "...", "tags": [...]}
This struct represents one quote from the website
Understanding scrapeQuotes function:
func scrapeQuotes(url string) ([]Quote, error) {
    resp, err := http.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
Same HTTP request pattern as before
Returns a slice of Quote structs instead of strings
Always defer closing the response body
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, err
    }
    
    doc, err := html.Parse(bytes.NewReader(body))
    if err != nil {
        return nil, err
    }
Read and parse HTML - same pattern as simple scraper
doc contains the parsed HTML tree
    return extractQuotes(doc), nil
}
Call helper function to extract quote data
Return slice of Quote structs
Understanding extractQuotes function:
func extractQuotes(n *html.Node) []Quote {
    var quotes []Quote
    
    var walk func(*html.Node)
    walk = func(n *html.Node) {
Create empty slice to store quotes
Define recursive walker function
        if n.Type == html.ElementNode && n.Data == "div" {
Look for <div> elements (quote containers)
Not all divs contain quotes - need to check class name
            for _, attr := range n.Attr {
                if attr.Key == "class" && strings.Contains(attr.Val, "quote") {
Check if div has class attribute
strings.Contains checks if class value contains "quote"
Example: <div class="quote"> or <div class="quote featured">
                    quote := extractQuoteData(n)
                    if quote.Text != "" {
                        quotes = append(quotes, quote)
                    }
                    break
Found a quote container! Extract its data
Only add if quote has text (not empty)
break exits the attribute loop (found what we need)
        for c := n.FirstChild; c != nil; c = c.NextSibling {
            walk(c)
        }
Continue walking through all child nodes
Recursive depth-first traversal
Understanding extractQuoteData function:
func extractQuoteData(n *html.Node) Quote {
    var quote Quote
    
    var walk func(*html.Node)
    walk = func(n *html.Node) {
Create empty Quote struct to fill
Another recursive walker for the quote container
        if n.Type == html.ElementNode {
            if n.Data == "span" {
                for _, attr := range n.Attr {
                    if attr.Key == "class" && strings.Contains(attr.Val, "text") {
                        quote.Text = strings.Trim(extractText(n), `"`)
Look for <span class="text"> containing quote text
Extract text content using helper function
strings.Trim(text, ") removes quote marks from both ends
Example: "Hello World" → Hello World
HTML Structure Being Parsed:
<div class="quote">
    <span class="text">"The quote text here"</span>
    <small class="author">Albert Einstein</small>
    <div class="tags">
        <a class="tag">change</a>
        <a class="tag">thinking</a>
    </div>
</div>
            if n.Data == "small" {
                for _, attr := range n.Attr {
                    if attr.Key == "class" && strings.Contains(attr.Val, "author") {
                        quote.Author = extractText(n)
Look for <small class="author"> containing author name
Extract text content without modification
            if n.Data == "a" {
                for _, attr := range n.Attr {
                    if attr.Key == "class" && strings.Contains(attr.Val, "tag") {
                        tag := extractText(n)
                        if tag != "" {
                            quote.Tags = append(quote.Tags, tag)
Look for <a class="tag"> elements
Each tag link contains one tag
Append each tag to the Tags slice
Multiple tags per quote → slice grows
        for c := n.FirstChild; c != nil; c = c.NextSibling {
            walk(c)
        }
Recursively walk through quote container's children
Ensures we find all nested elements
Understanding extractText function:
func extractText(n *html.Node) string {
    if n.Type == html.TextNode {
        return strings.TrimSpace(n.Data)
    }
Base case: if node is text, return its content
strings.TrimSpace removes leading/trailing whitespace
Example: " Hello " → "Hello"
    var text string
    for c := n.FirstChild; c != nil; c = c.NextSibling {
        text += extractText(c)
    }
    return text
}
Recursive case: concatenate text from all children
Handles nested elements: <span>Hello <b>World</b></span> → "Hello World"
Understanding the main function:
func main() {
    url := "http://quotes.toscrape.com/"
    
    fmt.Printf("Scraping quotes from: %s\n", url)
    quotes, err := scrapeQuotes(url)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }
Define target URL
Call scraping function
Handle any errors
    fmt.Printf("\nFound %d quotes\n\n", len(quotes))
    
    for i, quote := range quotes {
        if i < 3 {
            fmt.Printf("Quote %d:\n", i+1)
            fmt.Printf("  Text: %s\n", quote.Text)
            fmt.Printf("  Author: %s\n", quote.Author)
            fmt.Printf("  Tags: %v\n\n", quote.Tags)
        }
    }
Display total count
Loop through quotes with index
range returns index and value
Only show first 3 for brevity
%v formats the slice nicely
    jsonData, err := json.MarshalIndent(quotes, "", "  ")
    if err != nil {
        fmt.Printf("Error marshaling JSON: %v\n", err)
        return
    }
Convert quotes slice to JSON
MarshalIndent creates pretty-printed JSON
First "" is prefix (none), " " is indent (2 spaces)
Result: nicely formatted JSON with proper indentation
    err = os.WriteFile("quotes.json", jsonData, 0644)
    if err != nil {
        fmt.Printf("Error writing file: %v\n", err)
        return
    }
Write JSON data to file
0644 is file permission (read/write for owner, read for others)
File will contain the formatted JSON
    fmt.Printf("Saved %d quotes to quotes.json\n", len(quotes))
}
Confirm successful save
Data Flow:
HTTP Request → HTML Response → Parse HTML → Walk Tree →
Find Quote Divs → Extract Text/Author/Tags → Create Quote Struct →
Collect All Quotes → Marshal to JSON → Save to File
Key Concepts:
Struct Tags: Control JSON serialization behavior
Nested Extraction: Walking tree within tree (quote container)
Text Accumulation: Combining text from multiple text nodes
JSON Marshaling: Converting Go structs to JSON format
File I/O: Writing data to disk
String Manipulation: Trimming, checking substrings
Part 3: REST API Integration
📖 Sample Code: Working with JSON APIs
Modern applications get data from APIs. Let's learn how to make API requests and process JSON responses.

Create api_client.go:

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// JSONPlaceholder Post structure
type Post struct {
	UserID int    `json:"userId"`
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

// Fetch posts from JSONPlaceholder API
func fetchPosts() ([]Post, error) {
	url := "https://jsonplaceholder.typicode.com/posts"
	
	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	// Make GET request
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	
	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status: %d", resp.StatusCode)
	}
	
	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read failed: %w", err)
	}
	
	// Parse JSON
	var posts []Post
	err = json.Unmarshal(body, &posts)
	if err != nil {
		return nil, fmt.Errorf("json parse failed: %w", err)
	}
	
	return posts, nil
}

// Create a new post
func createPost(post Post) (*Post, error) {
	url := "https://jsonplaceholder.typicode.com/posts"
	
	// Convert post to JSON
	jsonData, err := json.Marshal(post)
	if err != nil {
		return nil, err
	}
	
	// Create POST request
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	// Parse response
	var createdPost Post
	err = json.NewDecoder(resp.Body).Decode(&createdPost)
	if err != nil {
		return nil, err
	}
	
	return &createdPost, nil
}

func main() {
	// Fetch all posts
	fmt.Println("Fetching posts from API...")
	posts, err := fetchPosts()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("Fetched %d posts\n\n", len(posts))
	
	// Display first 3
	for i, post := range posts {
		if i < 3 {
			fmt.Printf("Post %d:\n", post.ID)
			fmt.Printf("  Title: %s\n", post.Title)
			fmt.Printf("  Body: %s\n\n", post.Body[:50]+"...")
		}
	}
	
	// Create new post
	newPost := Post{
		UserID: 1,
		Title:  "My New Post",
		Body:   "This is a test post created via API",
	}
	
	fmt.Println("Creating new post...")
	created, err := createPost(newPost)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("Created post with ID: %d\n", created.ID)
}
Run:

go run api_client.go
📝 Detailed Code Explanation:
Understanding the Post struct:
type Post struct {
	UserID int    `json:"userId"`
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}
Defines structure matching JSONPlaceholder API response
Field names match JSON keys (case-sensitive!)
json:"userId" maps Go field UserID to JSON key userId
This is the contract between your code and the API
Understanding fetchPosts function:
func fetchPosts() ([]Post, error) {
    url := "https://jsonplaceholder.typicode.com/posts"
Define API endpoint URL
This is a free fake API for testing
    client := &http.Client{
        Timeout: 10 * time.Second,
    }
Create custom HTTP client with timeout
&http.Client{} creates pointer to client struct
Timeout: 10 * time.Second means request fails after 10 seconds
Important: Always set timeout to prevent hanging forever
    resp, err := client.Get(url)
    if err != nil {
        return nil, fmt.Errorf("request failed: %w", err)
    }
    defer resp.Body.Close()
Make GET request using custom client
%w wraps error (preserves error chain for debugging)
Always defer closing response body
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("bad status: %d", resp.StatusCode)
    }
Check for 200 OK status
API might return 404, 500, etc. - need to handle these
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("read failed: %w", err)
    }
Read entire response into memory
body contains raw JSON bytes
    var posts []Post
    err = json.Unmarshal(body, &posts)
    if err != nil {
        return nil, fmt.Errorf("json parse failed: %w", err)
    }
Parse JSON into Go struct
&posts is pointer to slice - function fills it
json.Unmarshal reads JSON and populates struct fields
Field names must match JSON keys (or use struct tags)
JSON Response Example:
[
  {
    "userId": 1,
    "id": 1,
    "title": "sunt aut facere...",
    "body": "quia et suscipit..."
  },
  {
    "userId": 1,
    "id": 2,
    "title": "qui est esse",
    "body": "est rerum tempore..."
  }
]
After Unmarshal:
posts[0].UserID = 1
posts[0].ID = 1
posts[0].Title = "sunt aut facere..."
posts[0].Body = "quia et suscipit..."
    return posts, nil
}
Return parsed posts slice
Understanding createPost function:
func createPost(post Post) (*Post, error) {
    url := "https://jsonplaceholder.typicode.com/posts"
Same endpoint, but we'll use POST method
    jsonData, err := json.Marshal(post)
    if err != nil {
        return nil, err
    }
Convert Go struct to JSON
json.Marshal opposite of Unmarshal
Result: {"userId":1,"id":0,"title":"My Post","body":"..."}
    resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
Make POST request with JSON data
"application/json" tells server we're sending JSON
bytes.NewBuffer(jsonData) creates reader from bytes
Server reads this as request body
Request Flow:
POST /posts HTTP/1.1
Host: jsonplaceholder.typicode.com
Content-Type: application/json

{"userId":1,"title":"My Post","body":"Test"}
    var createdPost Post
    err = json.NewDecoder(resp.Body).Decode(&createdPost)
    if err != nil {
        return nil, err
    }
Parse response directly from reader
NewDecoder creates decoder that reads from stream
More efficient than ReadAll + Unmarshal for large responses
Decode(&createdPost) fills struct from JSON response
    return &createdPost, nil
}
Return pointer to created post
Server usually returns the created object with assigned ID
HTTP Methods Comparison:
Method	Purpose	Has Body	Idempotent
GET	Retrieve data	No	Yes
POST	Create new	Yes	No
PUT	Update/Replace	Yes	Yes
DELETE	Remove	No	Yes
Key Concepts:
HTTP Client Configuration: Timeouts prevent hanging
Request Methods: GET vs POST, when to use each
Content-Type Header: Tells server what format you're sending
JSON Marshaling: Go struct → JSON bytes
JSON Unmarshaling: JSON bytes → Go struct
Streaming Decode: More efficient for large responses
Error Wrapping: %w preserves error chain for debugging
Common API Patterns:
GET /resource → List all
GET /resource/:id → Get specific one
POST /resource → Create new
PUT /resource/:id → Update existing
DELETE /resource/:id → Delete
Best Practices:
Always set timeout on HTTP client
Always close response body
Check status code before parsing
Use appropriate HTTP method
Set correct Content-Type header
Handle errors at each step
Common Mistakes to Avoid
❌ Mistake 1: Not Handling HTTP Errors
// Wrong - ignores status code
resp, _ := http.Get(url)
body, _ := io.ReadAll(resp.Body)
✅ Solution: Always check status
resp, err := http.Get(url)
if err != nil {
    return nil, err
}
defer resp.Body.Close()

if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("bad status: %d", resp.StatusCode)
}
❌ Mistake 2: No Rate Limiting
// Wrong - hammers the server
for i := 0; i < 100; i++ {
    scrapeBooks(fmt.Sprintf("page-%d.html", i))
}
✅ Solution: Add delays
for i := 0; i < 100; i++ {
    scrapeBooks(fmt.Sprintf("page-%d.html", i))
    time.Sleep(1 * time.Second) // Be nice to servers!
}
❌ Mistake 3: Not Closing Response Body
// Wrong - resource leak
resp, _ := http.Get(url)
io.ReadAll(resp.Body)
// Forgot to close!
✅ Solution: Always defer close
resp, err := http.Get(url)
if err != nil {
    return err
}
defer resp.Body.Close() // Always clean up
❌ Mistake 4: Ignoring nil Pointers
// Wrong - will panic if node is nil
title := node.FirstChild.Data
✅ Solution: Check for nil
if node != nil && node.FirstChild != nil {
    title := node.FirstChild.Data
}
Quick Reference
HTTP Client Operations
// Simple GET request
resp, err := http.Get("https://api.example.com/data")
defer resp.Body.Close()

// GET with custom client
client := &http.Client{Timeout: 10 * time.Second}
resp, err := client.Get(url)

// POST request
jsonData := []byte(`{"key": "value"}`)
resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))

// Custom request with headers
req, err := http.NewRequest("GET", url, nil)
req.Header.Set("User-Agent", "MyBot/1.0")
req.Header.Set("Authorization", "Bearer token")
resp, err := client.Do(req)
JSON Operations
// Unmarshal JSON to struct
var data MyStruct
err := json.Unmarshal(jsonBytes, &data)

// Marshal struct to JSON
jsonBytes, err := json.Marshal(data)

// Pretty print JSON
jsonBytes, err := json.MarshalIndent(data, "", "  ")

// Save JSON to file
err := os.WriteFile("data.json", jsonBytes, 0644)

// Load JSON from file
jsonBytes, err := os.ReadFile("data.json")
json.Unmarshal(jsonBytes, &data)
HTML Parsing
// Parse HTML
doc, err := html.Parse(strings.NewReader(htmlContent))

// Walk through nodes
var walk func(*html.Node)
walk = func(n *html.Node) {
    if n.Type == html.ElementNode && n.Data == "a" {
        // Found an <a> tag
        for _, attr := range n.Attr {
            if attr.Key == "href" {
                fmt.Println(attr.Val)
            }
        }
    }
    for c := n.FirstChild; c != nil; c = c.NextSibling {
        walk(c)
    }
}
walk(doc)

// Extract text
func extractText(n *html.Node) string {
    if n.Type == html.TextNode {
        return n.Data
    }
    var text string
    for c := n.FirstChild; c != nil; c = c.NextSibling {
        text += extractText(c)
    }
    return text
}
Web Scraping Ethics & Best Practices
✅ DO:
Read and respect robots.txt
Add rate limiting (1-2 seconds between requests)
Use descriptive User-Agent header
Only scrape publicly available data
Cache data to minimize requests
Handle errors gracefully
❌ DON'T:
Overload servers with rapid requests
Ignore rate limits or HTTP 429 responses
Scrape personal or private data
Bypass authentication or paywalls
Ignore Terms of Service
Resell scraped data without permission
Next Steps
Now that you've studied the sample code:

✅ Make sure you understand each sample
✅ Run the samples on your machine
✅ Experiment with modifying the samples
➡️ Now attempt the tasks in Lab_04_Tasks
Good luck! 🚀

End of Lab 04 Sample Guide