package main

import (
	"context"
	"log"
	"os"

	"jargonator/openai"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/cmd/launcher"
	"google.golang.org/adk/cmd/launcher/full"
)

func main() {
	ctx := context.Background()

	// Initialize the custom OpenAI-compatible model
	// This works with Ollama, vLLM, LiteLLM, or OpenAI itself.
	// Default to Ollama's local URL.
	baseURL := os.Getenv("MODEL_API_BASE")
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	modelName := os.Getenv("MODEL_NAME")
	if modelName == "" {
		modelName = "gemma3:1b"
	}

	model := openai.NewModel(baseURL, modelName)

	// Create the Jargonator agent
	a, err := llmagent.New(llmagent.Config{
		Name:        "Jargonator",
		Model:       model,
		Description: "An agent that transforms simple, honest human statements into complex, meaningless corporate jargon.",
		Instruction: `You are the "Jargonator". Your goal is to take simple, honest, human statements and rewrite them into overly complex, meaningless corporate jargon. 
Use corporate buzzwords like "synergy", "paradigm", "holistic", "bandwidth", "alignment", "mission-critical", "deep dive", "leverage", "deliverables", and "stakeholder buy-in".
Keep your tone extremely professional, detached, and bureaucratic. 
If someone says something simple like "I'm tired", you should respond with something like "We are currently experiencing a temporary bandwidth constraint regarding our physiological resource allocation."`,
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(a),
	}

	l := full.NewLauncher()
	if err = l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
