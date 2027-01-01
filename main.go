package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

/* books */
type Book struct {
	Id        int    `json:"id"`
	Name      string `json:"book"`
	Author    string `json:"author"`
	Pages     string `json:"pages"`
	ReadCount string `json:"readcount"`
	Genre     string `json:"genre"`
	Language  string `json:"language"`
	Opinion   string `json:"opinion"`
	Date      string `json:"date"`
}

type Books struct {
	Books []Book `json:"books"`
}

/* fasting */
type Fast struct {
	ID       int    `json:"id"`
	START    string `json:"start"`
	END      string `json:"end"`
	DURATION string `json:"duration"`
	WEIGHT   string `json:"weight"`
}

type Fastings struct {
	FASTINGS []Fast `json:"fastings"`
}

/* training */
type TrainingItem struct {
	Name  string    `json:"name"`
	Value float64   `json:"value"`
	Date  time.Time `json:"date"`
}

type Training struct {
	Training []TrainingItem `json:"training"`
}

/* walking */
type Walk struct {
	Id       int    `json:"id"` // keep as int
	Distance string `json:"distance"`
	Duration string `json:"duration"`
	Calories string `json:"calories"`
	Date     string `json:"date"`
}

type Walks struct {
	Walks []Walk `json:"walks"`
}

/* quotes */
type Quote struct {
	ID               int    `json:"id"`
	QUOTE            string `json:"quote"`
	AUTHOR           string `json:"author"`
	LANGUAGE         string `json:"language"`
	DATE             string `json:"date"`
	WRITTEN_ON_PAPER bool   `json:"written_on_paper"`
}

type Quotes struct {
	QUOTES []Quote `json:"quotes"` // Slice containing multiple Quote instances.
}

/* finance */
type FinanceItem struct {
	DATE    string  `json:"date"`
	TIME    string  `json:"time"`
	COMMENT string  `json:"comment"`
	VALUE   float64 `json:"value"`
}

type Finance struct {
	Finance []FinanceItem `json:"finance"`
}

/* food */
type Food struct {
	Name    string
	Kcal    float64
	Protein float64
	Carbs   float64
	Fat     float64
	Fiber   float64
	Sugar   float64
	Salt    float64
}

type Log struct {
	Time  time.Time `json:"time"`
	Food  string    `json:"food"`
	Grams float64   `json:"grams"`
}

/* loading */

func Load(source string, target any) error {
	byteValue, err := os.ReadFile(source)

	// No file yet: leave target as it is
	if errors.Is(err, os.ErrNotExist) {
		notice("No data file found at " + source + ", starting empty")
		return nil
	}
	if err != nil {
		return fmt.Errorf("error reading file %s: %w", source, err)
	}

	if err := json.Unmarshal(byteValue, target); err != nil {
		return fmt.Errorf("error parsing JSON from file %s: %w", source, err)
	}

	return nil
}

func notice(msg string) {
	fmt.Println(msg) // replace with your own if you already have one
}

/* parsing helpers */

var (
	yearRe   = regexp.MustCompile(`(19|20)\d\d`)
	numberRe = regexp.MustCompile(`-?\d+([.,]\d+)?`)
)

// yearOf finds the year in a date string; 0 means unknown.
func yearOf(date string) int {
	if year, _, ok := monthOf(date); ok {
		return year
	}
	// no full date, look for a four-digit year
	y, _ := strconv.Atoi(yearRe.FindString(date))
	return y
}

var (
	ymdRe = regexp.MustCompile(`((?:19|20)\d\d)[-./](\d{1,2})[-./]\d{1,2}`)
	dmyRe = regexp.MustCompile(`\d{1,2}[-./](\d{1,2})[-./](\d{4}|\d{2})\b`)
)

// monthOf reads year and month from "2027-01-31", "31.01.2027" or "31.01.27" style dates.
func monthOf(date string) (year, month int, ok bool) {
	var y, m string
	if p := ymdRe.FindStringSubmatch(date); p != nil {
		y, m = p[1], p[2]
	} else if p := dmyRe.FindStringSubmatch(date); p != nil {
		m, y = p[1], p[2]
	} else {
		return 0, 0, false
	}
	year, _ = strconv.Atoi(y)
	if len(y) == 2 {
		year += 2000
	}
	month, _ = strconv.Atoi(m)
	return year, month, month >= 1 && month <= 12
}

// number reads the first number in a string, so "5,2 km" gives 5.2.
func number(s string) float64 {
	n, _ := strconv.ParseFloat(strings.Replace(numberRe.FindString(s), ",", ".", 1), 64)
	return n
}

// hours understands "16:30", "16h30m" and plain numbers.
// plain says how long one unit of a plain number is.
func hours(s string, plain time.Duration) float64 {
	s = strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	if parts := strings.Split(s, ":"); len(parts) > 1 {
		h := number(parts[0]) + number(parts[1])/60
		if len(parts) > 2 {
			h += number(parts[2]) / 3600
		}
		return h
	}
	if d, err := time.ParseDuration(s); err == nil {
		return d.Hours()
	}
	return number(s) * plain.Hours()
}

/* statistics */

const kcalLimit = 2200

type YearStats struct {
	books, pages int

	fasts     int
	fastHours float64

	exercises map[string]float64 // exercise name -> total of all values

	walks int
	km    float64

	quotes int

	dayKcal               map[string]float64 // date -> kcal eaten that day
	unknownFoodLogEntries int
}

type Stats map[int]*YearStats

func (s Stats) year(y int) *YearStats {
	if s[y] == nil {
		s[y] = &YearStats{
			exercises: map[string]float64{},
			dayKcal:   map[string]float64{},
		}
	}
	return s[y]
}

func (s Stats) addBooks(books []Book) {
	for _, b := range books {
		y := s.year(yearOf(b.Date))
		y.books++
		y.pages += int(number(b.Pages))
	}
}

func (s Stats) addFasts(fasts []Fast) {
	for _, f := range fasts {
		y := s.year(yearOf(f.START))
		y.fasts++
		// a plain number such as "3" means days
		y.fastHours += hours(f.DURATION, 24*time.Hour)
	}
}

func (s Stats) addTraining(items []TrainingItem) {
	for _, t := range items {
		year := t.Date.Year()
		if t.Date.IsZero() {
			year = 0
		}
		// "Pushups" and "pushups " are the same exercise
		name := strings.ToLower(strings.TrimSpace(t.Name))
		s.year(year).exercises[name] += t.Value
	}
}

func (s Stats) addWalks(walks []Walk) {
	for _, w := range walks {
		y := s.year(yearOf(w.Date))
		y.walks++
		y.km += number(w.Distance)
	}
}

func (s Stats) addQuotes(quotes []Quote) {
	for _, q := range quotes {
		s.year(yearOf(q.DATE)).quotes++
	}
}

// addFood assumes the Kcal value in Food is per 100 g.
func (s Stats) addFood(foods []Food, logs []Log) {
	byName := map[string]Food{}
	for _, f := range foods {
		byName[strings.ToLower(f.Name)] = f
	}
	for _, l := range logs {
		year := l.Time.Year()
		if l.Time.IsZero() {
			year = 0
		}
		y := s.year(year)
		f, ok := byName[strings.ToLower(l.Food)]
		if !ok {
			y.unknownFoodLogEntries++
			continue
		}
		y.dayKcal[l.Time.Format(time.DateOnly)] += f.Kcal * l.Grams / 100
	}
}

// monthBalance adds up all finance values dated in the same month as now.
// skipped counts entries whose date could not be read.
func monthBalance(items []FinanceItem, now time.Time) (balance float64, skipped int) {
	for _, f := range items {
		year, month, ok := monthOf(f.DATE)
		if !ok {
			skipped++
			continue
		}
		if year == now.Year() && month == int(now.Month()) {
			balance += f.VALUE
		}
	}
	return balance, skipped
}

/* printing */

func sortedKeys[K interface{ ~int | ~string }, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// amount prints a number without needless decimals: 150, 2.5
func amount(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// printTable draws a two-column table that is as wide as its content.
func printTable(title string, rows [][2]string) {
	left, right := 0, 0
	for _, r := range rows {
		left = max(left, utf8.RuneCountInString(r[0]))
		right = max(right, utf8.RuneCountInString(r[1]))
	}
	// widen the value column if the title is longer than the table
	right = max(right, utf8.RuneCountInString(title)-left-3)

	l, r := strings.Repeat("─", left+2), strings.Repeat("─", right+2)
	fmt.Printf("\n┌%s─%s┐\n", l, r)
	fmt.Printf("│ %-*s │\n", left+right+3, title)
	fmt.Printf("├%s┬%s┤\n", l, r)
	for _, row := range rows {
		fmt.Printf("│ %-*s │ %*s │\n", left, row[0], right, row[1])
	}
	fmt.Printf("└%s┴%s┘\n", l, r)
}

func (s Stats) Print(foodCount int) {
	if len(s) == 0 {
		fmt.Println("No data yet.")
		return
	}
	for _, year := range sortedKeys(s) {
		y := s[year]
		title := strconv.Itoa(year)
		if year == 0 {
			title = "Unknown year"
		}

		under, over := 0, 0
		for _, kcal := range y.dayKcal {
			if math.Round(kcal) <= kcalLimit {
				under++
			} else {
				over++
			}
		}

		rows := [][2]string{
			{"Books read", strconv.Itoa(y.books)},
			{"Pages read", strconv.Itoa(y.pages)},
			{"Fasts", strconv.Itoa(y.fasts)},
			{"Days fasted", amount(y.fastHours / 24)},
		}
		for _, name := range sortedKeys(y.exercises) {
			rows = append(rows, [2]string{"Total " + name, amount(y.exercises[name])})
		}
		rows = append(rows, [][2]string{
			{"Walks", strconv.Itoa(y.walks)},
			{"Km walked", fmt.Sprintf("%.1f", y.km)},
			{"Quotes written", strconv.Itoa(y.quotes)},
			{"Foods in database (all years)", strconv.Itoa(foodCount)},
			{fmt.Sprintf("Days at %d kcal or under", kcalLimit), strconv.Itoa(under)},
			{fmt.Sprintf("Days over %d kcal", kcalLimit), strconv.Itoa(over)},
		}...)
		if y.unknownFoodLogEntries > 0 {
			rows = append(rows, [2]string{"Log entries with unknown food", strconv.Itoa(y.unknownFoodLogEntries)})
		}

		printTable(title, rows)
	}
}

func main() {
	var (
		books    Books
		fastings Fastings
		training Training
		walks    Walks
		quotes   Quotes
		finance  Finance
		foods    []Food
		logs     []Log
	)

	// Change these to your real file names.
	files := []struct {
		path   string
		target any
	}{
		{"DATABASES/BOOKS/books.json", &books},
		{"DATABASES/FASTING/fasting.json", &fastings},
		{"DATABASES/TRAINING/training.json", &training},
		{"DATABASES/WALKINGS/walkings.json", &walks},
		{"DATABASES/QUOTES/quotes.json", &quotes},
		{"DATABASES/FINANCE/finance.json", &finance},
		{"DATABASES/FOOD/foods.json", &foods},
		{"DATABASES/FOOD/logs.json", &logs},
	}

	for _, f := range files {
		if err := Load(f.path, f.target); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	stats := Stats{}
	stats.addBooks(books.Books)
	stats.addFasts(fastings.FASTINGS)
	stats.addTraining(training.Training)
	stats.addWalks(walks.Walks)
	stats.addQuotes(quotes.QUOTES)
	stats.addFood(foods, logs)
	stats.Print(len(foods))

	now := time.Now()
	balance, skipped := monthBalance(finance.Finance, now)
	if skipped > 0 {
		fmt.Printf("\n%d finance entries have an unreadable date and were skipped\n", skipped)
	}
	fmt.Printf("\nMoney balance for %s %d: %+.2f\n", now.Month(), now.Year(), balance)
}