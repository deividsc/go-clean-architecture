package server

import (
	"fmt"
	mooc "golang-clean/internal"
	"golang-clean/internal/platform/server/handler/courses"
	"golang-clean/internal/platform/server/handler/health"
	"log"

	"github.com/gin-gonic/gin"
)

type Server struct {
	httpAddr         string
	engine           *gin.Engine
	courseRepository mooc.CourseRepository
}

func New(host string, port int, courseRepository mooc.CourseRepository) Server {
	srv := Server{
		httpAddr:         fmt.Sprintf("%s:%d", host, port),
		engine:           gin.New(),
		courseRepository: courseRepository,
	}

	srv.registerRoutes()

	return srv
}

func (s *Server) Run() error {
	log.Println("Starting server on", s.httpAddr)
	return s.engine.Run(s.httpAddr)
}

func (s *Server) registerRoutes() {
	s.engine.GET("/health", health.Check)
	s.engine.POST("/courses", courses.CreateHandler(s.courseRepository))
}
