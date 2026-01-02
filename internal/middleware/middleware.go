// Package middleware - Funciones que se ejecutan antes/después de handlers
// Usos: logging, métricas, CORS, recovery de panics
package middleware

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Metrics - Almacena métricas en memoria
type Metrics struct {
	requestCount uint64
	errorCount   uint64
	totalLatency int64
	mutex        sync.RWMutex
	pathMetrics  map[string]*PathMetrics
}

// PathMetrics - Métricas por endpoint
type PathMetrics struct {
	Count        uint64
	ErrorCount   uint64
	TotalLatency int64
}

// NewMetrics - Constructor
func NewMetrics() *Metrics {
	return &Metrics{
		pathMetrics: make(map[string]*PathMetrics),
	}
}

var globalMetrics = NewMetrics()

// GetMetrics - Retorna métricas globales
func GetMetrics() *Metrics {
	return globalMetrics
}

// GetStats - Retorna estadísticas formateadas
func (m *Metrics) GetStats() map[string]interface{} {
	requestCount := atomic.LoadUint64(&m.requestCount)
	errorCount := atomic.LoadUint64(&m.errorCount)
	totalLatency := atomic.LoadInt64(&m.totalLatency)

	avgLatency := float64(0)
	if requestCount > 0 {
		avgLatency = float64(totalLatency) / float64(requestCount) / 1e6
	}

	errorRate := float64(0)
	if requestCount > 0 {
		errorRate = float64(errorCount) / float64(requestCount) * 100
	}

	m.mutex.RLock()
	pathStats := make(map[string]interface{})
	for path, pm := range m.pathMetrics {
		count := atomic.LoadUint64(&pm.Count)
		pathStats[path] = map[string]interface{}{
			"count":       count,
			"error_count": atomic.LoadUint64(&pm.ErrorCount),
			"avg_latency_ms": func() float64 {
				if count == 0 {
					return 0
				}
				return float64(atomic.LoadInt64(&pm.TotalLatency)) / float64(count) / 1e6
			}(),
		}
	}
	m.mutex.RUnlock()

	return map[string]interface{}{
		"total_requests": requestCount,
		"total_errors":   errorCount,
		"error_rate":     errorRate,
		"avg_latency_ms": avgLatency,
		"endpoints":      pathStats,
	}
}

// LoggingMiddleware - Registra cada request
func LoggingMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// Ejecuta siguiente handler
		c.Next()

		// Después del handler
		duration := time.Since(start)
		statusCode := c.Writer.Status()

		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.Int("status", statusCode),
			zap.Duration("duration", duration),
			zap.String("client_ip", c.ClientIP()),
		}

		if statusCode >= 500 {
			logger.Error("server error", fields...)
		} else if statusCode >= 400 {
			logger.Warn("client error", fields...)
		} else {
			logger.Info("request completed", fields...)
		}
	}
}

// MetricsMiddleware - Recolecta métricas
func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		c.Next()

		duration := time.Since(start).Nanoseconds()
		statusCode := c.Writer.Status()

		atomic.AddUint64(&globalMetrics.requestCount, 1)
		atomic.AddInt64(&globalMetrics.totalLatency, duration)

		if statusCode >= 400 {
			atomic.AddUint64(&globalMetrics.errorCount, 1)
		}

		globalMetrics.mutex.Lock()
		pm, exists := globalMetrics.pathMetrics[path]
		if !exists {
			pm = &PathMetrics{}
			globalMetrics.pathMetrics[path] = pm
		}
		globalMetrics.mutex.Unlock()

		atomic.AddUint64(&pm.Count, 1)
		atomic.AddInt64(&pm.TotalLatency, duration)
		if statusCode >= 400 {
			atomic.AddUint64(&pm.ErrorCount, 1)
		}
	}
}

// RecoveryMiddleware - Recupera de panics
func RecoveryMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
				)
				c.AbortWithStatusJSON(500, gin.H{
					"error": "internal server error",
					"code":  "PANIC_RECOVERED",
				})
			}
		}()
		c.Next()
	}
}

// CORSMiddleware - Cross-Origin Resource Sharing
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
