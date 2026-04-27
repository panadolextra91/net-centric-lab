package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const TMDBBaseURL = "https://api.themoviedb.org/3"
const TMDBImageBase = "https://image.tmdb.org/t/p/w500"

// ===== Task 1.1 =====
type Book struct {
	Title        string `json:"title"`
	Price        string `json:"price"`
	Rating       string `json:"rating"`
	Availability string `json:"availability"`
	ImageURL     string `json:"image_url"`
}

func scrapeBooks(pageURL string) ([]Book, string, error) {
	htmlText, err := fetchHTML(pageURL)
	if err != nil {
		return nil, "", err
	}

	blockRe := regexp.MustCompile(`(?s)<article[^>]*class="[^"]*product_pod[^"]*"[^>]*>(.*?)</article>`)
	blocks := blockRe.FindAllStringSubmatch(htmlText, -1)
	books := make([]Book, 0, len(blocks))

	for _, m := range blocks {
		book := extractBookData(m[1])
		if book.Title != "" {
			books = append(books, book)
		}
	}
	return books, htmlText, nil
}

func extractBookData(block string) Book {
	book := Book{}

	titleRe := regexp.MustCompile(`<h3>\s*<a[^>]*title="([^"]+)"`)
	if m := titleRe.FindStringSubmatch(block); len(m) > 1 {
		book.Title = strings.TrimSpace(htmlDecode(m[1]))
	}

	imgRe := regexp.MustCompile(`<img[^>]*src="([^"]+)"`)
	if m := imgRe.FindStringSubmatch(block); len(m) > 1 {
		book.ImageURL = resolveURL("http://books.toscrape.com/", m[1])
	}

	priceRe := regexp.MustCompile(`<p[^>]*class="[^"]*price_color[^"]*"[^>]*>([^<]+)</p>`)
	if m := priceRe.FindStringSubmatch(block); len(m) > 1 {
		book.Price = strings.TrimSpace(htmlDecode(m[1]))
	}

	ratingRe := regexp.MustCompile(`<p[^>]*class="[^"]*star-rating\s+([A-Za-z]+)[^"]*"`)
	if m := ratingRe.FindStringSubmatch(block); len(m) > 1 {
		book.Rating = strings.TrimSpace(m[1])
	}

	availRe := regexp.MustCompile(`(?s)<p[^>]*class="[^"]*availability[^"]*"[^>]*>(.*?)</p>`)
	if m := availRe.FindStringSubmatch(block); len(m) > 1 {
		book.Availability = normalizeSpace(stripTags(htmlDecode(m[1])))
	}

	return book
}

func saveBooksToJSON(books []Book, filename string) error {
	data, err := json.MarshalIndent(books, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func averageBookPrice(books []Book) float64 {
	var sum float64
	var count int
	for _, b := range books {
		p := strings.TrimPrefix(strings.TrimSpace(b.Price), "£")
		v, err := strconv.ParseFloat(p, 64)
		if err == nil {
			sum += v
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

// ===== Task 2.1 =====
type TMDBSearchResponse struct {
	Page    int `json:"page"`
	Results []struct {
		ID          int     `json:"id"`
		Title       string  `json:"title"`
		Overview    string  `json:"overview"`
		ReleaseDate string  `json:"release_date"`
		VoteAverage float64 `json:"vote_average"`
		GenreIDs    []int   `json:"genre_ids"`
		PosterPath  string  `json:"poster_path"`
	} `json:"results"`
	TotalResults int `json:"total_results"`
}

type Movie struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Overview    string   `json:"overview"`
	ReleaseDate string   `json:"release_date"`
	Rating      float64  `json:"rating"`
	Genres      []string `json:"genres"`
	PosterURL   string   `json:"poster_url"`
}

type TMDBClient struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
	GenreMap   map[int]string
}

func NewTMDBClient(apiKey string) *TMDBClient {
	return &TMDBClient{
		APIKey:  apiKey,
		BaseURL: TMDBBaseURL,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		GenreMap: make(map[int]string),
	}
}

func (c *TMDBClient) loadGenres() error {
	if c.APIKey == "" {
		return errors.New("tmdb api key is empty")
	}
	u := fmt.Sprintf("%s/genre/movie/list?api_key=%s", c.BaseURL, url.QueryEscape(c.APIKey))
	resp, err := c.HTTPClient.Get(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("load genres failed: status %d", resp.StatusCode)
	}

	var r struct {
		Genres []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"genres"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return err
	}
	for _, g := range r.Genres {
		c.GenreMap[g.ID] = g.Name
	}
	return nil
}

func (c *TMDBClient) searchMovies(query string) ([]Movie, error) {
	if c.APIKey == "" {
		return nil, errors.New("tmdb api key is empty")
	}
	u := fmt.Sprintf("%s/search/movie?api_key=%s&query=%s", c.BaseURL, url.QueryEscape(c.APIKey), url.QueryEscape(query))
	resp, err := c.HTTPClient.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		time.Sleep(300 * time.Millisecond)
		return nil, errors.New("tmdb rate limited")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search failed: status %d", resp.StatusCode)
	}

	var sr TMDBSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, err
	}

	movies := make([]Movie, 0, len(sr.Results))
	for _, r := range sr.Results {
		genres := make([]string, 0, len(r.GenreIDs))
		for _, gid := range r.GenreIDs {
			if g, ok := c.GenreMap[gid]; ok {
				genres = append(genres, g)
			}
		}
		movies = append(movies, Movie{
			ID:          r.ID,
			Title:       r.Title,
			Overview:    r.Overview,
			ReleaseDate: r.ReleaseDate,
			Rating:      r.VoteAverage,
			Genres:      genres,
			PosterURL:   buildPosterURL(r.PosterPath),
		})
	}
	return movies, nil
}

func (c *TMDBClient) getMovieDetails(id int) (*Movie, error) {
	if c.APIKey == "" {
		return nil, errors.New("tmdb api key is empty")
	}
	u := fmt.Sprintf("%s/movie/%d?api_key=%s", c.BaseURL, id, url.QueryEscape(c.APIKey))
	resp, err := c.HTTPClient.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("details failed: status %d", resp.StatusCode)
	}

	var d struct {
		ID          int     `json:"id"`
		Title       string  `json:"title"`
		Overview    string  `json:"overview"`
		ReleaseDate string  `json:"release_date"`
		VoteAverage float64 `json:"vote_average"`
		PosterPath  string  `json:"poster_path"`
		Genres      []struct {
			Name string `json:"name"`
		} `json:"genres"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return nil, err
	}
	m := &Movie{ID: d.ID, Title: d.Title, Overview: d.Overview, ReleaseDate: d.ReleaseDate, Rating: d.VoteAverage, PosterURL: buildPosterURL(d.PosterPath)}
	for _, g := range d.Genres {
		m.Genres = append(m.Genres, g.Name)
	}
	return m, nil
}

func saveMoviesToJSON(movies []Movie, filename string) error {
	data, err := json.MarshalIndent(movies, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// ===== Task 2.2 =====
type MovieInfo struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Director    string   `json:"director,omitempty"`
	Year        int      `json:"year"`
	Description string   `json:"description"`
	Genres      []string `json:"genres"`
	Rating      float64  `json:"rating"`
	Duration    int      `json:"duration_minutes,omitempty"`
	Source      string   `json:"source"`
	LastUpdated string   `json:"last_updated"`
}

type MovieSource interface {
	GetMovies(query string, limit int) ([]MovieInfo, error)
	GetName() string
}

type TMDBSource struct{ client *TMDBClient }

func NewTMDBSource(apiKey string) *TMDBSource { return &TMDBSource{client: NewTMDBClient(apiKey)} }
func (t *TMDBSource) GetName() string         { return "TMDB" }

func (t *TMDBSource) GetMovies(query string, limit int) ([]MovieInfo, error) {
	if len(t.client.GenreMap) == 0 {
		if err := t.client.loadGenres(); err != nil {
			return nil, err
		}
	}
	movies, err := t.client.searchMovies(query)
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(movies) > limit {
		movies = movies[:limit]
	}
	out := make([]MovieInfo, 0, len(movies))
	for _, m := range movies {
		out = append(out, MovieInfo{
			ID:          fmt.Sprintf("%d", m.ID),
			Title:       m.Title,
			Year:        extractYear(m.ReleaseDate),
			Description: m.Overview,
			Genres:      uniqueStrings(m.Genres),
			Rating:      m.Rating,
			Source:      "TMDB",
			LastUpdated: time.Now().Format(time.RFC3339),
		})
	}
	return out, nil
}

type MockScraperSource struct{ name string }

func NewMockScraperSource(name string) *MockScraperSource { return &MockScraperSource{name: name} }
func (m *MockScraperSource) GetName() string              { return m.name }

func (m *MockScraperSource) GetMovies(query string, limit int) ([]MovieInfo, error) {
	data := []MovieInfo{{
		ID:          "mock-1",
		Title:       "The " + strings.Title(query),
		Year:        2020,
		Description: "A great movie about " + query,
		Genres:      []string{"Drama", "Action"},
		Rating:      7.5,
		Source:      m.name,
		LastUpdated: time.Now().Format(time.RFC3339),
	}}
	if limit > 0 && len(data) > limit {
		data = data[:limit]
	}
	return data, nil
}

type MovieAggregator struct{ Sources []MovieSource }

func NewMovieAggregator(sources ...MovieSource) *MovieAggregator {
	return &MovieAggregator{Sources: sources}
}

func (a *MovieAggregator) Search(query string, limitPerSource int) ([]MovieInfo, error) {
	var all []MovieInfo
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, source := range a.Sources {
		wg.Add(1)
		go func(src MovieSource) {
			defer wg.Done()
			movies, err := src.GetMovies(query, limitPerSource)
			if err != nil {
				fmt.Printf("Error from %s: %v\n", src.GetName(), err)
				return
			}
			mu.Lock()
			all = append(all, movies...)
			mu.Unlock()
		}(source)
	}
	wg.Wait()

	dedup := deduplicateMovies(all)
	sort.Slice(dedup, func(i, j int) bool { return dedup[i].Rating > dedup[j].Rating })
	return dedup, nil
}

func deduplicateMovies(movies []MovieInfo) []MovieInfo {
	var groups [][]MovieInfo
	for _, m := range movies {
		placed := false
		for i := range groups {
			if calculateSimilarity(groups[i][0].Title, m.Title) >= 0.8 {
				groups[i] = append(groups[i], m)
				placed = true
				break
			}
		}
		if !placed {
			groups = append(groups, []MovieInfo{m})
		}
	}

	result := make([]MovieInfo, 0, len(groups))
	for _, g := range groups {
		best := g[0]
		genreSet := make(map[string]struct{})
		for _, gm := range g {
			if gm.Rating > best.Rating {
				best = gm
			}
			for _, ge := range gm.Genres {
				genreSet[ge] = struct{}{}
			}
		}
		best.Genres = mapKeys(genreSet)
		sort.Strings(best.Genres)
		result = append(result, best)
	}
	return result
}

func calculateSimilarity(title1, title2 string) float64 {
	t1 := normalizeTitle(title1)
	t2 := normalizeTitle(title2)
	if t1 == t2 {
		return 1.0
	}
	if strings.Contains(t1, t2) || strings.Contains(t2, t1) {
		return 0.8
	}
	w1 := strings.Fields(t1)
	w2 := strings.Fields(t2)
	if len(w1) == 0 || len(w2) == 0 {
		return 0
	}
	inter := 0
	for _, a := range w1 {
		for _, b := range w2 {
			if a == b {
				inter++
				break
			}
		}
	}
	union := len(w1) + len(w2) - inter
	return float64(inter) / float64(union)
}

func generateReport(movies []MovieInfo) {
	fmt.Println("\n=== Movie Aggregation Report ===")
	fmt.Printf("Total movies found: %d\n\n", len(movies))
	sourceCount := make(map[string]int)
	genreCount := make(map[string]int)
	var totalRating float64
	var rated int
	for _, m := range movies {
		sourceCount[m.Source]++
		for _, g := range m.Genres {
			genreCount[g]++
		}
		if m.Rating > 0 {
			totalRating += m.Rating
			rated++
		}
	}
	fmt.Println("Movies by Source:")
	for s, c := range sourceCount {
		fmt.Printf("  - %s: %d movies\n", s, c)
	}
	type kv struct {
		K string
		V int
	}
	var pairs []kv
	for k, v := range genreCount {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].V > pairs[j].V })
	fmt.Println("\nTop Genres:")
	for i, p := range pairs {
		if i >= 5 {
			break
		}
		fmt.Printf("  - %s: %d\n", p.K, p.V)
	}
	if rated > 0 {
		fmt.Printf("\nAverage Rating: %.2f/10\n", totalRating/float64(rated))
	}
}

func saveToJSON(movies []MovieInfo, filename string) error {
	data, err := json.MarshalIndent(movies, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return err
	}
	fmt.Printf("Saved %d movies to %s\n", len(movies), filename)
	return nil
}

// ===== Task 3.1 =====
type ScraperStats struct {
	PagesScraped int
	BooksFound   int
	Errors       int
	StartTime    time.Time
	EndTime      time.Time
}

func scrapePaginatedBooks(baseURL string, maxPages int) ([]Book, *ScraperStats, error) {
	stats := &ScraperStats{StartTime: time.Now()}
	currentURL := baseURL
	var all []Book

	for page := 1; page <= maxPages; page++ {
		fmt.Printf("Scraping page %d/%d... ", page, maxPages)
		books, htmlText, err := scrapeWithRetry(currentURL, 3)
		if err != nil {
			stats.Errors++
			fmt.Printf("failed: %v\n", err)
			break
		}
		fmt.Printf("Found %d books\n", len(books))
		all = append(all, books...)
		stats.PagesScraped++
		stats.BooksFound += len(books)

		nextURL, ok := getNextPageURL(htmlText, currentURL)
		if !ok {
			break
		}
		currentURL = nextURL
		time.Sleep(1 * time.Second)
	}
	stats.EndTime = time.Now()
	return all, stats, nil
}

func getNextPageURL(htmlText string, currentURL string) (string, bool) {
	nextRe := regexp.MustCompile(`(?s)<li[^>]*class="[^"]*next[^"]*"[^>]*>\s*<a[^>]*href="([^"]+)"`)
	m := nextRe.FindStringSubmatch(htmlText)
	if len(m) < 2 {
		return "", false
	}
	return resolveURL(currentURL, m[1]), true
}

func printStats(stats *ScraperStats) {
	d := stats.EndTime.Sub(stats.StartTime)
	fmt.Println("\n=== Scraping Statistics ===")
	fmt.Printf("Pages scraped: %d\n", stats.PagesScraped)
	fmt.Printf("Total books found: %d\n", stats.BooksFound)
	fmt.Printf("Errors: %d\n", stats.Errors)
	fmt.Printf("Duration: %.1f seconds\n", d.Seconds())
	if stats.PagesScraped > 0 {
		fmt.Printf("Average books per page: %.1f\n", float64(stats.BooksFound)/float64(stats.PagesScraped))
	}
}

// ===== Task 4.1 =====
type MovieDatabase struct {
	Movies      map[string]MovieInfo `json:"movies"`
	Genres      map[string][]string  `json:"genres"`
	Directors   map[string][]string  `json:"directors"`
	Years       map[int][]string     `json:"years"`
	LastUpdated time.Time            `json:"last_updated"`
	TotalCount  int                  `json:"total_count"`
}

func NewMovieDatabase() *MovieDatabase {
	return &MovieDatabase{
		Movies:    make(map[string]MovieInfo),
		Genres:    make(map[string][]string),
		Directors: make(map[string][]string),
		Years:     make(map[int][]string),
	}
}

func (db *MovieDatabase) Add(movie MovieInfo) error {
	if movie.ID == "" {
		return errors.New("movie id is empty")
	}
	if _, exists := db.Movies[movie.ID]; exists {
		return fmt.Errorf("movie already exists: %s", movie.ID)
	}
	db.Movies[movie.ID] = movie
	for _, g := range uniqueStrings(movie.Genres) {
		db.Genres[g] = appendUnique(db.Genres[g], movie.ID)
	}
	if movie.Director != "" {
		db.Directors[movie.Director] = appendUnique(db.Directors[movie.Director], movie.ID)
	}
	if movie.Year > 0 {
		db.Years[movie.Year] = appendUnique(db.Years[movie.Year], movie.ID)
	}
	db.TotalCount = len(db.Movies)
	return nil
}

func (db *MovieDatabase) Get(id string) (*MovieInfo, error) {
	m, ok := db.Movies[id]
	if !ok {
		return nil, fmt.Errorf("movie not found: %s", id)
	}
	return &m, nil
}

func (db *MovieDatabase) Search(query string) ([]MovieInfo, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	var out []MovieInfo
	for _, m := range db.Movies {
		if strings.Contains(strings.ToLower(m.Title), q) {
			out = append(out, m)
		}
	}
	return out, nil
}

func (db *MovieDatabase) GetByGenre(genre string) ([]MovieInfo, error) {
	return db.getByIDs(db.Genres[genre]), nil
}
func (db *MovieDatabase) GetByYear(year int) ([]MovieInfo, error) {
	return db.getByIDs(db.Years[year]), nil
}
func (db *MovieDatabase) GetByDirector(d string) ([]MovieInfo, error) {
	return db.getByIDs(db.Directors[d]), nil
}

func (db *MovieDatabase) Update(movie MovieInfo) error {
	if err := db.Delete(movie.ID); err != nil {
		return err
	}
	return db.Add(movie)
}

func (db *MovieDatabase) Delete(id string) error {
	m, ok := db.Movies[id]
	if !ok {
		return fmt.Errorf("movie not found: %s", id)
	}
	delete(db.Movies, id)
	for _, g := range m.Genres {
		db.Genres[g] = removeString(db.Genres[g], id)
		if len(db.Genres[g]) == 0 {
			delete(db.Genres, g)
		}
	}
	if m.Director != "" {
		db.Directors[m.Director] = removeString(db.Directors[m.Director], id)
	}
	if m.Year > 0 {
		db.Years[m.Year] = removeString(db.Years[m.Year], id)
	}
	db.TotalCount = len(db.Movies)
	return nil
}

func (db *MovieDatabase) Save(filename string) error {
	db.LastUpdated = time.Now()
	db.TotalCount = len(db.Movies)
	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func (db *MovieDatabase) Load(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, db); err != nil {
		return err
	}
	db.TotalCount = len(db.Movies)
	return nil
}

func (db *MovieDatabase) PrintStatistics() {
	fmt.Println("\n=== Movie Database Statistics ===")
	fmt.Printf("Total Movies: %d\n", db.TotalCount)
	fmt.Printf("Total Genres: %d\n", len(db.Genres))
	fmt.Printf("Total Directors: %d\n", len(db.Directors))
	fmt.Printf("Year buckets: %d\n", len(db.Years))
}

func buildMovieDatabase(apiKey string) (*MovieDatabase, error) {
	db := NewMovieDatabase()
	client := NewTMDBClient(apiKey)
	if err := client.loadGenres(); err != nil {
		return nil, fmt.Errorf("failed to load genres: %w", err)
	}
	queries := []string{"marvel", "star wars", "harry potter", "batman", "comedy", "horror", "romance", "action", "2023", "2022", "2021", "classic"}
	for i, q := range queries {
		fmt.Printf("[%d/%d] Searching for: %s\n", i+1, len(queries), q)
		movies, err := client.searchMovies(q)
		if err != nil {
			fmt.Printf("  Error: %v\n", err)
			continue
		}
		added := 0
		for _, m := range movies {
			mi := MovieInfo{ID: fmt.Sprintf("%d", m.ID), Title: m.Title, Year: extractYear(m.ReleaseDate), Description: m.Overview, Genres: m.Genres, Rating: m.Rating, Source: "TMDB", LastUpdated: time.Now().Format(time.RFC3339)}
			if _, exists := db.Movies[mi.ID]; !exists {
				_ = db.Add(mi)
				added++
			}
		}
		fmt.Printf("  Added %d new movies (found %d total)\n", added, len(movies))
		time.Sleep(1 * time.Second)
	}
	return db, nil
}

// ===== helpers =====
func fetchHTML(pageURL string) (string, error) {
	resp, err := http.Get(pageURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("bad status: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func stripTags(s string) string {
	tagRe := regexp.MustCompile(`<[^>]+>`)
	return tagRe.ReplaceAllString(s, " ")
}

func htmlDecode(s string) string {
	r := strings.NewReplacer("&amp;", "&", "&quot;", `"`, "&#39;", "'", "&lt;", "<", "&gt;", ">")
	return r.Replace(s)
}

func normalizeSpace(s string) string { return strings.Join(strings.Fields(s), " ") }

func resolveURL(baseURL, ref string) string {
	b, err1 := url.Parse(baseURL)
	r, err2 := url.Parse(ref)
	if err1 != nil || err2 != nil {
		return ref
	}
	return b.ResolveReference(r).String()
}

func buildPosterURL(path string) string {
	if path == "" {
		return ""
	}
	return TMDBImageBase + path
}

func extractYear(date string) int {
	if len(date) < 4 {
		return 0
	}
	y, err := strconv.Atoi(date[:4])
	if err != nil {
		return 0
	}
	return y
}

func uniqueStrings(in []string) []string {
	set := make(map[string]struct{})
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := set[s]; ok {
			continue
		}
		set[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func appendUnique(in []string, v string) []string {
	for _, s := range in {
		if s == v {
			return in
		}
	}
	return append(in, v)
}

func removeString(in []string, v string) []string {
	out := in[:0]
	for _, s := range in {
		if s != v {
			out = append(out, s)
		}
	}
	return out
}

func mapKeys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func normalizeTitle(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, ":", " ")
	s = strings.ReplaceAll(s, "-", " ")
	return strings.Join(strings.Fields(s), " ")
}

func scrapeWithRetry(pageURL string, maxAttempts int) ([]Book, string, error) {
	var lastErr error
	for i := 1; i <= maxAttempts; i++ {
		books, htmlText, err := scrapeBooks(pageURL)
		if err == nil {
			return books, htmlText, nil
		}
		lastErr = err
		time.Sleep(time.Duration(200*i) * time.Millisecond)
	}
	return nil, "", lastErr
}

func (db *MovieDatabase) getByIDs(ids []string) []MovieInfo {
	var out []MovieInfo
	for _, id := range ids {
		if m, ok := db.Movies[id]; ok {
			out = append(out, m)
		}
	}
	return out
}

func main() {
	booksURL := "http://books.toscrape.com/catalogue/page-1.html"
	fmt.Println("=== Task 1.1 ===")
	books, _, err := scrapeBooks(booksURL)
	if err == nil {
		fmt.Printf("Found %d books | Avg price: £%.2f\n", len(books), averageBookPrice(books))
		_ = saveBooksToJSON(books, "books.json")
	} else {
		fmt.Printf("Task 1.1 error: %v\n", err)
	}

	fmt.Println("\n=== Task 3.1 ===")
	allBooks, stats, err := scrapePaginatedBooks(booksURL, 5)
	if err == nil {
		printStats(stats)
		_ = saveBooksToJSON(allBooks, "paginated_books.json")
	} else {
		fmt.Printf("Task 3.1 error: %v\n", err)
	}

	apiKey := strings.TrimSpace(os.Getenv("TMDB_API_KEY"))
	if apiKey == "" {
		fmt.Println("\nTMDB_API_KEY chưa được set -> bỏ qua chạy Task 2.1, 2.2, 4.1")
		return
	}

	fmt.Println("\n=== Task 2.1 ===")
	client := NewTMDBClient(apiKey)
	if err := client.loadGenres(); err == nil {
		movies, err2 := client.searchMovies("inception")
		if err2 == nil {
			fmt.Printf("Found %d movies for inception\n", len(movies))
			_ = saveMoviesToJSON(movies, "tmdb_results.json")
		}
	}

	fmt.Println("\n=== Task 2.2 ===")
	agg := NewMovieAggregator(NewTMDBSource(apiKey), NewMockScraperSource("MovieScraper"))
	aggMovies, err := agg.Search("spider-man", 10)
	if err == nil {
		generateReport(aggMovies)
		_ = saveToJSON(aggMovies, "aggregated_movies.json")
	}

	fmt.Println("\n=== Task 4.1 ===")
	db, err := buildMovieDatabase(apiKey)
	if err == nil {
		db.PrintStatistics()
		_ = db.Save("movie_database.json")
	}
}
