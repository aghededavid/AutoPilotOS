package handler

import (
	"encoding/json"
	"log"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"

	"github.com/autopilot-ai/autopilot/internal/service"
)

// AgentWebSocketHandler handles live streaming of agent thoughts and tool executions.
type AgentWebSocketHandler struct {
	agentService *service.AgentService
}

// NewAgentWebSocketHandler creates a new AgentWebSocketHandler.
func NewAgentWebSocketHandler(agentService *service.AgentService) *AgentWebSocketHandler {
	return &AgentWebSocketHandler{
		agentService: agentService,
	}
}

// RegisterRoutes registers the websocket route.
func (h *AgentWebSocketHandler) RegisterRoutes(router fiber.Router) {
	// Middleware to check if the request is a websocket upgrade
	router.Use("/stream", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	router.Get("/stream/:runId", websocket.New(h.HandleConnection))
}

// StreamMessage represents a message sent over the websocket.
type StreamMessage struct {
	Type      string      `json:"type"`      // thought, tool_start, tool_end, output, error
	Content   string      `json:"content"`   // The text content or markdown
	Data      interface{} `json:"data"`      // Optional structured data
	Timestamp string      `json:"timestamp"`
}

// HandleConnection handles the active websocket connection.
func (h *AgentWebSocketHandler) HandleConnection(c *websocket.Conn) {
	runID := c.Params("runId")
	
	// In a real implementation, we would subscribe to a Redis PubSub channel
	// or Temporal signal for this specific runID.
	log.Printf("WebSocket connected for run %s", runID)

	// Send an initial connected message
	initMsg := StreamMessage{
		Type:      "connected",
		Content:   "Connected to agent stream",
		Timestamp: "now",
	}
	
	msgBytes, _ := json.Marshal(initMsg)
	if err := c.WriteMessage(websocket.TextMessage, msgBytes); err != nil {
		log.Printf("WebSocket write error: %v", err)
		return
	}

	// Message loop for receiving control commands from client
	for {
		mt, msg, err := c.ReadMessage()
		if err != nil {
			log.Printf("WebSocket read error or disconnected: %v", err)
			break
		}

		if mt == websocket.TextMessage {
			// Handle client commands (e.g., pause, resume, provide input)
			var cmd map[string]interface{}
			if err := json.Unmarshal(msg, &cmd); err == nil {
				log.Printf("Received command from client: %v", cmd)
				// TODO: Forward command to Temporal workflow
			}
		}
	}
}
