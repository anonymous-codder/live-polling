package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// Adds 1 to a counter and starts its expiry clock on the first hit, as one atomic step.
var rateScript = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then
  redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return n
`)

// RateLimit allows `limit` requests per `window` for each client IP.
// `name` keeps different limits (login, vote...) from sharing a counter.
func RateLimit(rdb *redis.Client, name string, limit int, window time.Duration) gin.HandlerFunc {
	seconds := int(window.Seconds())

	return func(c *gin.Context) {
		key := fmt.Sprintf("rl:%s:%s", name, c.ClientIP())

		count, err := rateScript.Run(c.Request.Context(), rdb, []string{key}, seconds).Int()
		if err != nil {
			c.Next() // If Redis has a problem, let the request through ("fail open").
			return
		}

		if count > limit {
			c.Header("Retry-After", strconv.Itoa(seconds))
			c.AbortWithStatusJSON(http.StatusTooManyRequests,
				gin.H{"error": "too many requests, please slow down and try again shortly"})
			return
		}
		c.Next()
	}
}