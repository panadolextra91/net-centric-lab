package models

// --- Models for Books ---

type Book struct {
	ID            int     `json:"id"`
	Title         string  `json:"title" binding:"required,min=3"`
	AuthorID      int     `json:"author_id" binding:"required"`
	ISBN          string  `json:"isbn" binding:"required"`
	Price         float64 `json:"price" binding:"required,min=0.01,max=1000"`
	Stock         int     `json:"stock" binding:"gte=0"`
	PublishedYear int     `json:"published_year"`
	Description   string  `json:"description"`
	CreatedAt     string  `json:"created_at"`
}

type BookWithAuthor struct {
	Book
	AuthorName string `json:"author_name"`
}

// --- Models for Authors ---

type Author struct {
	ID        int    `json:"id"`
	Name      string `json:"name" binding:"required"`
	Bio       string `json:"bio"`
	BirthYear int    `json:"birth_year"`
	Country   string `json:"country"`
	CreatedAt string `json:"created_at"`
}

type AuthorWithBooks struct {
	Author
	Books []Book `json:"books"`
	Count int    `json:"count"`
}

// --- Models for Categories (Bonus) ---

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name" binding:"required"`
}

// --- Payload specific structs ---

type PaginationMeta struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	Total      int  `json:"total"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

type PaginatedBooksResponse struct {
	Books      []BookWithAuthor `json:"books"`
	Count      int              `json:"count"`
	Pagination PaginationMeta   `json:"pagination"`
}

type RestockRequest struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

type SellRequest struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

type BulkCreateRequest struct {
	Books []Book `json:"books" binding:"required,min=1,dive"`
}

type BulkCreateResponse struct {
	Success      int      `json:"success"`
	Failed       int      `json:"failed"`
	CreatedBooks []Book   `json:"created_books"`
	Errors       []string `json:"errors,omitempty"`
}

// --- Models for Statistics ---

type Statistics struct {
	TotalBooks    int             `json:"total_books"`
	TotalAuthors  int             `json:"total_authors"`
	TotalValue    float64         `json:"total_value"`
	LowStock      int             `json:"low_stock"`    // Stock < 10
	OutOfStock    int             `json:"out_of_stock"` // Stock = 0
	MostExpensive *BookWithAuthor `json:"most_expensive"`
	Cheapest      *BookWithAuthor `json:"cheapest"`
	MostStocked   *BookWithAuthor `json:"most_stocked"`
	BooksByYear   map[string]int  `json:"books_by_year"`
	AveragePrice  float64         `json:"average_price"`
}
