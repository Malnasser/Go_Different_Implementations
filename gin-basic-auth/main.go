// Basic auth implementations.
// Private endpoint req user and password info
// curl -u admin:password123 http://localhost:8080/admin/dashboard
// for prod ready auth users and pass hashs must be stored in db.
// protect routes with db-based basic auth gin.BasicAuthForRealm(gin.Accounts(), "Restricted")
// implement auth middleware authorized.User(DBAuthMiddleware())
// middleware on success must c.Set(gin.AuthUserKey, dbUser.id)
// in the handler level c.MustGet(fin.AuthUserKey).(string) to fetch user id or obj
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

var BasicAuthUsers = gin.Accounts{
	"admin": "password123",
	"user":  "1234",
}

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "public endpoint",
		})

		authorized := r.Group("/admin", gin.BasicAuth(BasicAuthUsers))

		authorized.GET("dashboard", func(ctx *gin.Context) {
			user := c.MustGet(gin.AuthUserKey).(string)

			c.JSON(http.StatusOK, gin.H{
				"message": "Weclome to private endpoint",
				"user":    user,
			})
		})
	})

	r.Run(":8080")
}
