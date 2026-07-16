package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisClient adalah wrapper di atas go-redis client.
// Tujuannya agar kode lain tidak perlu tahu detail implementasi Redis.
type RedisClient struct {
	client *redis.Client
	ctx    context.Context
}

// NewRedisClient membuat koneksi baru ke Redis.
// addr contohnya: "localhost:6379"
// password: "" jika tidak ada password
// db: 0 adalah database default
func NewRedisClient(addr, password string, db int) (*RedisClient, error) {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	// Coba ping ke Redis untuk memastikan koneksi berhasil
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("gagal konek ke Redis: %w", err)
	}

	return &RedisClient{
		client: rdb,
		ctx:    ctx,
	}, nil
}

// Set menyimpan sebuah nilai (value) ke Redis dengan key tertentu.
// ttl (Time To Live) adalah berapa lama data tersimpan sebelum otomatis dihapus.
// Gunakan 0 untuk menyimpan tanpa batas waktu.
func (r *RedisClient) Set(key string, value interface{}, ttl time.Duration) error {
	return r.client.Set(r.ctx, key, value, ttl).Err()
}

// SetJSON menyimpan sebuah struct/map sebagai JSON string ke Redis.
func (r *RedisClient) SetJSON(key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("gagal marshal JSON: %w", err)
	}
	return r.client.Set(r.ctx, key, data, ttl).Err()
}

// Get mengambil nilai dari Redis berdasarkan key.
// Mengembalikan error redis.Nil jika key tidak ditemukan (cache miss).
func (r *RedisClient) Get(key string) (string, error) {
	return r.client.Get(r.ctx, key).Result()
}

// GetJSON mengambil JSON string dari Redis dan unmarshal ke struct yang diberikan.
func (r *RedisClient) GetJSON(key string, dest interface{}) error {
	data, err := r.client.Get(r.ctx, key).Result()
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), dest)
}

// Delete menghapus satu atau lebih key dari Redis.
// Ini digunakan untuk "cache invalidation" — saat data berubah, cache lama dihapus.
func (r *RedisClient) Delete(keys ...string) error {
	return r.client.Del(r.ctx, keys...).Err()
}

// Exists mengecek apakah sebuah key ada di Redis.
// Mengembalikan true jika ada, false jika tidak ada.
func (r *RedisClient) Exists(key string) (bool, error) {
	count, err := r.client.Exists(r.ctx, key).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// TTL mengembalikan sisa waktu hidup (Time To Live) sebuah key.
// Mengembalikan -1 jika key ada tapi tidak punya TTL (permanent).
// Mengembalikan -2 jika key tidak ditemukan.
func (r *RedisClient) TTL(key string) (time.Duration, error) {
	return r.client.TTL(r.ctx, key).Result()
}

// Keys mengembalikan semua key yang cocok dengan pattern.
// Contoh pattern: "user:*" untuk semua key yang diawali "user:"
// PERHATIAN: Jangan gunakan di production dengan data besar, gunakan SCAN.
func (r *RedisClient) Keys(pattern string) ([]string, error) {
	return r.client.Keys(r.ctx, pattern).Result()
}

// DBSize mengembalikan jumlah total key yang ada di database Redis saat ini.
func (r *RedisClient) DBSize() (int64, error) {
	return r.client.DBSize(r.ctx).Result()
}

// FlushAll menghapus SEMUA data di Redis. Hati-hati menggunakannya!
func (r *RedisClient) FlushAll() error {
	return r.client.FlushAll(r.ctx).Err()
}

// Close menutup koneksi ke Redis.
func (r *RedisClient) Close() error {
	return r.client.Close()
}
