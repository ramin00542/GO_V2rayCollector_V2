// Package web provides a web server for the config collector
package web

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/config"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/logging"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/state"
)

// ServerConfig configures a Server
type ServerConfig struct {
	Host   string
	Port   int
	Paths  Paths
	Logger *logging.Logger
	// Token protects every route except /api/health. When empty, the value
	// of the V2C_WEB_TOKEN environment variable is used. Binding a
	// non-loopback host without a token is refused at Start.
	Token string
	// TestsPerMinute limits config tests per client (default 10).
	TestsPerMinute int
}

// Server represents the web server
type Server struct {
	paths      config.Paths
	host       string
	port       int
	logger     *logging.Logger
	server     *http.Server
	wg         sync.WaitGroup
	stopChan   chan struct{}
	stopOnce   sync.Once
	startTime  time.Time
	lastUpdate time.Time
	mu         sync.RWMutex
	apiHandler *APIHandler
	token      string
	limiter    *rateLimiter
}

// NewServer creates a new web server
func NewServer(cfg ServerConfig) *Server {
	if cfg.Logger == nil {
		cfg.Logger = logging.NewLogger()
		cfg.Logger.SetLevel(logging.LevelInfo)
	}

	host := cfg.Host
	if host == "" {
		host = "127.0.0.1"
	}
	// Port 0 means "let the OS pick a free port" (ephemeral); the CLI passes
	// 8080 explicitly as its default. Tests use 0 so they never collide with
	// whatever is listening on the machine.
	port := cfg.Port

	token := cfg.Token
	if token == "" {
		token = os.Getenv(TokenEnvVar)
	}
	testsPerMinute := cfg.TestsPerMinute
	if testsPerMinute <= 0 {
		testsPerMinute = 10
	}

	startTime := time.Now().UTC()

	// Create API handler
	apiHandler := NewAPIHandler(cfg.Paths)
	apiHandler.SetStartTime(startTime)

	return &Server{
		paths:      cfg.Paths,
		host:       host,
		port:       port,
		logger:     cfg.Logger,
		startTime:  startTime,
		lastUpdate: startTime,
		stopChan:   make(chan struct{}),
		apiHandler: apiHandler,
		token:      token,
		limiter:    newRateLimiter(testsPerMinute, testsPerMinute),
	}
}

// Addr returns the address the server listens on. For an ephemeral port
// (Port 0) it returns the port actually assigned by the OS after Start.
func (s *Server) Addr() string {
	s.mu.RLock()
	port := s.port
	s.mu.RUnlock()
	return net.JoinHostPort(s.host, strconv.Itoa(port))
}

// Port returns the configured (or, after Start with Port 0, the assigned)
// port.
func (s *Server) Port() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.port
}

// Handler returns the full HTTP handler with security middleware applied.
func (s *Server) Handler() http.Handler {
	var h http.Handler = s.createRouter()
	h = csrfProtection(h)
	h = limitTests(s.limiter, h)
	h = authMiddleware(s.token, h)
	return securityHeaders(h)
}

// Start starts the web server. It returns an error when the address cannot
// be bound, for example when the port is already in use.
func (s *Server) Start() error {
	if !isLoopbackHost(s.host) && s.token == "" {
		return fmt.Errorf("refusing to bind %s without a token: set -token or %s, or bind a loopback host for local development", s.host, TokenEnvVar)
	}

	if p := s.Port(); p < 0 || p > 65535 {
		return fmt.Errorf("invalid port %d: must be between 0 and 65535", p)
	}

	s.server = &http.Server{
		Addr:              s.Addr(),
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      configTestTimeout + 30*time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	listener, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.server.Addr, err)
	}

	// With Port 0 the kernel chose the port; remember it so Addr() and Port()
	// report the real listening address (and callers can build URLs).
	if tcp, ok := listener.Addr().(*net.TCPAddr); ok {
		s.mu.Lock()
		s.port = tcp.Port
		s.mu.Unlock()
	}
	s.server.Addr = listener.Addr().String()

	s.logger.Info("Starting web server", "address", listener.Addr().String())

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()

		if err := s.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			s.logger.Error("Web server error", "error", err)
		}
	}()

	return nil
}

// Stop stops the web server. It is safe to call more than once.
func (s *Server) Stop() error {
	s.stopOnce.Do(func() { close(s.stopChan) })

	// Give some time for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if s.server == nil {
		return nil
	}

	if err := s.server.Shutdown(ctx); err != nil {
		s.logger.Error("Error shutting down web server", "error", err)
		return err
	}

	s.wg.Wait()
	s.logger.Info("Web server stopped")

	return nil
}

// UpdateLastUpdate updates the last update timestamp
func (s *Server) UpdateLastUpdate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastUpdate = time.Now().UTC()
}

// createRouter creates the HTTP router
func (s *Server) createRouter() *http.ServeMux {
	mux := http.NewServeMux()

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(filepath.Join(s.paths.Root, "web", "static")))))

	// API endpoints - using the APIHandler
	mux.HandleFunc("/api/health", s.apiHandler.GetHealthHandler(s))
	mux.HandleFunc("/api/stats", s.apiHandler.GetStatsHandler(s))
	mux.HandleFunc("/api/configs", s.apiHandler.GetConfigsHandler(s))
	mux.HandleFunc("/api/configs/", s.apiHandler.GetConfigHandler(s))
	mux.HandleFunc("/api/sites", s.apiHandler.GetSitesHandler(s))
	mux.HandleFunc("/api/reports", s.apiHandler.GetReportsHandler(s))
	mux.HandleFunc("/api/test", s.apiHandler.GetTestHandler(s))
	mux.HandleFunc("/reports/", s.apiHandler.ServeReport)

	// Web pages
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/dashboard", s.handleDashboard)
	mux.HandleFunc("/configs", s.handleConfigsPage)
	mux.HandleFunc("/reports", s.handleReportsPage)
	mux.HandleFunc("/test", s.handleTestPage)

	return mux
}

// API Handlers

// Page Handlers

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.serveTemplate(w, r, "index.html", nil)
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := s.loadStats()
	if err != nil {
		stats = map[string]interface{}{}
	}

	s.serveTemplate(w, r, "dashboard.html", stats)
}

func (s *Server) handleConfigsPage(w http.ResponseWriter, r *http.Request) {
	configs, err := s.loadConfigs("", "100", "0")
	if err != nil {
		configs = []interface{}{}
	}

	s.serveTemplate(w, r, "configs.html", map[string]interface{}{
		"configs": configs,
	})
}

func (s *Server) handleReportsPage(w http.ResponseWriter, r *http.Request) {
	reports, err := s.loadReports()
	if err != nil {
		reports = []interface{}{}
	}

	s.serveTemplate(w, r, "reports.html", map[string]interface{}{
		"reports": reports,
	})
}

func (s *Server) handleTestPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		// Handle form submission
		config := r.FormValue("config")
		if config != "" {
			result, err := s.testConfig(config)
			if err != nil {
				s.serveTemplate(w, r, "test.html", map[string]interface{}{
					"error":  err.Error(),
					"config": config,
				})
				return
			}

			s.serveTemplate(w, r, "test.html", map[string]interface{}{
				"result": result,
				"config": config,
			})
			return
		}
	}

	s.serveTemplate(w, r, "test.html", nil)
}

// Helper functions

func (s *Server) serveTemplate(w http.ResponseWriter, r *http.Request, name string, data interface{}) {
	// Try to load template from web/templates directory
	templatePath := filepath.Join(s.paths.Root, "web", "templates", name)

	// Check if template exists
	if _, err := os.Stat(templatePath); os.IsNotExist(err) {
		// Try to create a simple HTML response
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, "<html><body><h1>Template not found: %s</h1></body></html>", template.HTMLEscapeString(name))
		return
	}

	// Parse template
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Every page gets the CSRF token so forms can embed it; page data is
	// passed through unchanged.
	values := map[string]interface{}{}
	switch typed := data.(type) {
	case nil:
	case map[string]interface{}:
		for key, value := range typed {
			values[key] = value
		}
	default:
		values["data"] = typed
	}
	values["csrf_token"] = csrfTokenFromRequest(r)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Execute template
	if err := tmpl.Execute(w, values); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// Data loading functions

func (s *Server) loadStats() (map[string]interface{}, error) {
	// Load collector stats
	statsPath := filepath.Join(s.paths.ReportsDir, "collector_stats.md")
	data, err := os.ReadFile(statsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]interface{}{
				"status": "No stats available",
			}, nil
		}
		return nil, err
	}

	// Parse stats from markdown
	stats := parseStatsFromMarkdown(string(data))

	// Add system info
	stats["system"] = map[string]interface{}{
		"uptime": time.Since(s.startTime).String(),
	}

	return stats, nil
}

func (s *Server) loadConfigs(protocol, limit, offset string) ([]interface{}, error) {
	// Load from state file
	statePath := filepath.Join(s.paths.DataDir, "state", "configs.json")
	data, err := os.ReadFile(statePath)
	if err != nil {
		return nil, err
	}

	var stateData state.Data
	if err := json.Unmarshal(data, &stateData); err != nil {
		return nil, err
	}

	// Convert to list
	var configs []interface{}
	for _, entry := range stateData.Entries {
		if protocol != "" && string(entry.Protocol) != protocol {
			continue
		}
		configs = append(configs, map[string]interface{}{
			"fingerprint": entry.Fingerprint,
			"value":       entry.Value,
			"protocol":    entry.Protocol,
			"first_seen":  entry.FirstSeenAt,
			"last_seen":   entry.LastSeenAt,
		})
	}

	return configs, nil
}

func (s *Server) loadReports() ([]interface{}, error) {
	// List all files in reports directory
	files, err := os.ReadDir(s.paths.ReportsDir)
	if err != nil {
		return nil, err
	}

	var reports []interface{}
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		// Skip non-report files
		if !strings.HasSuffix(file.Name(), ".md") && !strings.HasSuffix(file.Name(), ".json") {
			continue
		}

		info, err := file.Info()
		if err != nil {
			continue
		}

		reports = append(reports, map[string]interface{}{
			"name":     file.Name(),
			"size":     info.Size(),
			"mod_time": info.ModTime(),
		})
	}

	return reports, nil
}

func (s *Server) testConfig(configValue string) (map[string]interface{}, error) {
	if s.apiHandler == nil {
		return nil, fmt.Errorf("api handler is not configured")
	}

	return s.apiHandler.testConfig(context.Background(), strings.TrimSpace(configValue))
}

// Helper function to parse stats from markdown
func parseStatsFromMarkdown(content string) map[string]interface{} {
	stats := make(map[string]interface{})

	// Simple parsing - in a real implementation, use a proper markdown parser
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "| ") {
			// Parse table row
			parts := strings.Split(line, "|")
			if len(parts) >= 3 {
				key := strings.TrimSpace(parts[1])
				value := strings.TrimSpace(parts[2])
				stats[key] = value
			}
		}
	}

	return stats
}

// RunServer runs the web server
func RunServer(host string, port int, paths config.Paths) error {
	cfg := ServerConfig{
		Host:   host,
		Port:   port,
		Paths:  paths,
		Logger: logging.GetGlobalLogger(),
	}

	server := NewServer(cfg)

	// Update last update time periodically
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				server.UpdateLastUpdate()
			case <-server.stopChan:
				return
			}
		}
	}()

	return server.Start()
}
