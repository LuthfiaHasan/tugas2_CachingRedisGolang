package router

import (
	"tugas2/cache"
	"tugas2/handler"
	"tugas2/middleware"
	"tugas2/repository"

	"github.com/gin-gonic/gin"
)

// Setup mendaftarkan semua route ke Gin engine dan mengembalikannya.
// Menerima dependency yang sudah diinisialisasi dari main().
func Setup(redisClient *cache.RedisClient, repo *repository.UserRepository) *gin.Engine {
	r := gin.New() // Pakai gin.New() agar kita bisa pasang middleware sendiri

	// ── Global Middleware ─────────────────────────────────────────
	r.Use(middleware.Logger())        // Logging setiap request
	r.Use(middleware.CORS())          // Izinkan cross-origin request
	r.Use(middleware.ResponseTime())  // Header X-Response-Time
	r.Use(gin.Recovery())             // Recover dari panic agar server tidak crash

	// ── Handler ──────────────────────────────────────────────────
	h := handler.NewUserHandler(repo, redisClient)

	// ── Routes ───────────────────────────────────────────────────

	// Health check (tidak perlu prefix /api/v1)
	r.GET("/health", h.HealthCheck)

	// Route untuk halaman root (info API)
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service":  "User REST API with Redis Caching",
			"version":  "1.0.0",
			"docs":     "Lihat README.md untuk dokumentasi lengkap",
			"endpoints": gin.H{
				"health":       "GET  /health",
				"list_users":   "GET  /api/v1/users",
				"get_user":     "GET  /api/v1/users/:id",
				"create_user":  "POST /api/v1/users",
				"update_user":  "PUT  /api/v1/users/:id",
				"delete_user":  "DELETE /api/v1/users/:id",
				"cache_stats":  "GET  /api/v1/cache/stats",
				"flush_cache":  "DELETE /api/v1/cache/flush",
			},
		})
	})

	// ── API v1 Group ─────────────────────────────────────────────
	v1 := r.Group("/api/v1")
	{
		// User CRUD
		users := v1.Group("/users")
		{
			users.GET("", h.GetAllUsers)       // GET  /api/v1/users
			users.GET("/:id", h.GetUser)       // GET  /api/v1/users/1
			users.POST("", h.CreateUser)       // POST /api/v1/users
			users.PUT("/:id", h.UpdateUser)    // PUT  /api/v1/users/1
			users.DELETE("/:id", h.DeleteUser) // DELETE /api/v1/users/1
		}

		// Cache management
		cacheGroup := v1.Group("/cache")
		{
			cacheGroup.GET("/stats", h.GetCacheStats)    // GET    /api/v1/cache/stats
			cacheGroup.DELETE("/flush", h.FlushCache)    // DELETE /api/v1/cache/flush
		}
	}

	return r
}
