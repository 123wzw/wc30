package api

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/wc30/stream-gateway/internal/config"
	"github.com/wc30/stream-gateway/internal/stream"
)

type Server struct {
	cfg     *config.Config
	manager *stream.Manager
	router  *gin.Engine
	hub     *MetricsHub
}

func NewServer(cfg *config.Config, manager *stream.Manager) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders: []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge: 12 * time.Hour,
	}))

	hub := NewMetricsHub(manager)
	go hub.Run()

	s := &Server{
		cfg:     cfg,
		manager: manager,
		router:  router,
		hub:     hub,
	}

	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	api := s.router.Group("/api")
	{
		streams := api.Group("/streams")
		{
			streams.GET("", s.listStreams)
			streams.POST("", s.createStream)
			streams.GET("/:id", s.getStream)
			streams.DELETE("/:id", s.deleteStream)
			streams.POST("/:id/start", s.startStream)
			streams.POST("/:id/stop", s.stopStream)
			streams.GET("/:id/metrics", s.getMetrics)
			streams.GET("/:id/metrics/history", s.getMetricsHistory)
		}

		watermarks := api.Group("/watermarks")
		{
			watermarks.GET("", s.listWatermarks)
			watermarks.POST("/upload", s.uploadWatermark)
			watermarks.DELETE("/:id", s.deleteWatermark)
		}

		history := api.Group("/history")
		{
			history.GET("/today", s.getTodayHistory)
			history.GET("", s.getHistoryByDate)
		}

		api.GET("/ws/metrics", s.websocketMetrics)
	}

	s.router.Static("/hls", s.cfg.Server.HLSDirectory)
	s.router.Static("/watermarks", s.cfg.Server.WatermarkDir)
	s.router.StaticFS("/frontend", http.Dir("../frontend/dist"))
	s.router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/frontend")
	})
}

func (s *Server) Run() error {
	return s.router.Run(fmt.Sprintf(":%d", s.cfg.Server.Port))
}

func (s *Server) listStreams(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": s.manager.ListStreams()})
}

func (s *Server) createStream(c *gin.Context) {
	var req stream.CreateStreamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	info, err := s.manager.CreateStream(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": info})
}

func (s *Server) getStream(c *gin.Context) {
	id := c.Param("id")
	info, err := s.manager.GetStream(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": info})
}

func (s *Server) deleteStream(c *gin.Context) {
	id := c.Param("id")
	if err := s.manager.DeleteStream(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (s *Server) startStream(c *gin.Context) {
	id := c.Param("id")
	info, err := s.manager.StartStream(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": info})
}

func (s *Server) stopStream(c *gin.Context) {
	id := c.Param("id")
	info, err := s.manager.StopStream(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": info})
}

func (s *Server) getMetrics(c *gin.Context) {
	id := c.Param("id")
	info, err := s.manager.GetStream(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": info.Metrics})
}

func (s *Server) getMetricsHistory(c *gin.Context) {
	id := c.Param("id")
	limit := 300
	if l := c.Query("limit"); l != "" {
		if n, err := fmt.Sscanf(l, "%d", &limit); err == nil && n == 1 {
			if limit <= 0 {
				limit = 300
			}
			if limit > 3600 {
				limit = 3600
			}
		}
	}
	history, err := s.manager.GetMetricsHistory(id, limit)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": history})
}

func (s *Server) listWatermarks(c *gin.Context) {
	list, err := s.manager.Watermark().List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (s *Server) uploadWatermark(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no file uploaded"})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "open file: " + err.Error()})
		return
	}
	defer f.Close()

	wm, err := s.manager.Watermark().Upload(file.Filename, f)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": wm})
}

func (s *Server) deleteWatermark(c *gin.Context) {
	id := c.Param("id")
	if err := s.manager.Watermark().Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (s *Server) getTodayHistory(c *gin.Context) {
	list := s.manager.History().ListToday()
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (s *Server) getHistoryByDate(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		list := s.manager.History().ListToday()
		c.JSON(http.StatusOK, gin.H{"data": list})
		return
	}
	list, err := s.manager.History().ListDate(date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type MetricsHub struct {
	manager    *stream.Manager
	clients    map[*websocket.Conn]bool
	broadcast  chan map[string]interface{}
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	mu         sync.RWMutex
}

func NewMetricsHub(manager *stream.Manager) *MetricsHub {
	return &MetricsHub{
		manager:    manager,
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan map[string]interface{}, 256),
		register:   make(chan *websocket.Conn, 16),
		unregister: make(chan *websocket.Conn, 16),
	}
}

func (h *MetricsHub) Run() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				err := client.WriteJSON(message)
				if err != nil {
					client.Close()
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()

		case <-ticker.C:
			streams := h.manager.ListStreams()
			payload := make(map[string]interface{})
			streamData := make([]map[string]interface{}, 0, len(streams))
			for _, s := range streams {
				streamData = append(streamData, map[string]interface{}{
					"id":      s.ID,
					"name":    s.Name,
					"status":  s.Status,
					"metrics": s.Metrics,
					"uptime":  s.Uptime,
				})
			}
			payload["type"] = "metrics_update"
			payload["streams"] = streamData
			payload["timestamp"] = time.Now().Unix()

			h.mu.RLock()
			for client := range h.clients {
				err := client.WriteJSON(payload)
				if err != nil {
					client.Close()
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (s *Server) websocketMetrics(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	s.hub.register <- conn

	defer func() {
		s.hub.unregister <- conn
	}()

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}
