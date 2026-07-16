package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
	"tugas2/cache"
	"tugas2/model"

	"github.com/redis/go-redis/v9"
)

// UserRepository mengelola data user dengan memanfaatkan cache Redis.
// Mengimplementasikan pola "Cache-Aside":
//
//	Baca  → cek cache dulu → jika miss, ambil dari DB → simpan ke cache
//	Tulis → simpan ke DB → hapus cache lama (invalidation)
type UserRepository struct {
	mu       sync.RWMutex          // mutex untuk thread-safe akses ke database
	cache    *cache.RedisClient
	database map[int]model.User    // Simulasi database (pakai map)
	nextID   int                   // auto-increment ID counter
}

// Konstanta untuk TTL (waktu hidup) cache user.
const userCacheTTL = 30 * time.Second

// cacheKey membuat Redis key untuk user berdasarkan ID.
// Contoh: "user:1", "user:42"
func cacheKey(id int) string {
	return fmt.Sprintf("user:%d", id)
}

// NewUserRepository membuat UserRepository baru beserta data awal (seed data).
func NewUserRepository(redisClient *cache.RedisClient) *UserRepository {
	now := time.Now()
	// Simulasi data yang sudah ada di database
	db := map[int]model.User{
		1: {ID: 1, Name: "Budi Santoso", Email: "budi@email.com", Age: 25, CreatedAt: now, UpdatedAt: now},
		2: {ID: 2, Name: "Siti Rahayu", Email: "siti@email.com", Age: 30, CreatedAt: now, UpdatedAt: now},
		3: {ID: 3, Name: "Ahmad Fauzi", Email: "ahmad@email.com", Age: 22, CreatedAt: now, UpdatedAt: now},
	}

	return &UserRepository{
		cache:    redisClient,
		database: db,
		nextID:   4,
	}
}

// GetUser mengambil data user berdasarkan ID.
//
// Alur Cache-Aside:
//  1. Cek apakah data ada di Redis (cache hit)
//  2. Jika ada → kembalikan data dari cache (cepat!)
//  3. Jika tidak ada (cache miss) → ambil dari database
//  4. Simpan hasil dari database ke cache untuk permintaan berikutnya
func (r *UserRepository) GetUser(id int) (model.User, error) {
	key := cacheKey(id)

	// LANGKAH 1: Coba ambil dari cache
	cached, err := r.cache.Get(key)
	if err == nil {
		// ✅ CACHE HIT: data ditemukan di Redis
		fmt.Printf("  [CACHE HIT]  Key '%s' ditemukan di Redis\n", key)

		var user model.User
		if err := json.Unmarshal([]byte(cached), &user); err != nil {
			return model.User{}, fmt.Errorf("gagal parse cache: %w", err)
		}
		return user, nil
	}

	// Jika error bukan "key tidak ada", berarti ada masalah koneksi
	if !errors.Is(err, redis.Nil) {
		return model.User{}, fmt.Errorf("error Redis: %w", err)
	}

	// LANGKAH 2: CACHE MISS - data tidak ada di cache, ambil dari "database"
	fmt.Printf("  [CACHE MISS] Key '%s' tidak ada di Redis, ambil dari database...\n", key)

	r.mu.RLock()
	user, exists := r.database[id]
	r.mu.RUnlock()

	if !exists {
		return model.User{}, fmt.Errorf("user dengan ID %d tidak ditemukan", id)
	}

	// LANGKAH 3: Simpan data ke cache agar permintaan berikutnya lebih cepat
	data, err := json.Marshal(user)
	if err != nil {
		return model.User{}, fmt.Errorf("gagal encode user: %w", err)
	}

	if err := r.cache.Set(key, data, userCacheTTL); err != nil {
		fmt.Printf("  [PERINGATAN] Gagal simpan ke cache: %v\n", err)
	} else {
		fmt.Printf("  [CACHE SET]  Data user %d disimpan ke Redis (TTL: %v)\n", id, userCacheTTL)
	}

	return user, nil
}

// GetAllUsers mengambil semua data user dari database (bypass cache).
func (r *UserRepository) GetAllUsers() []model.User {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]model.User, 0, len(r.database))
	for _, u := range r.database {
		users = append(users, u)
	}
	return users
}

// CreateUser membuat user baru dan menyimpannya ke database.
// Cache tidak perlu di-set karena menggunakan lazy caching (cache-aside).
func (r *UserRepository) CreateUser(req model.CreateUserRequest) (model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Cek apakah email sudah dipakai
	for _, u := range r.database {
		if u.Email == req.Email {
			return model.User{}, fmt.Errorf("email '%s' sudah digunakan", req.Email)
		}
	}

	now := time.Now()
	user := model.User{
		ID:        r.nextID,
		Name:      req.Name,
		Email:     req.Email,
		Age:       req.Age,
		CreatedAt: now,
		UpdatedAt: now,
	}

	r.database[r.nextID] = user
	r.nextID++

	fmt.Printf("  [DB CREATE]  User baru ID=%d ('%s') dibuat\n", user.ID, user.Name)
	return user, nil
}

// SetUser menyimpan atau memperbarui data user.
// Setelah update DB, cache lama DIHAPUS (cache invalidation).
func (r *UserRepository) SetUser(user model.User) error {
	r.mu.Lock()
	r.database[user.ID] = user
	r.mu.Unlock()

	fmt.Printf("  [DB WRITE]   User %d disimpan ke database\n", user.ID)

	// Hapus cache lama agar tidak terjadi stale data
	key := cacheKey(user.ID)
	if err := r.cache.Delete(key); err != nil {
		fmt.Printf("  [PERINGATAN] Gagal hapus cache '%s': %v\n", key, err)
	} else {
		fmt.Printf("  [CACHE DEL]  Cache '%s' dihapus (invalidated)\n", key)
	}

	return nil
}

// UpdateUser memperbarui field tertentu dari sebuah user.
// Mengembalikan error jika user tidak ditemukan.
func (r *UserRepository) UpdateUser(id int, req model.UpdateUserRequest) (model.User, error) {
	r.mu.Lock()
	user, exists := r.database[id]
	if !exists {
		r.mu.Unlock()
		return model.User{}, fmt.Errorf("user dengan ID %d tidak ditemukan", id)
	}

	// Hanya update field yang dikirim (partial update)
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		// Cek email duplikat
		for uid, u := range r.database {
			if u.Email == req.Email && uid != id {
				r.mu.Unlock()
				return model.User{}, fmt.Errorf("email '%s' sudah digunakan", req.Email)
			}
		}
		user.Email = req.Email
	}
	if req.Age != 0 {
		user.Age = req.Age
	}
	user.UpdatedAt = time.Now()

	r.database[id] = user
	r.mu.Unlock()

	fmt.Printf("  [DB UPDATE]  User %d diupdate\n", id)

	// Cache invalidation
	key := cacheKey(id)
	if err := r.cache.Delete(key); err != nil {
		fmt.Printf("  [PERINGATAN] Gagal hapus cache '%s': %v\n", key, err)
	} else {
		fmt.Printf("  [CACHE DEL]  Cache '%s' dihapus (invalidated)\n", key)
	}

	return user, nil
}

// DeleteUser menghapus user dari database dan dari cache.
func (r *UserRepository) DeleteUser(id int) error {
	r.mu.Lock()
	if _, exists := r.database[id]; !exists {
		r.mu.Unlock()
		return fmt.Errorf("user dengan ID %d tidak ditemukan", id)
	}

	delete(r.database, id)
	r.mu.Unlock()

	fmt.Printf("  [DB DELETE]  User %d dihapus dari database\n", id)

	// Hapus dari cache
	key := cacheKey(id)
	if err := r.cache.Delete(key); err != nil {
		fmt.Printf("  [PERINGATAN] Gagal hapus cache: %v\n", err)
	} else {
		fmt.Printf("  [CACHE DEL]  Cache '%s' dihapus\n", key)
	}

	return nil
}

// GetAllFromDB mengambil semua data langsung dari database (bypass cache).
// Alias untuk GetAllUsers agar tetap kompatibel.
func (r *UserRepository) GetAllFromDB() []model.User {
	return r.GetAllUsers()
}
