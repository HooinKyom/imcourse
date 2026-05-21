package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"im-course-lab/internal/auth"
	"im-course-lab/internal/chat"
	"im-course-lab/internal/realtime"
	syncsvc "im-course-lab/internal/sync"
)

type Server struct {
	authTokens *auth.TokenService
	chatRepo   chat.Repository
	sync       *syncsvc.Service
	hub        *realtime.Hub
}

func NewServer(tokens *auth.TokenService, repo chat.Repository, syncService *syncsvc.Service, hub *realtime.Hub) *Server {
	return &Server{authTokens: tokens, chatRepo: repo, sync: syncService, hub: hub}
}

func (s *Server) Routes() http.Handler {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), requestID())

	router.GET("/healthz", s.health)

	api := router.Group("/api/v1")
	{
		api.POST("/sessions", s.login)
		api.POST("/users", s.register)
		api.POST("/conversations", s.createConversation)
		api.POST("/conversations/:id/messages", s.sendMessage)
		api.GET("/conversations/:id/messages", s.listMessages)
		api.GET("/ws", s.websocket)
	}

	return router
}

func (s *Server) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Server) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// TODO(course): verify user password, then issue token.
	c.JSON(http.StatusNotImplemented, gin.H{"error": "TODO(course): implement login"})
}

func (s *Server) register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// TODO(course): create user with hashed password.
	c.JSON(http.StatusNotImplemented, gin.H{"error": "TODO(course): implement register"})
}

func (s *Server) createConversation(c *gin.Context) {
	var req createConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// TODO(course): authenticate, bind members, call conversation.Service.Create.
	c.JSON(http.StatusNotImplemented, gin.H{"error": "TODO(course): implement create conversation"})
}

func (s *Server) sendMessage(c *gin.Context) {
	_ = c.Param("id")
	var req sendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// TODO(course): authenticate, bind request body, call chatRepo.SendMessage, then hub.Broadcast.
	c.JSON(http.StatusNotImplemented, gin.H{"error": "TODO(course): implement send message"})
}

func (s *Server) listMessages(c *gin.Context) {
	_ = c.Param("id")
	_ = c.Query("after")
	// TODO(course): authenticate, parse query cursor, call sync.Pull.
	c.JSON(http.StatusNotImplemented, gin.H{"error": "TODO(course): implement list messages"})
}

func (s *Server) websocket(c *gin.Context) {
	// TODO(course): upgrade HTTP connection, register client in realtime.Hub, read subscribe/ack commands.
	c.JSON(http.StatusNotImplemented, gin.H{"error": "TODO(course): implement websocket gateway"})
}
