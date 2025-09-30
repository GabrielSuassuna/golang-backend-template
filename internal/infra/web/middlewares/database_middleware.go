package middlewares

import (
	"context"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"
	"net/http"
)

func SetDatabaseMiddleware(db *gorm.DB) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), "DB", db)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func TransactionMiddleware(next http.Handler) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) {
		db := r.Context().Value("DB").(*gorm.DB)
		tx := db.Begin()
		ctx := context.WithValue(r.Context(), "DB", tx)

		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r.WithContext(ctx))

		status := ww.Status()

		if status >= 400 {
			tx.Rollback()
			return
		}

		tx.Commit()
	}

	return http.HandlerFunc(fn)
}
