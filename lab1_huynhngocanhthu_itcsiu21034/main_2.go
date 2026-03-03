//go:build main2

package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// ======================================
// Part 2 Sample: Property struct
// ======================================
type Property struct {
	Name     string
	Price    float64
	Area     float64
	Bedrooms int
	District string
}

// Task 3.2: LoanInfo struct
type LoanInfo struct {
	LoanAmount     float64
	MonthlyPayment float64
	TotalInterest  float64
}

// Task 2.2: District stats struct
type DistrictStats struct {
	District          string
	Count             int
	AveragePrice      float64
	MostExpensiveName string
	MostExpensive     float64
}

// ======================================
// Task 1.2: formatPrice()
// ======================================
func formatPrice(vnd float64) string {
	if vnd >= 1_000_000_000 {
		return fmt.Sprintf("%.1f tỷ VND", vnd/1_000_000_000)
	}
	return fmt.Sprintf("%.0f triệu VND", vnd/1_000_000)
}

// Task 1.2: categorizeProperty()
func categorizeProperty(pricePerM2 float64) string {
	if pricePerM2 > 50_000_000 {
		return "LUXURY"
	} else if pricePerM2 > 30_000_000 {
		return "PREMIUM"
	} else if pricePerM2 > 20_000_000 {
		return "STANDARD"
	}
	return "BUDGET"
}

// ======================================
// Task 3 Sample: Methods on Property
// ======================================
func (p Property) PricePerM2() float64 {
	if p.Area == 0 {
		return 0
	}
	return p.Price / p.Area
}

func (p Property) IsAffordable(budget float64) bool {
	return p.Price <= budget
}

// ======================================
// Task 3.1: Investment calculator
// ======================================
func (p Property) CalculateROI(monthlyRent float64) float64 {
	if p.Price == 0 {
		return 0
	}
	return (monthlyRent * 12 / p.Price) * 100
}

func (p Property) InvestmentGrade(monthlyRent float64) string {
	roi := p.CalculateROI(monthlyRent)
	switch {
	case roi > 8:
		return "EXCELLENT"
	case roi >= 5:
		return "GOOD"
	case roi >= 3:
		return "FAIR"
	default:
		return "POOR"
	}
}

func findBestInvestment(properties []Property, rents []float64) Property {
	if len(properties) == 0 {
		return Property{}
	}
	best := properties[0]
	bestROI := best.CalculateROI(rents[0])

	for i := 1; i < len(properties) && i < len(rents); i++ {
		roi := properties[i].CalculateROI(rents[i])
		if roi > bestROI {
			bestROI = roi
			best = properties[i]
		}
	}
	return best
}

// ======================================
// Task 3.2: Loan calculator
// ======================================
func calculateMonthlyPayment(loanAmount, annualRate float64, years int) float64 {
	monthlyRate := annualRate / 100 / 12
	numPayments := float64(years * 12)

	if annualRate == 0 {
		return loanAmount / numPayments
	}

	factor := math.Pow(1+monthlyRate, numPayments)
	return loanAmount * monthlyRate * factor / (factor - 1)
}

func (p Property) CalculateLoan(downPaymentPercent, interestRate float64, years int) LoanInfo {
	loanAmount := p.Price * (1 - downPaymentPercent/100)
	monthlyPayment := calculateMonthlyPayment(loanAmount, interestRate, years)
	totalPaid := monthlyPayment * float64(years*12)
	totalInterest := totalPaid - loanAmount

	return LoanInfo{
		LoanAmount:     loanAmount,
		MonthlyPayment: monthlyPayment,
		TotalInterest:  totalInterest,
	}
}

// ======================================
// Task 2.1: Search functions
// ======================================
func findPropertiesInBudget(properties []Property, maxBudget float64) []Property {
	var result []Property
	for _, prop := range properties {
		if prop.Price <= maxBudget {
			result = append(result, prop)
		}
	}
	return result
}

func findPropertiesByBedrooms(properties []Property, bedrooms int) []Property {
	var result []Property
	for _, prop := range properties {
		if prop.Bedrooms == bedrooms {
			result = append(result, prop)
		}
	}
	return result
}

// ======================================
// Task 2.2: District analysis with maps
// ======================================
func analyzeByDistrict(properties []Property) map[string][]Property {
	districtMap := make(map[string][]Property)
	for _, prop := range properties {
		districtMap[prop.District] = append(districtMap[prop.District], prop)
	}
	return districtMap
}

func calculateDistrictStats(districtMap map[string][]Property) []DistrictStats {
	stats := make([]DistrictStats, 0, len(districtMap))

	for district, props := range districtMap {
		if len(props) == 0 {
			continue
		}

		totalPrice := 0.0
		mostExpensive := props[0]

		for _, p := range props {
			totalPrice += p.Price
			if p.Price > mostExpensive.Price {
				mostExpensive = p
			}
		}

		stats = append(stats, DistrictStats{
			District:          district,
			Count:             len(props),
			AveragePrice:      totalPrice / float64(len(props)),
			MostExpensiveName: mostExpensive.Name,
			MostExpensive:     mostExpensive.Price,
		})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].AveragePrice > stats[j].AveragePrice
	})

	return stats
}

// ======================================
// Part 4 Sample: recommendProperty()
// ======================================
func recommendProperty(p Property, budget, maxMonthlyPayment float64) string {
	if !p.IsAffordable(budget) {
		return "SKIP - Over budget"
	}

	loanInfo := p.CalculateLoan(20, 8.5, 20)
	if loanInfo.MonthlyPayment > maxMonthlyPayment {
		return "CONSIDER - High monthly payment"
	}

	assumedMonthlyRent := p.Price * 0.012
	roi := p.CalculateROI(assumedMonthlyRent)
	if roi > 10 {
		return "BUY NOW - Excellent ROI"
	} else if roi > 6 {
		return "GOOD BUY - Solid investment"
	}
	return "MAYBE - Average investment"
}

// ======================================
// Task 4.1: smartRecommendProperty()
// ======================================
func smartRecommendProperty(p Property, budget, maxMonthlyPayment float64) (string, string) {
	if !p.IsAffordable(budget) {
		return "SKIP", "Over budget"
	}

	loanInfo := p.CalculateLoan(20, 8.5, 20)
	bonus := []string{}
	warnings := []string{}

	if loanInfo.MonthlyPayment > maxMonthlyPayment {
		warnings = append(warnings, "High monthly payment")
	}

	if p.District == "District 1" || p.District == "District 2" || p.District == "District 7" {
		bonus = append(bonus, "Premium location")
	}

	if p.Area >= 50 && p.Area <= 100 {
		bonus = append(bonus, "Optimal size")
	}

	if p.PricePerM2() > 60_000_000 {
		warnings = append(warnings, "High price per m2")
	}

	recommendation := "NEUTRAL"
	if len(warnings) == 0 && len(bonus) >= 2 {
		recommendation = "STRONG BUY"
	} else if len(warnings) <= 1 && len(bonus) >= 1 {
		recommendation = "GOOD BUY"
	} else if len(warnings) >= 2 {
		recommendation = "RISKY"
	}

	details := fmt.Sprintf("Bonus: %v, Warnings: %v", bonus, warnings)
	return recommendation, details
}

// ======================================
// Task 4.2: Portfolio optimizer
// ======================================
func estimateMonthlyRent(p Property) float64 {
	// Simple assumption for this lab: 0.9% price/month as rental estimate
	return p.Price * 0.009
}

func optimizePortfolio(properties []Property, totalBudget float64) []Property {
	sortedProperties := append([]Property(nil), properties...)
	sort.Slice(sortedProperties, func(i, j int) bool {
		roiI := sortedProperties[i].CalculateROI(estimateMonthlyRent(sortedProperties[i]))
		roiJ := sortedProperties[j].CalculateROI(estimateMonthlyRent(sortedProperties[j]))
		return roiI > roiJ
	})

	var portfolio []Property
	remainingBudget := totalBudget
	for _, prop := range sortedProperties {
		if prop.Price <= remainingBudget {
			portfolio = append(portfolio, prop)
			remainingBudget -= prop.Price
		}
	}
	return portfolio
}

// ======================================
// Helper I/O functions
// ======================================
func readLine(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func readFloat(scanner *bufio.Scanner, prompt string) float64 {
	for {
		input := readLine(scanner, prompt)
		var v float64
		if _, err := fmt.Sscanf(input, "%f", &v); err == nil {
			return v
		}
		fmt.Println("Invalid number, please try again.")
	}
}

func readInt(scanner *bufio.Scanner, prompt string) int {
	for {
		input := readLine(scanner, prompt)
		var v int
		if _, err := fmt.Sscanf(input, "%d", &v); err == nil {
			return v
		}
		fmt.Println("Invalid integer, please try again.")
	}
}

func printProperties(properties []Property) {
	if len(properties) == 0 {
		fmt.Println("No properties found.")
		return
	}
	for i, p := range properties {
		fmt.Printf("%d. %s | %s | %s | %.1f m2 | %d BR | %.0f VND/m2\n",
			i+1, p.Name, p.District, formatPrice(p.Price), p.Area, p.Bedrooms, p.PricePerM2())
	}
}

// ======================================
// Task 1.1 + Task 1.2 demo outputs
// ======================================
func runPart1Demo(properties []Property) {
	fmt.Println("\n=== Task 1.1: Property Comparison ===")

	cheapest := properties[0]
	for _, p := range properties {
		fmt.Printf("%s - %.0f VND/m2\n", p.Name, p.PricePerM2())
		if p.PricePerM2() < cheapest.PricePerM2() {
			cheapest = p
		}
	}
	fmt.Printf("Cheapest per m2: %s at %.0f VND/m2\n", cheapest.Name, cheapest.PricePerM2())

	fmt.Println("\n=== Task 1.2: Property Categories ===")
	count := map[string]int{"LUXURY": 0, "PREMIUM": 0, "STANDARD": 0, "BUDGET": 0}
	for _, p := range properties {
		cat := categorizeProperty(p.PricePerM2())
		count[cat]++
		fmt.Printf("%s: %s (%s)\n", p.Name, cat, formatPrice(p.Price))
	}

	fmt.Println("Category Summary:")
	fmt.Printf("LUXURY: %d properties\n", count["LUXURY"])
	fmt.Printf("PREMIUM: %d properties\n", count["PREMIUM"])
	fmt.Printf("STANDARD: %d properties\n", count["STANDARD"])
	fmt.Printf("BUDGET: %d properties\n", count["BUDGET"])
}

func main() {
	// Data used across all tasks
	properties := []Property{
		{"Saigon Apartment", 2_500_000_000, 75.5, 2, "District 1"},
		{"HCMC House", 4_200_000_000, 120.0, 3, "District 7"},
		{"Budget Studio", 800_000_000, 35.0, 1, "Binh Thanh"},
	}

	// Task 3.1 sample rental data (same order as properties)
	monthlyRents := []float64{25_000_000, 35_000_000, 12_000_000}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== Property Analyzer Menu ===")
		fmt.Println("1. View all properties")
		fmt.Println("2. Search by budget")
		fmt.Println("3. Investment analysis")
		fmt.Println("4. Loan calculator")
		fmt.Println("5. Get recommendations")
		fmt.Println("6. Optimize portfolio")
		fmt.Println("7. Run Task 1 demos (1.1 + 1.2)")
		fmt.Println("8. District analysis")
		fmt.Println("9. Search by bedrooms")
		fmt.Println("0. Exit")

		choice := readInt(scanner, "Choose option: ")

		switch choice {
		case 1:
			printProperties(properties)

		case 2:
			budget := readFloat(scanner, "Max budget (VND): ")
			affordable := findPropertiesInBudget(properties, budget)
			fmt.Printf("\nProperties under %.0f VND:\n", budget)
			printProperties(affordable)

		case 3:
			fmt.Println("\n=== Investment Analysis ===")
			for i, p := range properties {
				roi := p.CalculateROI(monthlyRents[i])
				grade := p.InvestmentGrade(monthlyRents[i])
				fmt.Printf("%s: ROI %.1f%% per year - %s\n", p.Name, roi, grade)
			}
			best := findBestInvestment(properties, monthlyRents)
			bestROI := best.CalculateROI(monthlyRents[indexOfProperty(properties, best.Name)])
			fmt.Printf("Best Investment: %s (%.1f%% ROI)\n", best.Name, bestROI)

		case 4:
			fmt.Println("\nChoose property:")
			for i, p := range properties {
				fmt.Printf("%d. %s\n", i+1, p.Name)
			}
			idx := readInt(scanner, "Property number: ") - 1
			if idx < 0 || idx >= len(properties) {
				fmt.Println("Invalid property selection.")
				continue
			}
			down := readFloat(scanner, "Down payment percent (e.g. 20): ")
			rate := readFloat(scanner, "Interest rate per year (e.g. 8.5): ")
			years := readInt(scanner, "Loan term (years): ")
			loan := properties[idx].CalculateLoan(down, rate, years)
			fmt.Printf("\n%s:\n", properties[idx].Name)
			fmt.Printf("  Loan Amount: %s\n", formatPrice(loan.LoanAmount))
			fmt.Printf("  Monthly Payment: %s\n", formatPrice(loan.MonthlyPayment))
			fmt.Printf("  Total Interest: %s over %d years\n", formatPrice(loan.TotalInterest), years)

		case 5:
			budget := readFloat(scanner, "Budget (VND): ")
			maxPay := readFloat(scanner, "Max monthly payment you accept (VND): ")
			fmt.Println("\n=== Recommendations ===")
			for _, p := range properties {
				basic := recommendProperty(p, budget, maxPay)
				smart, details := smartRecommendProperty(p, budget, maxPay)
				fmt.Printf("%s\n  Basic: %s\n  Smart: %s\n  %s\n", p.Name, basic, smart, details)
			}

		case 6:
			budget := readFloat(scanner, "Total budget (VND): ")
			portfolio := optimizePortfolio(properties, budget)
			fmt.Println("\n=== Portfolio Optimization ===")
			fmt.Printf("Budget: %s\n", formatPrice(budget))
			total := 0.0
			for i, p := range portfolio {
				roi := p.CalculateROI(estimateMonthlyRent(p))
				fmt.Printf("%d. %s: %s (ROI: %.1f%%)\n", i+1, p.Name, formatPrice(p.Price), roi)
				total += p.Price
			}
			fmt.Printf("Total Invested: %s\n", formatPrice(total))
			fmt.Printf("Remaining Budget: %s\n", formatPrice(budget-total))

		case 7:
			runPart1Demo(properties)

		case 8:
			dm := analyzeByDistrict(properties)
			stats := calculateDistrictStats(dm)
			fmt.Println("\n=== District Analysis ===")
			for i, s := range stats {
				fmt.Printf("%d. %s: %d properties, Avg: %s, Most expensive: %s (%s)\n",
					i+1, s.District, s.Count, formatPrice(s.AveragePrice), s.MostExpensiveName, formatPrice(s.MostExpensive))
			}

		case 9:
			br := readInt(scanner, "Bedrooms: ")
			matched := findPropertiesByBedrooms(properties, br)
			fmt.Printf("\nProperties with %d bedrooms:\n", br)
			printProperties(matched)

		case 0:
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid option!")
		}
	}
}

func indexOfProperty(properties []Property, name string) int {
	for i, p := range properties {
		if p.Name == name {
			return i
		}
	}
	return 0
}
