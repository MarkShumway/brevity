// Package internal implements the HTTP request handlers for the Brevity
// redirect service. It manages connections to Redis and PostgreSQL and
// provides handlers for URL redirection and health checks.
package internal

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Handler holds the shared Redis and PostgreSQL clients used across HTTP
// request handlers.
type Handler struct {
	redis *redis.Client
	db    *pgxpool.Pool
}

// NewHandler creates a Handler by connecting to Redis at redisURL and
// PostgreSQL at postgresURL. It pings Redis to verify connectivity before
// returning. Returns an error if either connection fails.
func NewHandler(redisURL, postgresURL string) (*Handler, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: redisURL,
	})

	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	db, err := pgxpool.New(ctx, postgresURL)
	if err != nil {
		return nil, err
	}

	return &Handler{redis: rdb, db: db}, nil
}

// Close releases the Redis connection and the PostgreSQL connection pool.
// It should be called when the server is shutting down.
func (h *Handler) Close() {
	h.redis.Close()
	h.db.Close()
}

// Health responds with a 200 OK and a JSON body indicating the service is
// running. It satisfies the http.HandlerFunc signature.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

// Redirect looks up the short code from the request path in Redis and issues
// an HTTP 302 redirect to the corresponding long URL. It also records a click
// event in PostgreSQL. Returns 404 if the code is not found or the path is
// empty, and 500 on unexpected Redis errors.
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[1:]
	if code == "" {
		http.NotFound(w, r)
		return
	}

	ctx := context.Background()
	longURL, err := h.redis.Get(ctx, code).Result()
	if err == redis.Nil {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	_, err = h.db.Exec(ctx,
		"INSERT INTO clicks (short_code) VALUES ($1)", code)
	if err != nil {
		log.Printf("failed to log click for %s: %v", code, err)
	}

	http.Redirect(w, r, longURL, http.StatusFound)
}
