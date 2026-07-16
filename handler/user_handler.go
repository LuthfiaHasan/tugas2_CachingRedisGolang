package handler

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"tugas2/cache"
	"tugas2/model"
	"tugas2/repository"

	"github.com/gin-gonic/gin"
)

// UserHandler menangani semua request HTTP yang berkaitan dengan resource User.
type UserHandler struct {
	repo        *repository.UserRepository
	redisClient *cache.RedisClient
}

// NewUserHandler membuat instance baru UserHandler.
func NewUserHandler(repo *repository.UserRepository, redisClient *cache.RedisClient) *UserHandler {
	return &UserHandler{
		repo:        repo,
		redisClient: redisClient,
	}
}

// ================================================================
// HELPER: respond dengan format standar
// ================================================================

func respondSuccess(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, model.APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func respondError(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, model.APIResponse{
		Success: false,
		Message: message,
	})
}

// ================================================================
// ENDPOINT: GET /health
// ================================================================

// HealthCheck mengembalikan status kesehatan server dan koneksi Redis.
//
//	@Summary     Health check
//	@Description Cek apakah server dan Redis berjalan normal
//	@Tags        System
//	@Produce     json
//	@Success     200
//	@Router      /health [get]
func (h *UserHandler) HealthCheck(c *gin.Context) {
	// Cek koneksi Redis
	redisStatus := "ok"
	if _, err := h.redisClient.DBSize(); err != nil {
		redisStatus = fmt.Sprintf("error: %v", err)
	}

	respondSuccess(c, http.StatusOK, "Server is running", gin.H{
		"server": "ok",
		"redis":  redisStatus,
	})
}

// ================================================================
// ENDPOINT: GET /api/v1/users
// ================================================================

// GetAllUsers mengembalikan daftar semua user dari database.
//
//	@Summary     Get all users
//	@Description Ambil seluruh data user (langsung dari DB, bypass cache)
//	@Tags        Users
//	@Produce     json
//	@Success     200
//	@Router      /api/v1/users [get]
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users := h.repo.GetAllUsers()

	// Sort berdasarkan ID agar urutan konsisten
	sort.Slice(users, func(i, j int) bool {
		return users[i].ID < users[j].ID
	})

	respondSuccess(c, http.StatusOK,
		fmt.Sprintf("Berhasil mengambil %d user", len(users)),
		users,
	)
}

// ================================================================
// ENDPOINT: GET /api/v1/users/:id
// ================================================================

// GetUser mengambil satu user berdasarkan ID, dengan cache-aside pattern.
//
//	@Summary     Get user by ID
//	@Description Ambil data user by ID. Data dicek dari Redis cache dulu.
//	@Tags        Users
//	@Produce     json
//	@Param       id path int true "User ID"
//	@Success     200
//	@Failure     400
//	@Failure     404
//	@Router      /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, "ID tidak valid: harus berupa angka positif")
		return
	}

	user, err := h.repo.GetUser(id)
	if err != nil {
		respondError(c, http.StatusNotFound, err.Error())
		return
	}

	// Tambahkan header untuk memberi tahu apakah ini cache hit atau miss
	cacheKey := fmt.Sprintf("user:%d", id)
	isFromCache, _ := h.redisClient.Exists(cacheKey)

	source := "database"
	if isFromCache {
		source = "redis-cache"
		c.Header("X-Cache-Status", "HIT")
	} else {
		c.Header("X-Cache-Status", "MISS")
	}
	c.Header("X-Data-Source", source)

	respondSuccess(c, http.StatusOK, "User ditemukan", user)
}

// ================================================================
// ENDPOINT: POST /api/v1/users
// ================================================================

// CreateUser membuat user baru berdasarkan request body.
//
//	@Summary     Create user
//	@Description Buat user baru. Email harus unik.
//	@Tags        Users
//	@Accept      json
//	@Produce     json
//	@Param       body body model.CreateUserRequest true "Data user baru"
//	@Success     201
//	@Failure     400
//	@Failure     409
//	@Router      /api/v1/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, fmt.Sprintf("Validasi gagal: %v", err))
		return
	}

	user, err := h.repo.CreateUser(req)
	if err != nil {
		// Email duplikat → 409 Conflict
		respondError(c, http.StatusConflict, err.Error())
		return
	}

	respondSuccess(c, http.StatusCreated, "User berhasil dibuat", user)
}

// ================================================================
// ENDPOINT: PUT /api/v1/users/:id
// ================================================================

// UpdateUser memperbarui data user yang sudah ada (partial update).
//
//	@Summary     Update user
//	@Description Update sebagian atau seluruh field user. Cache akan di-invalidate.
//	@Tags        Users
//	@Accept      json
//	@Produce     json
//	@Param       id   path int                     true "User ID"
//	@Param       body body model.UpdateUserRequest true "Field yang akan diupdate"
//	@Success     200
//	@Failure     400
//	@Failure     404
//	@Router      /api/v1/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, "ID tidak valid: harus berupa angka positif")
		return
	}

	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, fmt.Sprintf("Validasi gagal: %v", err))
		return
	}

	// Validasi: minimal satu field harus diisi
	if req.Name == "" && req.Email == "" && req.Age == 0 {
		respondError(c, http.StatusBadRequest, "Minimal satu field harus diisi (name, email, atau age)")
		return
	}

	user, err := h.repo.UpdateUser(id, req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if isNotFoundError(err) {
			statusCode = http.StatusNotFound
		} else if isConflictError(err) {
			statusCode = http.StatusConflict
		}
		respondError(c, statusCode, err.Error())
		return
	}

	respondSuccess(c, http.StatusOK, "User berhasil diupdate", user)
}

// ================================================================
// ENDPOINT: DELETE /api/v1/users/:id
// ================================================================

// DeleteUser menghapus user berdasarkan ID dan menghapus cache-nya.
//
//	@Summary     Delete user
//	@Description Hapus user by ID. Cache juga akan dihapus.
//	@Tags        Users
//	@Produce     json
//	@Param       id path int true "User ID"
//	@Success     200
//	@Failure     400
//	@Failure     404
//	@Router      /api/v1/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, "ID tidak valid: harus berupa angka positif")
		return
	}

	if err := h.repo.DeleteUser(id); err != nil {
		respondError(c, http.StatusNotFound, err.Error())
		return
	}

	respondSuccess(c, http.StatusOK, fmt.Sprintf("User ID %d berhasil dihapus", id), nil)
}

// ================================================================
// ENDPOINT: GET /api/v1/cache/stats
// ================================================================

// GetCacheStats mengembalikan statistik cache Redis saat ini.
//
//	@Summary     Cache statistics
//	@Description Lihat daftar key yang sedang di-cache beserta sisa TTL-nya
//	@Tags        Cache
//	@Produce     json
//	@Success     200
//	@Router      /api/v1/cache/stats [get]
func (h *UserHandler) GetCacheStats(c *gin.Context) {
	// Ambil semua key user di Redis
	keys, err := h.redisClient.Keys("user:*")
	if err != nil {
		respondError(c, http.StatusInternalServerError, fmt.Sprintf("Gagal ambil keys: %v", err))
		return
	}

	// Ambil total semua key di Redis
	totalKeys, _ := h.redisClient.DBSize()

	// Kumpulkan detail TTL setiap key
	keyDetails := make(map[string]string)
	for _, k := range keys {
		ttl, err := h.redisClient.TTL(k)
		if err != nil {
			keyDetails[k] = "error"
		} else if ttl < 0 {
			keyDetails[k] = "no expiry"
		} else {
			keyDetails[k] = ttl.String()
		}
	}

	sort.Strings(keys)

	stats := model.CacheStats{
		TotalKeys:  totalKeys,
		UserKeys:   keys,
		KeyDetails: keyDetails,
	}

	respondSuccess(c, http.StatusOK, "Cache stats berhasil diambil", stats)
}

// ================================================================
// ENDPOINT: DELETE /api/v1/cache/flush
// ================================================================

// FlushCache menghapus semua data di Redis.
//
//	@Summary     Flush cache
//	@Description Hapus semua data di Redis (HATI-HATI: tidak bisa dikembalikan!)
//	@Tags        Cache
//	@Produce     json
//	@Success     200
//	@Router      /api/v1/cache/flush [delete]
func (h *UserHandler) FlushCache(c *gin.Context) {
	if err := h.redisClient.FlushAll(); err != nil {
		respondError(c, http.StatusInternalServerError, fmt.Sprintf("Gagal flush cache: %v", err))
		return
	}

	respondSuccess(c, http.StatusOK, "Semua cache berhasil dihapus", nil)
}

// ================================================================
// HELPER FUNCTIONS
// ================================================================

// parseID mengambil parameter "id" dari URL dan mengkonversinya ke integer.
func parseID(c *gin.Context) (int, error) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("id tidak valid")
	}
	return id, nil
}

// isNotFoundError mengecek apakah error adalah "not found".
func isNotFoundError(err error) bool {
	return err != nil && (contains(err.Error(), "tidak ditemukan"))
}

// isConflictError mengecek apakah error adalah conflict (misal email duplikat).
func isConflictError(err error) bool {
	return err != nil && contains(err.Error(), "sudah digunakan")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}())
}
