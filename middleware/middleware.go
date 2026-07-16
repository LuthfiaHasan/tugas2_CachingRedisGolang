package middleware

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger adalah middleware untuk mencatat setiap HTTP request yang masuk.
// Output: [METHOD] /path | STATUS | LATENCY | CLIENT_IP
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Proses request
		c.Next()

		// Hitung latency
		latency := time.Since(start)
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method

		if raw != "" {
			path = path + "?" + raw
		}

		// Warnai status code
		statusColor := statusColorCode(statusCode)
		methodColor := methodColorCode(method)
		resetColor := "\033[0m"

		log.Printf("%s%-7s%s %s%-3d%s | %13v | %15s | %s\n",
			methodColor, method, resetColor,
			statusColor, statusCode, resetColor,
			latency,
			clientIP,
			path,
		)
	}
}

// CORS adalah middleware untuk mengizinkan Cross-Origin Resource Sharing.
// Berguna saat frontend (misal React) dijalankan di domain/port berbeda.
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, Authorization, Cache-Control")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		// Handle preflight request
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// ResponseTime menambahkan header X-Response-Time ke setiap response.
// Berguna untuk monitoring performa API.
func ResponseTime() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		c.Writer.Header().Set("X-Response-Time", fmt.Sprintf("%v", latency))
	}
}

// CacheControl menambahkan header Cache-Control ke response.
// Untuk API, defaultnya kita matikan caching di browser.
func CacheControl() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		c.Writer.Header().Set("Pragma", "no-cache")
		c.Writer.Header().Set("Expires", "0")
		c.Next()
	}
}

// ---- Helper functions untuk pewarnaan terminal ----

func statusColorCode(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "\033[32m" // Hijau
	case code >= 300 && code < 400:
		return "\033[36m" // Cyan
	case code >= 400 && code < 500:
		return "\033[33m" // Kuning
	default:
		return "\033[31m" // Merah
	}
}

func methodColorCode(method string) string {
	switch method {
	case "GET":
		return "\033[34m" // Biru
	case "POST":
		return "\033[32m" // Hijau
	case "PUT":
		return "\033[33m" // Kuning
	case "DELETE":
		return "\033[31m" // Merah
	default:
		return "\033[37m" // Putih
	}
}
