package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// validateISBN validates general ISBN-10 or ISBN-13 format
func ValidateISBN(isbn string) error {
	re := regexp.MustCompile(`-`)
	isbn = re.ReplaceAllString(isbn, "")

	if len(isbn) != 10 && len(isbn) != 13 {
		return fmt.Errorf("ISBN must be 10 or 13 digits")
	}

	if !regexp.MustCompile(`^\d+$`).MatchString(isbn) {
		return fmt.Errorf("ISBN must contain only digits")
	}

	return nil
}

// validatePublishedYear validates logical year values
func ValidatePublishedYear(year int) error {
	currentYear := time.Now().Year()
	if year < 1800 || year > currentYear {
		return fmt.Errorf("published year must be between 1800 and %d", currentYear)
	}
	return nil
}

// parseIntQuery parses an integer query parameter from the URL
func ParseIntQuery(c *gin.Context, key string, defaultValue int) int {
	valueStr := c.Query(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}
