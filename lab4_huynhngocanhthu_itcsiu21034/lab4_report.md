---
title: Lab 04 Report
tags: [lab4, report]
---

# Net-Centric Programming Lab 04 Report
- **Group:**
-- *Student 1: Huynh Ngoc Anh Thu. ID: ITCSIU21034*
-- *Student 2: Nguyen Lap Thuan. ID: ITCSIU22279*
___
**Content**
[toc]
___

## Task 1.1: Book Information Scraper
- Implemented `Book` struct, HTML scraping from `books.toscrape.com`, field extraction (title, price, rating, availability, image URL), and JSON export.
- Added average price calculation for summary.

## Task 2.1: TMDB API Client
- Implemented `TMDBClient` with:
  - `loadGenres()` from `/genre/movie/list`
  - `searchMovies(query)` from `/search/movie`
  - `getMovieDetails(id)` from `/movie/{id}`
- Added response status handling, timeout, rate-limit response handling (`429`), genre ID mapping, poster URL building, and JSON export.

## Task 2.2: Multi-Source Movie Aggregator
- Implemented `MovieInfo`, `MovieSource`, `TMDBSource`, and `MockScraperSource`.
- Implemented concurrent source querying using goroutines + wait group.
- Implemented deduplication by title similarity and merging strategy (best rating + combined genres).
- Added summary report generation and JSON export.

## Task 3.1: Paginated Content Scraper
- Implemented paginated scraping with:
  - next-page discovery (`getNextPageURL`)
  - retry mechanism (`scrapeWithRetry`)
  - rate limiting (1 request/second)
  - statistics tracking (`ScraperStats`)
- Exported merged results to JSON.

## Task 4.1: Movie Database Builder (Required)
- Implemented `MovieDatabase` with indexes:
  - `Movies`, `Genres`, `Directors`, `Years`
- Implemented CRUD-like operations:
  - `Add`, `Get`, `Search`, `GetByGenre`, `GetByYear`, `GetByDirector`, `Update`, `Delete`, `Save`, `Load`
- Implemented pipeline `buildMovieDatabase(apiKey)` to collect movies from TMDB queries and persist to `movie_database.json`.
- Added statistics printing.

## Run Instructions
```bash
go run main.go
```

For TMDB tasks, set API key first:

```bash
export TMDB_API_KEY="YOUR_TMDB_API_KEY"
go run main.go
```

## Output Files
- `books.json`
- `paginated_books.json`
- `tmdb_results.json` (when API key is set)
- `aggregated_movies.json` (when API key is set)
- `movie_database.json` (when API key is set)
