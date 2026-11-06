package main

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"

	"vigilant/internal/models"
	"vigilant/internal/service"
)

func auditLogMiddleware(auditLogs service.AuditLogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		startedAt := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" || route == "/health" || c.Request.Method == http.MethodOptions {
			return
		}

		auditLog := &models.AuditLog{
			Action:     c.Request.Method + " " + route,
			EntityType: entityTypeForRoute(route),
			EntityID:   uuidEntityID(c.Param("id")),
			Details: map[string]any{
				"method":      c.Request.Method,
				"path":        route,
				"status_code": c.Writer.Status(),
				"duration_ms": time.Since(startedAt).Milliseconds(),
			},
		}
		if userID, exists := c.Get("userID"); exists {
			if id, ok := userID.(int); ok && id > 0 {
				auditLog.UserID = &id
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := auditLogs.CreateAuditLog(ctx, auditLog); err != nil {
			log.Printf("write audit log for %s: %v", auditLog.Action, err)
		}
	}
}

func entityTypeForRoute(route string) *string {
	parts := strings.Split(strings.Trim(route, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		return nil
	}

	entityTypes := map[string]string{
		"users":                  "user",
		"customers":              "customer",
		"cards":                  "card",
		"rulesets":               "ruleset",
		"roles":                  "role",
		"audit-logs":             "audit_log",
		"authorization-attempts": "authorization_attempt",
	}
	entityType, ok := entityTypes[parts[0]]
	if !ok {
		entityType = parts[0]
	}
	return &entityType
}

func uuidEntityID(id string) *string {
	if _, err := uuid.Parse(id); err != nil {
		return nil
	}
	return &id
}
