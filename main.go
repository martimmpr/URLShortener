package main

import (
	"crypto/md5"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type URL struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Original  string    `gorm:"not null" json:"original"`
	Short     string    `gorm:"unique;not null" json:"short"`
	CreatedAt time.Time `json:"created_at"`
}

type URLService struct {
	db       *gorm.DB
	urlCache map[string]string
	mutex    sync.RWMutex
}

func NewURLService(db *gorm.DB) *URLService {
	service := &URLService{
		db:       db,
		urlCache: make(map[string]string),
	}
	service.loadCache()

	return service
}

func (s *URLService) loadCache() {
	var urls []URL
	s.db.Find(&urls)

	s.mutex.Lock()
	for _, url := range urls {
		s.urlCache[url.Short] = url.Original
	}
	s.mutex.Unlock()
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}

func isValidURL(url string) bool {
	return strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
}

func (s *URLService) generateShortCode(original string) string {
	hash := md5.Sum([]byte(original))

	return fmt.Sprintf("%x", hash)[:8]
}

func (s *URLService) CreateShortURL(original string, clientIP string) (string, error) {
	shortCode := s.generateShortCode(original)

	s.mutex.RLock()
	if _, exists := s.urlCache[shortCode]; exists {
		s.mutex.RUnlock()

		return shortCode, nil
	}
	s.mutex.RUnlock()

	url := URL{
		Original:  original,
		Short:     shortCode,
		CreatedAt: time.Now(),
	}

	if err := s.db.Create(&url).Error; err != nil {
		return "", err
	}

	s.mutex.Lock()
	s.urlCache[shortCode] = original
	s.mutex.Unlock()

	return shortCode, nil
}

func (s *URLService) GetOriginalURL(shortCode string) (string, bool) {
	s.mutex.RLock()
	original, exists := s.urlCache[shortCode]
	s.mutex.RUnlock()

	return original, exists
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables.")
	}

	ginMode := getEnv("GIN_MODE", "debug")
	gin.SetMode(ginMode)

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "urlshortener")

	baseURL := getEnv("BASE_URL", "http://localhost:8080")
	serverPort := getEnv("SERVER_PORT", "8080")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		dbHost, dbUser, dbPassword, dbName, dbPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	db.AutoMigrate(&URL{})

	urlService := NewURLService(db)

	r := gin.Default()

	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	r.POST("/api/shorten", func(c *gin.Context) {
		var request struct {
			URL string `json:"url" binding:"required"`
		}

		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "URL is required!"})
			return
		}

		if !isValidURL(request.URL) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "URL must start with http:// or https://"})
			return
		}

		clientIP := c.ClientIP()
		shortCode, err := urlService.CreateShortURL(request.URL, clientIP)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create short URL!"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"short_url":  fmt.Sprintf("%s/%s", baseURL, shortCode),
			"short_code": shortCode,
		})
	})

	r.GET("/:shortCode", func(c *gin.Context) {
		shortCode := c.Param("shortCode")
		original, exists := urlService.GetOriginalURL(shortCode)

		if !exists {
			c.HTML(http.StatusNotFound, "index.html", gin.H{"error": "URL not found!"})
			return
		}

		c.Redirect(http.StatusMovedPermanently, original)
	})

	log.Printf("Server starting on :%s", serverPort)
	r.Run(":" + serverPort)
}
