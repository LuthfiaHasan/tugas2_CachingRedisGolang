package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"tugas2/cache"
	"tugas2/config"
	"tugas2/repository"
	"tugas2/router"
)

func main() {
	// ── Banner ────────────────────────────────────────────────────
	printBanner()

	// ── Load Config ───────────────────────────────────────────────
	cfg := config.Load()
	log.Printf("⚙  Konfigurasi dimuat: port=%s | redis=%s | mode=%s",
		cfg.ServerPort, cfg.RedisAddr, cfg.GinMode)

	// ── Koneksi ke Redis ─────────────────────────────────────────
	log.Println("🔌 Menghubungkan ke Redis...")
	redisClient, err := cache.NewRedisClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("❌ Gagal konek ke Redis: %v\nPastikan Redis sudah berjalan! (redis-server)", err)
	}
	defer redisClient.Close()
	log.Printf("✅ Terhubung ke Redis di %s", cfg.RedisAddr)

	// ── Inisialisasi Repository ───────────────────────────────────
	repo := repository.NewUserRepository(redisClient)
	log.Println("✅ Repository diinisialisasi dengan 3 user awal (ID: 1, 2, 3)")

	// ── Setup Router ─────────────────────────────────────────────
	r := router.Setup(redisClient, repo)

	// ── HTTP Server dengan Graceful Shutdown ──────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	// Jalankan server di goroutine terpisah
	go func() {
		printRoutes(cfg.ServerPort)
		log.Printf("🚀 Server berjalan di http://localhost:%s\n", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Server error: %v", err)
		}
	}()

	// ── Graceful Shutdown ─────────────────────────────────────────
	// Tangkap sinyal OS (Ctrl+C, SIGTERM) agar server bisa berhenti dengan bersih
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("\n⚡ Menerima sinyal shutdown, menutup server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("⚠  Server shutdown paksa: %v", err)
	}

	log.Println("✅ Server berhasil dimatikan. Sampai jumpa!")
}

func printBanner() {
	fmt.Println()
	fmt.Println("\033[1m\033[36m╔══════════════════════════════════════════════════╗\033[0m")
	fmt.Println("\033[1m\033[36m║       Golang REST API + Redis Caching v1.0       ║\033[0m")
	fmt.Println("\033[1m\033[36m║                                                  ║\033[0m")
	fmt.Println("\033[1m\033[36m║  Framework : Gin                                 ║\033[0m")
	fmt.Println("\033[1m\033[36m║  Cache     : Redis (Cache-Aside Pattern)         ║\033[0m")
	fmt.Println("\033[1m\033[36m║  Pattern   : Repository + Handler + Middleware   ║\033[0m")
	fmt.Println("\033[1m\033[36m╚══════════════════════════════════════════════════╝\033[0m")
	fmt.Println()
}

func printRoutes(port string) {
	base := fmt.Sprintf("http://localhost:%s", port)
	fmt.Printf("\n\033[1m\033[33m📌 Available Endpoints:\033[0m\n")
	fmt.Printf("  \033[32mGET\033[0m    %s/\n", base)
	fmt.Printf("  \033[32mGET\033[0m    %s/health\n", base)
	fmt.Println()
	fmt.Printf("  \033[32mGET\033[0m    %s/api/v1/users\n", base)
	fmt.Printf("  \033[32mGET\033[0m    %s/api/v1/users/:id\n", base)
	fmt.Printf("  \033[32mPOST\033[0m   %s/api/v1/users\n", base)
	fmt.Printf("  \033[33mPUT\033[0m    %s/api/v1/users/:id\n", base)
	fmt.Printf("  \033[31mDELETE\033[0m %s/api/v1/users/:id\n", base)
	fmt.Println()
	fmt.Printf("  \033[32mGET\033[0m    %s/api/v1/cache/stats\n", base)
	fmt.Printf("  \033[31mDELETE\033[0m %s/api/v1/cache/flush\n", base)
	fmt.Println()
}
