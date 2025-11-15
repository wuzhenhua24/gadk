package main

import (
	"context"
	"log"
	"os"

	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/cmd/launcher/adk"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/server/restapi/services"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
	"google.golang.org/genai"
)

func main() {
	ctx := context.Background()

	// Get API key from environment variable
	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		log.Fatal("GOOGLE_API_KEY environment variable is required")
	}

	// Create Gemini model
	model, err := gemini.NewModel(ctx, "gemini-2.0-flash-exp", &genai.ClientConfig{
		APIKey: apiKey,
	})
	if err != nil {
		log.Fatalf("Failed to create model: %v", err)
	}

	// Create agent with tools
	agent, err := llmagent.New(llmagent.Config{
		Name:        "hello_time_agent",
		Model:       model,
		Description: "A helpful assistant that can tell the current time in a specified city and search for information.",
		Instruction: "You are a helpful assistant that tells the current time in a city and can search Google for information. Be concise and friendly in your responses.",
		Tools: []tool.Tool{
			geminitool.GoogleSearch{},
		},
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	// Configure the ADK launcher
	config := &adk.Config{
		AgentLoader: services.NewSingleAgentLoader(agent),
	}

	// Launch the agent server
	log.Println("Starting ADK agent server...")
	log.Println("Agent: hello_time_agent")
	log.Println("Model: gemini-2.0-flash-exp")
	log.Println("Visit http://localhost:8080 to interact with the agent")

	if err := full.Run(ctx, config); err != nil {
		log.Fatalf("Failed to run agent: %v", err)
	}
}
