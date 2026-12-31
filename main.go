package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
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

// yearOf finds a four-digit year in a date string; 0 means unknown.
func yearOf(date string) int {
	y, _ := strconv.Atoi(yearRe.FindString(date))
	return y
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

type YearStats struct {
	books, pages      int
	genres, languages map[string]int

	fasts                  int
	fastHours, longestFast float64
	firstWeight            float64
	lastWeight             float64

	workouts     map[string]int
	bestWorkouts map[string]float64

	walks                   int
	km, walkHours, calories float64

	quotes, onPaper int

	income, expenses float64

	foodDays              map[string]bool
	kcal, protein         float64
	carbs, fat            float64
	unknownFoodLogEntries int
}

type Stats map[int]*YearStats

func (s Stats) year(y int) *YearStats {
	if s[y] == nil {
		s[y] = &YearStats{
			genres:       map[string]int{},
			languages:    map[string]int{},
			workouts:     map[string]int{},
			bestWorkouts: map[string]float64{},
			foodDays:     map[string]bool{},
		}
	}
	return s[y]
}

func (s Stats) addBooks(books []Book) {
	for _, b := range books {
		y := s.year(yearOf(b.Date))
		y.books++
		y.pages += int(number(b.Pages))
		if b.Genre != "" {
			y.genres[b.Genre]++
		}
		if b.Language != "" {
			y.languages[b.Language]++
		}
	}
}

func (s Stats) addFasts(fasts []Fast) {
	for _, f := range fasts {
		y := s.year(yearOf(f.START))
		h := hours(f.DURATION, time.Hour)
		y.fasts++
		y.fastHours += h
		y.longestFast = max(y.longestFast, h)
		if w := number(f.WEIGHT); w > 0 {
			if y.firstWeight == 0 {
				y.firstWeight = w
			}
			y.lastWeight = w
		}
	}
}

func (s Stats) addTraining(items []TrainingItem) {
	for _, t := range items {
		year := t.Date.Year()
		if t.Date.IsZero() {
			year = 0
		}
		y := s.year(year)
		if y.workouts[t.Name] == 0 || t.Value > y.bestWorkouts[t.Name] {
			y.bestWorkouts[t.Name] = t.Value
		}
		y.workouts[t.Name]++
	}
}

func (s Stats) addWalks(walks []Walk) {
	for _, w := range walks {
		y := s.year(yearOf(w.Date))
		y.walks++
		y.km += number(w.Distance)
		y.walkHours += hours(w.Duration, time.Minute)
		y.calories += number(w.Calories)
	}
}

func (s Stats) addQuotes(quotes []Quote) {
	for _, q := range quotes {
		y := s.year(yearOf(q.DATE))
		y.quotes++
		if q.WRITTEN_ON_PAPER {
			y.onPaper++
		}
	}
}

func (s Stats) addFinance(items []FinanceItem) {
	for _, f := range items {
		y := s.year(yearOf(f.DATE))
		if f.VALUE >= 0 {
			y.income += f.VALUE
		} else {
			y.expenses -= f.VALUE
		}
	}
}

// addFood assumes the nutrition values in Food are per 100 g.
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
		factor := l.Grams / 100
		y.foodDays[l.Time.Format(time.DateOnly)] = true
		y.kcal += f.Kcal * factor
		y.protein += f.Protein * factor
		y.carbs += f.Carbs * factor
		y.fat += f.Fat * factor
	}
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

// top returns the most common key; ties go to the alphabetically first.
func top(m map[string]int) string {
	best := "-"
	for _, k := range sortedKeys(m) {
		if m[k] > m[best] {
			best = k
		}
	}
	return best
}

func row(label, format string, args ...any) {
	fmt.Printf("  %-10s "+format+"\n", append([]any{label}, args...)...)
}

func (s Stats) Print() {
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
		fmt.Printf("\n══════════ %s ══════════\n", title)

		if y.books > 0 {
			row("Books", "%d read, %d pages", y.books, y.pages)
			row("", "top genre: %s, top language: %s", top(y.genres), top(y.languages))
		}
		if y.fasts > 0 {
			row("Fasting", "%d fasts, %.1f h total", y.fasts, y.fastHours)
			row("", "average %.1f h, longest %.1f h", y.fastHours/float64(y.fasts), y.longestFast)
		}
		if y.lastWeight > 0 {
			row("Weight", "%.1f → %.1f (%+.1f)", y.firstWeight, y.lastWeight, y.lastWeight-y.firstWeight)
		}
		for i, name := range sortedKeys(y.workouts) {
			label := ""
			if i == 0 {
				label = "Training"
			}
			row(label, "%s: %d times, best %g", name, y.workouts[name], y.bestWorkouts[name])
		}
		if y.walks > 0 {
			row("Walking", "%d walks, %.1f km, %.1f h, %.0f kcal", y.walks, y.km, y.walkHours, y.calories)
		}
		if y.quotes > 0 {
			row("Quotes", "%d saved, %d written on paper", y.quotes, y.onPaper)
		}
		if y.income > 0 || y.expenses > 0 {
			row("Finance", "in %.2f, out %.2f, net %+.2f", y.income, y.expenses, y.income-y.expenses)
		}
		if days := float64(len(y.foodDays)); days > 0 {
			row("Food", "%.0f days logged, %.0f kcal per day", days, y.kcal/days)
			row("", "per day: protein %.0f g, carbs %.0f g, fat %.0f g", y.protein/days, y.carbs/days, y.fat/days)
		}
		if y.unknownFoodLogEntries > 0 {
			row("", "%d log entries with unknown food, skipped", y.unknownFoodLogEntries)
		}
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
		{"DATABASES/FOOD/foods.json", &logs},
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
	stats.addFinance(finance.Finance)
	stats.addFood(foods, logs)
	stats.Print()
}