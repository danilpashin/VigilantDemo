package main

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vigilant/internal/auth"
	"vigilant/internal/repository"
)

const (
	roleExternalPaymentSystem = "Внешняя платёжная система"
	roleFraudSpecialist       = "Специалист по противодействию мошенничеству"
	roleSystemAdministrator   = "Администратор системы"
	roleRulesetSpecialist     = "Специалист по настройке антифрод-правил"
	roleAuditor               = "Аудитор"
)

func roleAccessMiddleware(users repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/health" || c.Request.URL.Path == "/users/authorize" {
			c.Next()
			return
		}

		const bearerPrefix = "Bearer "
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, bearerPrefix) {
			respondUnauthorized(c)
			return
		}

		userID, err := auth.ValidateToken(strings.TrimSpace(strings.TrimPrefix(header, bearerPrefix)))
		if err != nil {
			respondUnauthorized(c)
			return
		}

		roleName, err := users.GetUserRoleName(c.Request.Context(), userID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found or inactive"})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "could not resolve user role"})
			return
		}
		c.Set("userID", userID)
		c.Set("role", roleName)

		if !roleCanAccess(roleName, c.Request.Method, c.FullPath()) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		}
		c.Next()
	}
}

func roleCanAccess(roleName, method, route string) bool {
	permissions := map[string]map[string]bool{
		roleExternalPaymentSystem: {
			"POST /authorization-attempts": true,
		},
		roleFraudSpecialist: {
			"GET /customers":              true,
			"GET /customers/:id":          true,
			"GET /cards":                  true,
			"GET /cards/:id":              true,
			"GET /authorization-attempts": true,
			"PUT /customers/:id":          true,
			"PUT /cards/:id":              true,
		},
		roleSystemAdministrator: {
			"GET /users":                  true,
			"GET /users/:id":              true,
			"GET /audit-logs":             true,
			"GET /rulesets":               true,
			"GET /roles":                  true,
			"GET /customers":              true,
			"GET /customers/:id":          true,
			"GET /cards":                  true,
			"GET /cards/:id":              true,
			"GET /authorization-attempts": true,
			"POST /users":                 true,
			"POST /rulesets":              true,
			"PUT /users/:id":              true,
			"PUT /customers/:id":          true,
			"PUT /cards/:id":              true,
			"DELETE /users/:id":           true,
			"DELETE /customers/:id":       true,
			"DELETE /cards/:id":           true,
		},
		roleRulesetSpecialist: {
			"GET /rulesets":  true,
			"POST /rulesets": true,
		},
		roleAuditor: {
			"GET /users":                  true,
			"GET /users/:id":              true,
			"GET /audit-logs":             true,
			"GET /rulesets":               true,
			"GET /roles":                  true,
			"GET /customers":              true,
			"GET /customers/:id":          true,
			"GET /cards":                  true,
			"GET /cards/:id":              true,
			"GET /authorization-attempts": true,
		},
	}
	return permissions[roleName][method+" "+route]
}

func respondUnauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid bearer token"})
}
