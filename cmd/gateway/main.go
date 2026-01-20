// Package main is the entry point for the Harnasuraya API Gateway.
// It initializes all modules (Core-Admin, Studio, Play) and starts the Echo HTTP server.
package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/harnasuraya/platform/internal/auth"
	custommw "github.com/harnasuraya/platform/internal/middleware"
)

func main() {
	e := echo.New()
	e.HideBanner = true

	// Global middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
	}))

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "healthy",
			"service": "harnasuraya-gateway",
		})
	})

	// API v1 routes
	v1 := e.Group("/v1")

	// Initialize auth service
	authSvc := auth.NewAuthService()

	// Apply unified auth middleware
	v1.Use(custommw.UnifiedAuthMiddleware(authSvc))

	// Core-Admin routes (School OS)
	core := v1.Group("/schools")
	registerCoreRoutes(core)

	// Studio-Engine routes (Content Factory)
	studio := v1.Group("/parse")
	registerStudioRoutes(studio)

	// Play-Engine routes (Gamification)
	play := v1.Group("/games")
	registerPlayRoutes(play)

	// Start server with graceful shutdown
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatal("shutting down the server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal(err)
	}
}

// registerCoreRoutes sets up Core-Admin (School OS) endpoints
func registerCoreRoutes(g *echo.Group) {
	// Schools
	g.GET("", listSchools)
	g.GET("/:school_id", getSchool)

	// Students
	g.GET("/:school_id/students", listStudents)
	g.POST("/:school_id/students", createStudent)
	g.GET("/:school_id/students/:student_id", getStudent)

	// Teachers
	g.GET("/:school_id/teachers", listTeachers)
	g.POST("/:school_id/teachers", createTeacher)

	// Classes
	g.GET("/:school_id/classes", listClasses)
	g.POST("/:school_id/classes", createClass)

	// Question Bank
	g.GET("/:school_id/questions", listQuestions)
	g.POST("/:school_id/questions", createQuestion)
	g.GET("/:school_id/questions/:question_id", getQuestion)
}

// registerStudioRoutes sets up Studio-Engine (Content Factory) endpoints
func registerStudioRoutes(g *echo.Group) {
	g.POST("", parseDocument)
	g.GET("/:job_id", getParseStatus)
	g.GET("/:job_id/result", getParseResult)
	g.DELETE("/:job_id", cancelParseJob)
}

// registerPlayRoutes sets up Play-Engine (Gamification) endpoints
func registerPlayRoutes(g *echo.Group) {
	// Game rooms
	g.POST("", createGameRoom)
	g.GET("/:room_code", getGameRoom)
	g.POST("/:room_code/start", startGame)
	g.POST("/:room_code/end", endGame)

	// Leaderboards
	g.GET("/:room_code/leaderboard", getLeaderboard)

	// WebSocket upgrade
	g.GET("/:room_code/ws", handleWebSocket)
}

// Placeholder handlers - to be implemented in respective packages

func listSchools(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "list schools"})
}

func getSchool(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"school_id": c.Param("school_id")})
}

func listStudents(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "list students"})
}

func createStudent(c echo.Context) error {
	return c.JSON(http.StatusCreated, map[string]string{"message": "student created"})
}

func getStudent(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"student_id": c.Param("student_id")})
}

func listTeachers(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "list teachers"})
}

func createTeacher(c echo.Context) error {
	return c.JSON(http.StatusCreated, map[string]string{"message": "teacher created"})
}

func listClasses(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "list classes"})
}

func createClass(c echo.Context) error {
	return c.JSON(http.StatusCreated, map[string]string{"message": "class created"})
}

func listQuestions(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "list questions"})
}

func createQuestion(c echo.Context) error {
	return c.JSON(http.StatusCreated, map[string]string{"message": "question created"})
}

func getQuestion(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"question_id": c.Param("question_id")})
}

func parseDocument(c echo.Context) error {
	return c.JSON(http.StatusAccepted, map[string]string{"job_id": "job_123", "status": "pending"})
}

func getParseStatus(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"job_id": c.Param("job_id"), "status": "processing"})
}

func getParseResult(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"job_id": c.Param("job_id"), "result": "..."})
}

func cancelParseJob(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"job_id": c.Param("job_id"), "status": "cancelled"})
}

func createGameRoom(c echo.Context) error {
	return c.JSON(http.StatusCreated, map[string]string{"room_code": "ABC123"})
}

func getGameRoom(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"room_code": c.Param("room_code")})
}

func startGame(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "started"})
}

func endGame(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ended"})
}

func getLeaderboard(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"leaderboard": "[]"})
}

func handleWebSocket(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "upgrade to websocket"})
}
