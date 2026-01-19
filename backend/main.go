package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// Config
const (
	DB_CONN = "user=user password=password dbname=sentinel sslmode=disable"
	PORT    = ":8080"
)

// Monitor Struct
type MonitorResult struct {
	ID        int       `json:"id"`
	URL       string    `json:"url"`
	Status    string    `json:"status"`
	Latency   int       `json:"latency_ms"`
	CheckedAt time.Time `json:"checked_at"`
}

var db *sql.DB

func main() {
	// 1. Connect to Database
	var err error
	db, err = sql.Open("postgres", DB_CONN)
	if err != nil {
		log.Fatal("❌ Failed to connect to DB:", err)
	}
	defer db.Close()

	// 2. Start Background Monitor (Goroutine)
	go startMonitoring()

	// 3. Setup Web Server (Gin)
	r := gin.Default()

	// Enable CORS so Frontend (Port 3000) can talk to Backend (Port 8080)
	r.Use(cors.Default())

	r.GET("/api/status", getStatus)

	fmt.Println("🚀 Sentinel Backend running on localhost" + PORT)
	r.Run(PORT)
}

// Background Worker: Pings sites every 60 seconds
func startMonitoring() {
	targets := []string{"https://google.com", "https://github.com", "http://localhost:5173/"}

	for {
		fmt.Println("\n🔍 Starting Health Check...")
		for _, url := range targets {
			go checkAndSave(url) // Concurrent check
		}
		time.Sleep(20 * time.Second)
	}
}

// Logic: Ping -> Save to DB
func checkAndSave(url string) {
	start := time.Now()
	resp, err := http.Get(url)
	latency := time.Since(start).Milliseconds()

	status := "UP"
	if err != nil || resp.StatusCode != 200 {
		status = "DOWN"
	}

	// Save to Postgres
	_, dbErr := db.Exec("INSERT INTO monitors (url, status, latency_ms) VALUES ($1, $2, $3)", url, status, latency)
	if dbErr != nil {
		fmt.Println("⚠️ DB Error:", dbErr)
	} else {
		fmt.Printf("✅ %s | %s | %dms\n", url, status, latency)
	}
}

// API Endpoint: Returns the latest 10 logs
func getStatus(c *gin.Context) {
	rows, err := db.Query("SELECT id, url, status, latency_ms, checked_at FROM monitors ORDER BY checked_at DESC LIMIT 10")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var results []MonitorResult
	for rows.Next() {
		var m MonitorResult
		rows.Scan(&m.ID, &m.URL, &m.Status, &m.Latency, &m.CheckedAt)
		results = append(results, m)
	}
	c.JSON(200, results)
}
