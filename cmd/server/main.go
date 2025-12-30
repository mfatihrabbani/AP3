package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"sort"
	"time"
)

// --- Models ---

type Habit struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Frequency string   `json:"frequency"` // "daily" or "weekly"
	Priority  string   `json:"priority"`  // "low", "medium", "high"
	CreatedAt string   `json:"created_at"`
	CheckIns  []string `json:"checkins"` // List of dates "YYYY-MM-DD"
}

type Store struct {
	Habits []Habit `json:"habits"`
}

// --- Globals ---

var store Store
var templates *template.Template
var dataFile = "data.json"

// --- Persistence ---

func loadData() {
	file, err := os.ReadFile(dataFile)
	if err != nil {
		// File doesn't exist, start fresh
		store = Store{Habits: []Habit{}}
		return
	}
	json.Unmarshal(file, &store)
}

func saveData() {
	file, _ := json.MarshalIndent(store, "", "  ")
	os.WriteFile(dataFile, file, 0644)
}

// --- Helper Functions ---

func generateID() string {
	return time.Now().Format("20060102150405000000")
}

func todayStr() string {
	return time.Now().Format("2006-01-02")
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func findHabitIndex(id string) int {
	for i, h := range store.Habits {
		if h.ID == id {
			return i
		}
	}
	return -1
}

// Calculate streak for a habit
func calculateStreak(habit Habit) int {
	if len(habit.CheckIns) == 0 {
		return 0
	}

	// Sort check-ins descending
	dates := make([]string, len(habit.CheckIns))
	copy(dates, habit.CheckIns)
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))

	streak := 0
	today := time.Now()

	for i, dateStr := range dates {
		d, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}

		expected := today.AddDate(0, 0, -i)
		if d.Format("2006-01-02") == expected.Format("2006-01-02") {
			streak++
		} else {
			break
		}
	}

	return streak
}

// Calculate weekly completion rate
func calculateWeeklyRate() float64 {
	if len(store.Habits) == 0 {
		return 0
	}

	today := time.Now()
	startOfWeek := today.AddDate(0, 0, -int(today.Weekday()))

	totalPossible := 0
	totalCompleted := 0

	for _, h := range store.Habits {
		// For daily habits, expect 7 days
		if h.Frequency == "daily" {
			for i := 0; i < 7; i++ {
				day := startOfWeek.AddDate(0, 0, i)
				if day.After(today) {
					break
				}
				totalPossible++
				if contains(h.CheckIns, day.Format("2006-01-02")) {
					totalCompleted++
				}
			}
		} else {
			// Weekly habit, expect 1
			totalPossible++
			for i := 0; i < 7; i++ {
				day := startOfWeek.AddDate(0, 0, i)
				if contains(h.CheckIns, day.Format("2006-01-02")) {
					totalCompleted++
					break
				}
			}
		}
	}

	if totalPossible == 0 {
		return 0
	}
	return float64(totalCompleted) / float64(totalPossible) * 100
}

// Calculate today's completion rate
func calculateTodayRate() float64 {
	if len(store.Habits) == 0 {
		return 0
	}

	today := todayStr()
	completed := 0
	for _, h := range store.Habits {
		if contains(h.CheckIns, today) {
			completed++
		}
	}
	return float64(completed) / float64(len(store.Habits)) * 100
}

// Template helper for habit view
type HabitView struct {
	Habit
	Streak          int
	IsCheckedToday  bool
	PriorityColor   string
}

func toHabitView(h Habit) HabitView {
	priorityColors := map[string]string{
		"high":   "bg-red-500",
		"medium": "bg-yellow-500",
		"low":    "bg-green-500",
	}
	return HabitView{
		Habit:          h,
		Streak:         calculateStreak(h),
		IsCheckedToday: contains(h.CheckIns, todayStr()),
		PriorityColor:  priorityColors[h.Priority],
	}
}

// --- Handlers ---

func handleIndex(w http.ResponseWriter, r *http.Request) {
	habitViews := make([]HabitView, len(store.Habits))
	for i, h := range store.Habits {
		habitViews[i] = toHabitView(h)
	}

	data := map[string]interface{}{
		"Habits":      habitViews,
		"TodayRate":   calculateTodayRate(),
		"WeeklyRate":  calculateWeeklyRate(),
		"TotalHabits": len(store.Habits),
	}
	templates.ExecuteTemplate(w, "index.html", data)
}

func handleCreateHabit(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	title := r.FormValue("title")
	frequency := r.FormValue("frequency")
	priority := r.FormValue("priority")

	if title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}
	if frequency == "" {
		frequency = "daily"
	}
	if priority == "" {
		priority = "medium"
	}

	habit := Habit{
		ID:        generateID(),
		Title:     title,
		Frequency: frequency,
		Priority:  priority,
		CreatedAt: time.Now().Format(time.RFC3339),
		CheckIns:  []string{},
	}
	store.Habits = append(store.Habits, habit)
	saveData()

	// Return the new habit item for HTMX to append
	templates.ExecuteTemplate(w, "habit_item", toHabitView(habit))
}

func handleDeleteHabit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idx := findHabitIndex(id)
	if idx == -1 {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	store.Habits = append(store.Habits[:idx], store.Habits[idx+1:]...)
	saveData()

	// Return empty string to remove element via hx-swap
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(""))
}

func handleCheckHabit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idx := findHabitIndex(id)
	if idx == -1 {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	today := todayStr()
	habit := &store.Habits[idx]

	if contains(habit.CheckIns, today) {
		// Remove check-in (toggle off)
		newCheckIns := []string{}
		for _, d := range habit.CheckIns {
			if d != today {
				newCheckIns = append(newCheckIns, d)
			}
		}
		habit.CheckIns = newCheckIns
	} else {
		// Add check-in
		habit.CheckIns = append(habit.CheckIns, today)
	}
	saveData()

	templates.ExecuteTemplate(w, "habit_item", toHabitView(*habit))
}

func handleUpdateStats(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"TodayRate":   calculateTodayRate(),
		"WeeklyRate":  calculateWeeklyRate(),
		"TotalHabits": len(store.Habits),
	}
	templates.ExecuteTemplate(w, "stats_card", data)
}

func handleEditForm(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idx := findHabitIndex(id)
	if idx == -1 {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	templates.ExecuteTemplate(w, "habit_edit", toHabitView(store.Habits[idx]))
}

func handleUpdateHabit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idx := findHabitIndex(id)
	if idx == -1 {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	r.ParseForm()
	title := r.FormValue("title")
	frequency := r.FormValue("frequency")
	priority := r.FormValue("priority")

	if title != "" {
		store.Habits[idx].Title = title
	}
	if frequency != "" {
		store.Habits[idx].Frequency = frequency
	}
	if priority != "" {
		store.Habits[idx].Priority = priority
	}
	saveData()

	templates.ExecuteTemplate(w, "habit_item", toHabitView(store.Habits[idx]))
}

// --- Middleware ---

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}

// --- Main ---

func main() {
	// Load data
	loadData()

	// Parse templates
	templates = template.Must(template.ParseGlob("views/*.html"))

	mux := http.NewServeMux()

	// Static files
	fs := http.FileServer(http.Dir("public"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	mux.HandleFunc("GET /{$}", handleIndex)
	mux.HandleFunc("POST /habits", handleCreateHabit)
	mux.HandleFunc("DELETE /habits/{id}", handleDeleteHabit)
	mux.HandleFunc("POST /habits/{id}/delete", handleDeleteHabit)
	mux.HandleFunc("POST /habits/{id}/check", handleCheckHabit)
	mux.HandleFunc("GET /habits/{id}/edit", handleEditForm)
	mux.HandleFunc("POST /habits/{id}/update", handleUpdateHabit)
	mux.HandleFunc("GET /stats", handleUpdateStats)

	handler := loggingMiddleware(mux)

	log.Println("Server starting on :8081")
	if err := http.ListenAndServe(":8081", handler); err != nil {
		log.Fatal(err)
	}
}
