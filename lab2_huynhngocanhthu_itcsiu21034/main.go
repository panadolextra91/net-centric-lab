package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"sync"
	"time"
)

// ---- Task 1.1 ----
func counter(name string, max int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= max; i++ {
		fmt.Printf("Counter %s: %d\n", name, i)
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Printf("Counter %s finished!\n", name)
}

func runTask11ThreeCounters() {
	fmt.Println("\n=== Task 1.1: Three Counters ===")
	var wg sync.WaitGroup

	wg.Add(3)
	go counter("A", 3, &wg)
	go counter("B", 4, &wg)
	go counter("C", 5, &wg)

	wg.Wait()
	fmt.Println("All done!")
}

// ---- Task 1.2 ----
func fetchWebsite(name string, delayMs int, result chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Fetching %s...\n", name)
	time.Sleep(time.Duration(delayMs) * time.Millisecond)
	result <- fmt.Sprintf("✓ Got data from %s", name)
}

func runTask12WebsiteFetcher() {
	fmt.Println("\n=== Task 1.2: Website Fetcher ===")
	start := time.Now()

	type site struct {
		name    string
		delayMs int
	}
	sites := []site{
		{name: "Google.com", delayMs: 200},
		{name: "Facebook.com", delayMs: 400},
		{name: "Amazon.com", delayMs: 300},
		{name: "Twitter.com", delayMs: 150},
	}

	results := make(chan string, len(sites))
	var wg sync.WaitGroup
	wg.Add(len(sites))

	for _, s := range sites {
		go fetchWebsite(s.name, s.delayMs, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for msg := range results {
		fmt.Println(msg)
	}

	fmt.Printf("Completed in: %s\n", time.Since(start).Round(time.Millisecond))
}

// ---- Task 2.1 ----
func calculateSum(numbers []int, result chan<- int) {
	sum := 0
	for _, n := range numbers {
		sum += n
		time.Sleep(100 * time.Millisecond)
	}
	result <- sum
}

func calculateAverage(numbers []int, result chan<- float64) {
	sum := 0
	for _, n := range numbers {
		sum += n
		time.Sleep(100 * time.Millisecond)
	}
	result <- float64(sum) / float64(len(numbers))
}

func runTask21CalculatorChannels() {
	fmt.Println("\n=== Task 2.1: Concurrent Calculator ===")
	numbers := []int{10, 20, 30, 40, 50}
	fmt.Printf("Numbers: %v\n", numbers)

	sumCh := make(chan int)
	avgCh := make(chan float64)
	start := time.Now()

	go calculateSum(numbers, sumCh)
	go calculateAverage(numbers, avgCh)

	sum := <-sumCh
	avg := <-avgCh

	fmt.Printf("Sum: %d\n", sum)
	fmt.Printf("Average: %.1f\n", avg)
	fmt.Printf("Time: %s\n", time.Since(start).Round(time.Millisecond))
}

// ---- Task 2.2 ----
func sender(name string, messages chan<- string, count int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= count; i++ {
		messages <- fmt.Sprintf("Message %d from %s", i, name)
		time.Sleep(150 * time.Millisecond)
	}
}

func runTask22MessageQueue() {
	fmt.Println("\n=== Task 2.2: Message Queue ===")
	messages := make(chan string, 10)

	type producer struct {
		name  string
		count int
	}
	producers := []producer{
		{name: "Alice", count: 3},
		{name: "Bob", count: 2},
		{name: "Charlie", count: 4},
	}

	var wg sync.WaitGroup
	for _, p := range producers {
		wg.Add(1)
		go sender(p.name, messages, p.count, &wg)
	}

	go func() {
		wg.Wait()
		close(messages)
	}()

	for msg := range messages {
		fmt.Println(msg)
	}

	fmt.Println("All messages received!")
}

// ---- Task 3.1 ----
func downloadFile(filename string, sizeMB int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Downloading %s (%dMB)...\n", filename, sizeMB)
	time.Sleep(time.Duration(sizeMB*100) * time.Millisecond)
	fmt.Printf("✓ %s complete!\n", filename)
}

func runTask31FileDownloader() {
	fmt.Println("\n=== Task 3.1: File Downloader ===")
	start := time.Now()

	files := map[string]int{
		"video.mp4":   8,
		"song.mp3":    4,
		"photo.jpg":   2,
		"doc.pdf":     5,
		"archive.zip": 6,
	}

	var wg sync.WaitGroup
	for filename, size := range files {
		wg.Add(1)
		go downloadFile(filename, size, &wg)
	}

	wg.Wait()
	fmt.Printf("\n✓ All downloads complete! (%s)\n", time.Since(start).Round(time.Millisecond))
}

// ---- Task 3.2 ----
func findEvens(numbers []int, result chan<- []int, wg *sync.WaitGroup) {
	defer wg.Done()
	var evens []int
	for _, num := range numbers {
		if num%2 == 0 {
			evens = append(evens, num)
		}
		time.Sleep(50 * time.Millisecond)
	}
	result <- evens
}

func findOdds(numbers []int, result chan<- []int, wg *sync.WaitGroup) {
	defer wg.Done()
	var odds []int
	for _, num := range numbers {
		if num%2 != 0 {
			odds = append(odds, num)
		}
		time.Sleep(50 * time.Millisecond)
	}
	result <- odds
}

func findSquares(numbers []int, result chan<- []int, wg *sync.WaitGroup) {
	defer wg.Done()
	squares := make([]int, 0, len(numbers))
	for _, num := range numbers {
		squares = append(squares, num*num)
		time.Sleep(50 * time.Millisecond)
	}
	result <- squares
}

func runTask32NumberProcessor() {
	fmt.Println("\n=== Task 3.2: Number Processor ===")
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Printf("Numbers: %v\n", numbers)

	evenCh := make(chan []int, 1)
	oddCh := make(chan []int, 1)
	squareCh := make(chan []int, 1)

	start := time.Now()
	var wg sync.WaitGroup
	wg.Add(3)

	go findEvens(numbers, evenCh, &wg)
	go findOdds(numbers, oddCh, &wg)
	go findSquares(numbers, squareCh, &wg)

	go func() {
		wg.Wait()
		close(evenCh)
		close(oddCh)
		close(squareCh)
	}()

	evens := <-evenCh
	odds := <-oddCh
	squares := <-squareCh

	fmt.Printf("Evens: %v\n", evens)
	fmt.Printf("Odds: %v\n", odds)
	fmt.Printf("Squares: %v\n", squares)
	fmt.Printf("Time: %s\n", time.Since(start).Round(time.Millisecond))
}

// ---- Task 4.1 ----
func searchEngineA(query string, ch chan<- string) {
	time.Sleep(300 * time.Millisecond)
	ch <- fmt.Sprintf("Results from Engine A for '%s'", query)
}

func searchEngineB(query string, ch chan<- string) {
	time.Sleep(200 * time.Millisecond)
	ch <- fmt.Sprintf("Results from Engine B for '%s'", query)
}

func runTask41SearchRace() {
	fmt.Println("\n=== Task 4.1: Search Race ===")
	query := "golang concurrency"

	chA := make(chan string, 1)
	chB := make(chan string, 1)
	start := time.Now()

	go searchEngineA(query, chA)
	go searchEngineB(query, chB)

	select {
	case result := <-chA:
		fmt.Printf("Engine A won! (%s)\n", time.Since(start).Round(time.Millisecond))
		fmt.Println(result)
	case result := <-chB:
		fmt.Printf("Engine B won! (%s)\n", time.Since(start).Round(time.Millisecond))
		fmt.Println(result)
	case <-time.After(1 * time.Second):
		fmt.Println("Search timeout")
	}
}

// ---- Task 5.1 + 5.2 ----
type Student struct {
	ID           int
	StudyHours   int
	ArrivalDelay time.Duration
}

type LibraryStats struct {
	TotalStudents    int
	TotalWaitTime    time.Duration
	PeakOccupancy    int
	PeakHour         int
	CurrentOccupancy int
	TotalStudentHour int
	HourlyEntries    map[int]int
	mu               sync.Mutex
}

func NewLibraryStats() *LibraryStats {
	return &LibraryStats{HourlyEntries: make(map[int]int)}
}

func (stats *LibraryStats) RecordEntry(wait time.Duration, simHour int) {
	stats.mu.Lock()
	defer stats.mu.Unlock()

	stats.TotalStudents++
	stats.TotalWaitTime += wait
	stats.CurrentOccupancy++
	stats.HourlyEntries[simHour]++

	if stats.CurrentOccupancy > stats.PeakOccupancy {
		stats.PeakOccupancy = stats.CurrentOccupancy
		stats.PeakHour = simHour
	}
}

func (stats *LibraryStats) RecordExit() {
	stats.mu.Lock()
	defer stats.mu.Unlock()
	if stats.CurrentOccupancy > 0 {
		stats.CurrentOccupancy--
	}
}

func (stats *LibraryStats) RecordStudy(hours int) {
	stats.mu.Lock()
	defer stats.mu.Unlock()
	stats.TotalStudentHour += hours
}

func (stats *LibraryStats) Snapshot() (totalStudents int, totalWait time.Duration, peak int, peakHour int, totalStudy int, entries map[int]int) {
	stats.mu.Lock()
	defer stats.mu.Unlock()

	copyEntries := make(map[int]int, len(stats.HourlyEntries))
	for h, c := range stats.HourlyEntries {
		copyEntries[h] = c
	}

	return stats.TotalStudents, stats.TotalWaitTime, stats.PeakOccupancy, stats.PeakHour, stats.TotalStudentHour, copyEntries
}

func studentRoutine(s Student, dayStart time.Time, library chan bool, wg *sync.WaitGroup, stats *LibraryStats, verbose bool) {
	defer wg.Done()

	time.Sleep(s.ArrivalDelay)
	arrival := time.Now()

	select {
	case library <- true:
		waitTime := time.Since(arrival)
		simHour := int(time.Since(dayStart).Seconds()) + 1
		stats.RecordEntry(waitTime, simHour)
		stats.RecordStudy(s.StudyHours)
		if verbose {
			fmt.Printf("Student %d entered library, will study for %d hours (waited %.1fh)\n", s.ID, s.StudyHours, waitTime.Seconds())
		}
	}

	time.Sleep(time.Duration(s.StudyHours) * time.Second)
	<-library
	stats.RecordExit()
	if verbose {
		fmt.Printf("Student %d left library after %d hours\n", s.ID, s.StudyHours)
	}
}

func runTask51LibrarySimulation(seed int64, verbose bool) {
	fmt.Println("\n=== Task 5.1 + 5.2: Library Simulation ===")
	fmt.Println("Library capacity: 30 students")
	fmt.Println("Total students today: 100")
	fmt.Println("Simulation: 1 second = 1 hour")

	const capacity = 30
	const totalStudents = 100

	rng := rand.New(rand.NewSource(seed))
	students := make([]Student, totalStudents)
	for i := 0; i < totalStudents; i++ {
		students[i] = Student{
			ID:           i + 1,
			StudyHours:   rng.Intn(4) + 1,
			ArrivalDelay: time.Duration(rng.Intn(3000)) * time.Millisecond,
		}
	}

	library := make(chan bool, capacity)
	stats := NewLibraryStats()
	start := time.Now()

	var wg sync.WaitGroup
	for _, s := range students {
		wg.Add(1)
		go studentRoutine(s, start, library, &wg, stats, verbose)
	}
	wg.Wait()

	totalDuration := time.Since(start)
	total, totalWait, peak, peakHour, totalStudy, entries := stats.Snapshot()
	avgWait := totalWait.Seconds() / float64(total)
	avgStudy := float64(totalStudy) / float64(total)

	quietHour := 0
	quietCount := int(^uint(0) >> 1)
	hours := make([]int, 0, len(entries))
	for h := range entries {
		hours = append(hours, h)
	}
	sort.Ints(hours)
	for _, h := range hours {
		if entries[h] < quietCount {
			quietCount = entries[h]
			quietHour = h
		}
	}

	fmt.Println("\n=== Simulation Complete ===")
	fmt.Printf("Total students served: %d\n", total)
	fmt.Printf("Library was open for: %d hours\n", int(totalDuration.Seconds()+0.5))
	fmt.Printf("Average wait time: %.2f hours\n", avgWait)
	fmt.Printf("Peak occupancy: %d students (occurred at hour %d)\n", peak, peakHour)
	if quietHour > 0 {
		fmt.Printf("Quietest hour: Hour %d (%d students)\n", quietHour, quietCount)
	}
	fmt.Printf("Total student-hours: %d hours\n", totalStudy)
	fmt.Printf("Average study duration: %.2f hours per student\n", avgStudy)
}

func main() {
	task := flag.String("task", "all", "Task to run: all, 1.1, 1.2, 2.1, 2.2, 3.1, 3.2, 4.1, 5.1")
	seed := flag.Int64("seed", time.Now().UnixNano(), "Random seed for task 5.1 simulation")
	verbose := flag.Bool("verbose", false, "Enable detailed per-student logs for task 5.1")
	flag.Parse()

	taskRunners := map[string]func(){
		"1.1": runTask11ThreeCounters,
		"1.2": runTask12WebsiteFetcher,
		"2.1": runTask21CalculatorChannels,
		"2.2": runTask22MessageQueue,
		"3.1": runTask31FileDownloader,
		"3.2": runTask32NumberProcessor,
		"4.1": runTask41SearchRace,
	}

	if *task == "all" {
		runTask11ThreeCounters()
		runTask12WebsiteFetcher()
		runTask21CalculatorChannels()
		runTask22MessageQueue()
		runTask31FileDownloader()
		runTask32NumberProcessor()
		runTask41SearchRace()
		runTask51LibrarySimulation(*seed, *verbose)
		return
	}

	if *task == "5.1" {
		runTask51LibrarySimulation(*seed, *verbose)
		return
	}

	run, ok := taskRunners[*task]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown task %q. Valid values: all, 1.1, 1.2, 2.1, 2.2, 3.1, 3.2, 4.1, 5.1\n", *task)
		os.Exit(1)
	}
	run()
}
