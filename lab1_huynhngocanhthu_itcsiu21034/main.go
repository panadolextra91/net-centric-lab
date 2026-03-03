package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// =========================================================
// Part 1: Variables and Basic Types
// =========================================================
// Ghi chú:
// - Bản này nâng cấp từ biến rời rạc sang struct/slice để dễ mở rộng.
// - Các task được đánh dấu rõ theo số trong PDF để tiện đối chiếu khi chấm.

// Category represents the type of a real estate property.
type Category int

const (
	Apartment Category = iota // Căn hộ
	Villa                     // Biệt thự
	TownHouse                 // Nhà phố
	Land                      // Đất nền
)

// String returns a human-readable Vietnamese label for the Category.
func (c Category) String() string {
	switch c {
	case Apartment:
		return "Căn hộ"
	case Villa:
		return "Biệt thự"
	case TownHouse:
		return "Nhà phố"
	case Land:
		return "Đất nền"
	default:
		return "Không xác định"
	}
}

// Property holds all relevant information about a real estate listing.
type Property struct {
	ID        int
	Name      string
	District  string
	Area      float64 // m²
	Price     float64 // VND
	Bedrooms  int
	Category  Category
	YearBuilt int
}

// LoanInfo stores the result of a mortgage/loan calculation.
type LoanInfo struct {
	PropertyPrice  float64
	DownPayment    float64 // percentage
	InterestRate   float64 // annual rate
	TermYears      int
	MonthlyPayment float64
	TotalPaid      float64
	TotalInterest  float64
}

// DistrictStat aggregates property statistics for a given district.
type DistrictStat struct {
	District      string
	Count         int
	AvgPrice      float64
	AvgPriceM2    float64
	MinPrice      float64
	MaxPrice      float64
	MostExpensive string // name of the most expensive property in the district
}

// ---------------------------------------------------------
// Task 1.2: Price Categories + formatPrice
// ---------------------------------------------------------
// formatPrice converts a VND amount to tỷ or triệu
func formatPrice(vnd float64) string {
	if vnd >= 1_000_000_000 {
		return fmt.Sprintf("%.2f tỷ", vnd/1e9)
	}
	return fmt.Sprintf("%.0f triệu", vnd/1e6)
}

// PricePerM2 returns the price per square meter.
func (p Property) PricePerM2() float64 {
	if p.Area == 0 {
		return 0
	}
	return p.Price / p.Area
}

// Categorize classifies a property into a market segment based on its price per m².
//
//	Luxury   → > 100 triệu/m²
//	Premium  → > 60 triệu/m²
//	Standard → > 30 triệu/m²
//	Budget   → ≤ 30 triệu/m²
func (p Property) Categorize() string {
	m2 := p.PricePerM2()
	switch {
	case m2 > 100e6:
		return "Luxury"
	case m2 > 60e6:
		return "Premium"
	case m2 > 30e6:
		return "Standard"
	default:
		return "Budget"
	}
}

// IsAffordable checks whether the property falls within the given budget.
func (p Property) IsAffordable(budget float64) bool {
	return p.Price <= budget
}

// ---------------------------------------------------------
// Task 3.1: Investment Calculator
// ---------------------------------------------------------
// CalculateROI returns the Return on Investment percentage based on an annual rental yield.
// rentalYield is expressed as a decimal (e.g., 0.05 = 5%).
func (p Property) CalculateROI(rentalYield float64) float64 {
	if p.Price == 0 {
		return 0
	}
	// Simplified: ROI = annualRent / price * 100
	annualRent := p.Price * rentalYield
	return (annualRent / p.Price) * 100
}

// InvestmentGrade assigns a letter grade based on the property's ROI at a default 5% yield.
//
//	A  → ROI ≥ 8%
//	B  → ROI ≥ 5%
//	C  → ROI ≥ 3%
//	D  → ROI < 3%
func (p Property) InvestmentGrade() string {
	roi := p.CalculateROI(0.05)
	switch {
	case roi >= 8:
		return "A"
	case roi >= 5:
		return "B"
	case roi >= 3:
		return "C"
	default:
		return "D"
	}
}

// ---------------------------------------------------------
// Task 3.2: Loan Calculator
// ---------------------------------------------------------
// CalculateLoan computes monthly payment, total paid, and total interest using
// the standard fixed-rate amortization formula.  Uses a pointer receiver because
// it accesses the property's price to derive the principal.
func (p *Property) CalculateLoan(downPaymentPct, annualRate float64, years int) LoanInfo {
	principal := p.Price * (1 - downPaymentPct)
	monthlyRate := annualRate / 12
	n := float64(years * 12)

	var monthlyPayment float64
	if monthlyRate == 0 {
		// Edge case: 0% interest
		monthlyPayment = principal / n
	} else {
		// M = P * [r(1+r)^n] / [(1+r)^n - 1]
		factor := math.Pow(1+monthlyRate, n)
		monthlyPayment = principal * (monthlyRate * factor) / (factor - 1)
	}

	totalPaid := monthlyPayment * n
	totalInterest := totalPaid - principal

	return LoanInfo{
		PropertyPrice:  p.Price,
		DownPayment:    downPaymentPct,
		InterestRate:   annualRate,
		TermYears:      years,
		MonthlyPayment: monthlyPayment,
		TotalPaid:      totalPaid,
		TotalInterest:  totalInterest,
	}
}

// ---------------------------------------------------------
// Task 2.2\: District Analysis with Maps
// ---------------------------------------------------------
// AnalyzeByDistrict groups properties by district, computes statistics, and
// returns the results sorted by average price in DESCENDING order.
// Uses the map[string][]Property pattern for cleaner aggregation.
func AnalyzeByDistrict(properties []Property) []DistrictStat {
	// Step 1: Group properties by district
	distMap := make(map[string][]Property)
	for _, p := range properties {
		distMap[p.District] = append(distMap[p.District], p)
	}

	// Step 2: Compute statistics for each district
	results := make([]DistrictStat, 0, len(distMap))
	for dist, props := range distMap {
		var totalPrice, totalPriceM2 float64
		minPrice := props[0].Price
		maxPrice := props[0].Price
		mostExpensiveName := props[0].Name

		for _, p := range props {
			totalPrice += p.Price
			totalPriceM2 += p.PricePerM2()

			if p.Price < minPrice {
				minPrice = p.Price
			}
			if p.Price > maxPrice {
				maxPrice = p.Price
				mostExpensiveName = p.Name
			}
		}

		count := float64(len(props))
		results = append(results, DistrictStat{
			District:      dist,
			Count:         len(props),
			AvgPrice:      totalPrice / count,
			AvgPriceM2:    totalPriceM2 / count,
			MinPrice:      minPrice,
			MaxPrice:      maxPrice,
			MostExpensive: mostExpensiveName,
		})
	}

	// Step 3: Sort by average price descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].AvgPrice > results[j].AvgPrice
	})

	return results
}

// ---------------------------------------------------------
// Task 2.1\: Property Search
// ---------------------------------------------------------
// Ghi chú:
// - PDF gợi ý tách search theo budget/bedrooms.
// - Bản này mở rộng thành SmartRecommend: lọc theo budget + min area + district.
// SmartRecommend filters properties by budget, minimum area, and preferred district,
// then returns the matches sorted by price-per-m² ascending (best value first).
func SmartRecommend(properties []Property, budget, minArea float64, preferredDistrict string) []Property {
	var results []Property

	for _, p := range properties {
		if p.Price > budget {
			continue
		}
		if p.Area < minArea {
			continue
		}
		if preferredDistrict != "" && !strings.EqualFold(p.District, preferredDistrict) {
			continue
		}
		results = append(results, p)
	}

	// Sort by price per m² ascending — best bang-for-buck first
	sort.Slice(results, func(i, j int) bool {
		return results[i].PricePerM2() < results[j].PricePerM2()
	})

	return results
}

// ---------------------------------------------------------
// Task 4.2\: Portfolio Optimizer
// ---------------------------------------------------------
// OptimizePortfolio uses a Greedy Algorithm to select properties that maximize
// ROI within the given budget.  Properties are sorted by ROI descending, then
// greedily picked if they fit the remaining budget.
func OptimizePortfolio(properties []Property, totalBudget, defaultYield float64) []Property {
	// Build candidate list with pre-calculated ROI
	type candidate struct {
		prop Property
		roi  float64
	}

	candidates := make([]candidate, 0, len(properties))
	for _, p := range properties {
		candidates = append(candidates, candidate{
			prop: p,
			roi:  p.CalculateROI(defaultYield),
		})
	}

	// Sort by ROI descending
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].roi > candidates[j].roi
	})

	// Greedy selection
	var portfolio []Property
	remaining := totalBudget

	for _, c := range candidates {
		if c.prop.Price <= remaining {
			portfolio = append(portfolio, c.prop)
			remaining -= c.prop.Price
		}
	}

	return portfolio
}

// ---------------------------------------------------------
// Task 1.1\: Add More Properties
// ---------------------------------------------------------
// Ghi chú:
// - Thay vì 3 biến property riêng lẻ, dùng []Property để quản lý dữ liệu tập trung.
// seedData initializes the system with representative properties across HCMC districts.
func seedData() []Property {
	return []Property{
		{
			ID: 1, Name: "Vinhomes Central Park", District: "Bình Thạnh",
			Area: 80, Price: 5_500_000_000, Bedrooms: 2,
			Category: Apartment, YearBuilt: 2018,
		},
		{
			ID: 2, Name: "Masteri Thảo Điền", District: "Quận 2",
			Area: 70, Price: 4_200_000_000, Bedrooms: 2,
			Category: Apartment, YearBuilt: 2017,
		},
		{
			ID: 3, Name: "Biệt thự Lucasta", District: "Quận 7",
			Area: 200, Price: 15_000_000_000, Bedrooms: 4,
			Category: Villa, YearBuilt: 2020,
		},
		{
			ID: 4, Name: "Nhà phố Nguyễn Huệ", District: "Quận 1",
			Area: 60, Price: 8_000_000_000, Bedrooms: 3,
			Category: TownHouse, YearBuilt: 2015,
		},
		{
			ID: 5, Name: "Đất nền Vincity", District: "Quận 9",
			Area: 120, Price: 3_600_000_000, Bedrooms: 0,
			Category: Land, YearBuilt: 0,
		},
		{
			ID: 6, Name: "Sunrise City View", District: "Quận 7",
			Area: 90, Price: 4_800_000_000, Bedrooms: 2,
			Category: Apartment, YearBuilt: 2019,
		},
	}
}

// ---------------------------------------------------------
// Part 5\: Putting It All Together (Display layer)
// ---------------------------------------------------------
// displayAll prints every property in a formatted table.
func displayAll(properties []Property) {
	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                                    DANH SÁCH BẤT ĐỘNG SẢN                                              ║")
	fmt.Println("╠════╦══════════════════════════╦══════════════╦═════════╦══════════════╦══════╦══════════╦══════════╦═════╣")
	fmt.Println("║ ID ║ Tên                      ║ Quận         ║ DT (m²) ║ Giá          ║ P.Ng ║ Loại     ║ Phân Khúc║ Năm ║")
	fmt.Println("╠════╬══════════════════════════╬══════════════╬═════════╬══════════════╬══════╬══════════╬══════════╬═════╣")

	for _, p := range properties {
		yearStr := fmt.Sprintf("%d", p.YearBuilt)
		if p.YearBuilt == 0 {
			yearStr = "N/A"
		}
		fmt.Printf("║ %-2d ║ %-24s ║ %-12s ║ %7.0f ║ %12s ║ %4d ║ %-8s ║ %-8s ║ %-3s ║\n",
			p.ID, p.Name, p.District, p.Area, formatPrice(p.Price), p.Bedrooms, p.Category, p.Categorize(), yearStr)
	}

	fmt.Println("╚════╩══════════════════════════╩══════════════╩═════════╩══════════════╩══════╩══════════╩══════════╩═════╝")
	fmt.Println()
}

// Task 2.2 output
// displayDistrictStats prints district analysis results in a formatted table.
func displayDistrictStats(stats []DistrictStat) {
	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════════════════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                          PHÂN TÍCH THEO QUẬN (sắp xếp theo giá TB giảm dần)                               ║")
	fmt.Println("╠══════════════╦══════╦════════════════╦════════════════╦════════════════╦══════════════╦══════════════════════╣")
	fmt.Println("║ Quận         ║  SL  ║ Giá TB         ║ Giá/m² TB      ║ Giá thấp nhất  ║ Giá cao nhất ║ BĐS đắt nhất        ║")
	fmt.Println("╠══════════════╬══════╬════════════════╬════════════════╬════════════════╬══════════════╬══════════════════════╣")

	for _, s := range stats {
		fmt.Printf("║ %-12s ║ %4d ║ %14s ║ %12s/m² ║ %14s ║ %12s ║ %-20s ║\n",
			s.District, s.Count,
			formatPrice(s.AvgPrice),
			formatPrice(s.AvgPriceM2),
			formatPrice(s.MinPrice),
			formatPrice(s.MaxPrice),
			s.MostExpensive,
		)
	}

	fmt.Println("╚══════════════╩══════╩════════════════╩════════════════╩════════════════╩══════════════╩══════════════════════╝")
	fmt.Println()
}

// Task 2.1 output
// displayRecommendations prints the Smart Recommend results.
func displayRecommendations(results []Property) {
	if len(results) == 0 {
		fmt.Print("\n  ⚠  Không tìm thấy bất động sản phù hợp với tiêu chí của bạn.\n\n")
		return
	}

	fmt.Printf("\n  ✅ Tìm thấy %d bất động sản phù hợp (sắp xếp theo giá/m² tăng dần):\n\n", len(results))
	for i, p := range results {
		fmt.Printf("  %d. %s — %s\n", i+1, p.Name, p.District)
		fmt.Printf("     Giá: %s | DT: %.0f m² | Giá/m²: %s\n",
			formatPrice(p.Price), p.Area, formatPrice(p.PricePerM2()))
		fmt.Printf("     Loại: %s | Phòng ngủ: %d\n\n", p.Category, p.Bedrooms)
	}
}

// Task 3.2 output
// displayLoanInfo prints the loan calculation results.
func displayLoanInfo(loan LoanInfo) {
	fmt.Println()
	fmt.Println("  ╔══════════════════════════════════════════╗")
	fmt.Println("  ║        CHI TIẾT KHOẢN VAY                ║")
	fmt.Println("  ╠══════════════════════════════════════════╣")
	fmt.Printf("  ║  Giá BĐS:          %20s  ║\n", formatPrice(loan.PropertyPrice))
	fmt.Printf("  ║  Trả trước:         %19.0f%%  ║\n", loan.DownPayment*100)
	fmt.Printf("  ║  Lãi suất/năm:      %19.0f%%  ║\n", loan.InterestRate*100)
	fmt.Printf("  ║  Thời hạn:          %17d năm  ║\n", loan.TermYears)
	fmt.Println("  ╠══════════════════════════════════════════╣")
	fmt.Printf("  ║  💰 Trả hàng tháng:  %18s  ║\n", formatPrice(loan.MonthlyPayment))
	fmt.Printf("  ║  💸 Tổng trả:        %18s  ║\n", formatPrice(loan.TotalPaid))
	fmt.Printf("  ║  📊 Tổng lãi:        %18s  ║\n", formatPrice(loan.TotalInterest))
	fmt.Println("  ╚══════════════════════════════════════════╝")
	fmt.Println()
}

// Task 4.2 output
// displayPortfolio prints the optimized portfolio selection.
func displayPortfolio(portfolio []Property, budget, yield float64) {
	if len(portfolio) == 0 {
		fmt.Print("\n  ⚠  Không thể chọn BĐS nào trong ngân sách này.\n\n")
		return
	}

	fmt.Println()
	fmt.Println("  ╔══════════════════════════════════════════════════════════╗")
	fmt.Println("  ║         DANH MỤC ĐẦU TƯ TỐI ƯU (Greedy by ROI)       ║")
	fmt.Println("  ╚══════════════════════════════════════════════════════════╝")
	fmt.Println()

	var totalCost float64
	for i, p := range portfolio {
		roi := p.CalculateROI(yield)
		fmt.Printf("  %d. %s — %s\n", i+1, p.Name, p.District)
		fmt.Printf("     Giá: %s | ROI: %.2f%% | Hạng: %s\n\n",
			formatPrice(p.Price), roi, p.InvestmentGrade())
		totalCost += p.Price
	}

	fmt.Printf("  📊 Tổng chi phí: %s / Ngân sách: %s\n", formatPrice(totalCost), formatPrice(budget))
	fmt.Printf("  💰 Còn lại:      %s\n\n", formatPrice(budget-totalCost))
}

// Task 3.1 output
// displayInvestmentGrades prints the grade for every property.
func displayInvestmentGrades(properties []Property) {
	fmt.Println()
	fmt.Println("  ╔══════════════════════════════════════════════════════════╗")
	fmt.Println("  ║              XẾP HẠNG ĐẦU TƯ (Yield mặc định 5%)      ║")
	fmt.Println("  ╚══════════════════════════════════════════════════════════╝")
	fmt.Println()

	for _, p := range properties {
		roi := p.CalculateROI(0.05)
		grade := p.InvestmentGrade()

		// Color-code the grade with emoji
		var icon string
		switch grade {
		case "A":
			icon = "🟢"
		case "B":
			icon = "🔵"
		case "C":
			icon = "🟡"
		default:
			icon = "🔴"
		}

		fmt.Printf("  %s [Hạng %s] %s — %s | ROI: %.2f%% | Giá/m²: %s\n",
			icon, grade, p.Name, p.District, roi, formatPrice(p.PricePerM2()))
	}
	fmt.Println()
}

// ---------------------------------------------------------
// Part 5\: Input handling helpers
// ---------------------------------------------------------
// readFloat reads a float64 from the scanner with a prompt. Re-prompts on invalid input.
func readFloat(scanner *bufio.Scanner, prompt string) float64 {
	for {
		fmt.Print(prompt)
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())
		var val float64
		_, err := fmt.Sscanf(input, "%f", &val)
		if err == nil {
			return val
		}
		fmt.Println("  ❌ Giá trị không hợp lệ, vui lòng nhập lại.")
	}
}

// readInt reads an int from the scanner with a prompt. Re-prompts on invalid input.
func readInt(scanner *bufio.Scanner, prompt string) int {
	for {
		fmt.Print(prompt)
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())
		var val int
		_, err := fmt.Sscanf(input, "%d", &val)
		if err == nil {
			return val
		}
		fmt.Println("  ❌ Giá trị không hợp lệ, vui lòng nhập lại.")
	}
}

// readString reads a trimmed string from the scanner with a prompt.
func readString(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

// findPropertyByID searches for a property by ID. Returns a pointer to the
// property and true if found, nil and false otherwise.
func findPropertyByID(properties []Property, id int) (*Property, bool) {
	for i := range properties {
		if properties[i].ID == id {
			return &properties[i], true
		}
	}
	return nil, false
}

// =========================================================
// Part 5: Final Task - Main Menu Integration
// =========================================================
func main() {
	properties := seedData()
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println()
	fmt.Println("  ██████╗ ███████╗ █████╗ ██╗         ███████╗███████╗████████╗ █████╗ ████████╗███████╗")
	fmt.Println("  ██╔══██╗██╔════╝██╔══██╗██║         ██╔════╝██╔════╝╚══██╔══╝██╔══██╗╚══██╔══╝██╔════╝")
	fmt.Println("  ██████╔╝█████╗  ███████║██║         █████╗  ███████╗   ██║   ███████║   ██║   █████╗  ")
	fmt.Println("  ██╔══██╗██╔══╝  ██╔══██║██║         ██╔══╝  ╚════██║   ██║   ██╔══██║   ██║   ██╔══╝  ")
	fmt.Println("  ██║  ██║███████╗██║  ██║███████╗    ███████╗███████║   ██║   ██║  ██║   ██║   ███████╗")
	fmt.Println("  ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚══════╝    ╚══════╝╚══════╝   ╚═╝   ╚═╝  ╚═╝   ╚═╝   ╚══════╝")
	fmt.Println("                          🏠 Hệ Thống Phân Tích Bất Động Sản v1.0")
	fmt.Println()

	for {
		fmt.Println("  ╔══════════════════════════════════════════════════════════╗")
		fmt.Println("  ║                      MENU CHÍNH                         ║")
		fmt.Println("  ╠══════════════════════════════════════════════════════════╣")
		fmt.Println("  ║  1. 📋 Hiển thị tất cả bất động sản                     ║")
		fmt.Println("  ║  2. 📊 Phân tích theo Quận/Huyện                        ║")
		fmt.Println("  ║  3. 🔍 Tìm kiếm thông minh (Smart Recommend)           ║")
		fmt.Println("  ║  4. 🏦 Tính khoản vay (Loan Calculator)                 ║")
		fmt.Println("  ║  5. 💼 Tối ưu danh mục đầu tư (Portfolio Optimizer)     ║")
		fmt.Println("  ║  6. ⭐ Xếp hạng đầu tư (Investment Grade)              ║")
		fmt.Println("  ║  0. 🚪 Thoát                                           ║")
		fmt.Println("  ╚══════════════════════════════════════════════════════════╝")

		choice := readInt(scanner, "  👉 Chọn chức năng: ")

		switch choice {
		// -----------------------------------------------------------------
		// 1. Display all properties (Task 1.1 + 1.2)
		// -----------------------------------------------------------------
		case 1:
			displayAll(properties)

		// -----------------------------------------------------------------
		// 2. District Analysis (Task 2.2)
		// -----------------------------------------------------------------
		case 2:
			stats := AnalyzeByDistrict(properties)
			displayDistrictStats(stats)

		// -----------------------------------------------------------------
		// 3. Smart Recommend (Task 2.1 / 4.1 mở rộng)
		// -----------------------------------------------------------------
		case 3:
			fmt.Println("\n  --- TÌM KIẾM THÔNG MINH ---")
			budget := readFloat(scanner, "  Ngân sách tối đa (VND, vd: 6000000000): ")
			minArea := readFloat(scanner, "  Diện tích tối thiểu (m², vd: 60): ")
			district := readString(scanner, "  Quận ưa thích (Enter để bỏ qua): ")

			results := SmartRecommend(properties, budget, minArea, district)
			displayRecommendations(results)

		// -----------------------------------------------------------------
		// 4. Loan Calculator (Task 3.2)
		// -----------------------------------------------------------------
		case 4:
			fmt.Println("\n  --- TÍNH KHOẢN VAY ---")
			displayAll(properties)

			id := readInt(scanner, "  Nhập ID bất động sản: ")
			prop, found := findPropertyByID(properties, id)
			if !found {
				fmt.Printf("  ❌ Không tìm thấy BĐS với ID = %d\n\n", id)
				continue
			}

			downPct := readFloat(scanner, "  Tỷ lệ trả trước (vd: 0.3 = 30%%): ")
			rate := readFloat(scanner, "  Lãi suất/năm (vd: 0.08 = 8%%): ")
			years := readInt(scanner, "  Thời hạn vay (năm): ")

			loan := prop.CalculateLoan(downPct, rate, years)
			displayLoanInfo(loan)

		// -----------------------------------------------------------------
		// 5. Portfolio Optimizer (Task 4.2)
		// -----------------------------------------------------------------
		case 5:
			fmt.Println("\n  --- TỐI ƯU DANH MỤC ĐẦU TƯ ---")
			budget := readFloat(scanner, "  Tổng ngân sách (VND, vd: 10000000000): ")
			yield := readFloat(scanner, "  Tỷ suất thuê/năm (vd: 0.05 = 5%%): ")

			portfolio := OptimizePortfolio(properties, budget, yield)
			displayPortfolio(portfolio, budget, yield)

		// -----------------------------------------------------------------
		// 6. Investment Grade (Task 3.1)
		// -----------------------------------------------------------------
		case 6:
			displayInvestmentGrades(properties)

		// -----------------------------------------------------------------
		// 0. Exit
		// -----------------------------------------------------------------
		case 0:
			fmt.Print("\n  👋 Tạm biệt! Chúc bạn đầu tư thành công!\n\n")
			return

		default:
			fmt.Print("\n  ❌ Lựa chọn không hợp lệ, vui lòng thử lại.\n\n")
		}
	}
}
