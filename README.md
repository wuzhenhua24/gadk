# Go ADK Agent Demo

A simple demo application built with Google's Agent Development Kit (ADK) for Go. This agent can tell the current time in specified cities and search for information using Google Search.

## What is ADK?

The Agent Development Kit (ADK) is an open-source, code-first toolkit from Google for building, evaluating, and deploying sophisticated AI agents with flexibility and control. It applies traditional software development principles to AI agent creation.

## Features

- Built with Google's ADK for Go
- Uses Gemini 2.0 Flash model
- Integrated Google Search tool
- REST API server for agent interaction
- Simple and extensible architecture

## Prerequisites

- Go 1.21 or higher
- Google API Key (from [Google AI Studio](https://makersuite.google.com/app/apikey))

## Installation

1. Clone this repository:
```bash
git clone https://github.com/wuzhenhua24/gadk.git
cd gadk
```

2. Install dependencies:
```bash
go mod download
```

3. Configure environment variables:
```bash
cp .env.example .env
# Edit .env and add your GOOGLE_API_KEY
```

## Usage

### Running the Agent

```bash
# Make sure your .env file is configured with GOOGLE_API_KEY
go run main.go
```

The agent server will start on `http://localhost:8080`

### Interacting with the Agent

You can interact with the agent through:

1. **Web Browser**: Visit `http://localhost:8080`
2. **API Calls**: Send requests to the REST API endpoints
3. **Command Line**: Use tools like curl or httpie

Example API request:
```bash
curl -X POST http://localhost:8080/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{
    "message": "What time is it in Tokyo?"
  }'
```

## Project Structure

```
.
├── main.go           # Main application entry point
├── go.mod            # Go module dependencies
├── .env.example      # Environment variable template
├── .gitignore        # Git ignore rules
└── README.md         # This file
```

## Configuration

The agent can be configured by modifying `main.go`:

- **Agent Name**: Change the `Name` field in `llmagent.Config`
- **Model**: Update the model name (e.g., "gemini-2.0-flash-exp", "gemini-pro")
- **Description**: Customize the agent's description
- **Instructions**: Modify the system prompt
- **Tools**: Add or remove tools from the `Tools` array

## Available Tools

Currently integrated tools:

- **Google Search**: Allows the agent to search the web for information

You can add more tools from the ADK toolkit or create custom tools.

## Resources

- [ADK Documentation](https://google.github.io/adk-docs/)
- [ADK Go Repository](https://github.com/google/adk-go)
- [ADK Samples](https://github.com/google/adk-samples)
- [Get Started Guide](https://google.github.io/adk-docs/get-started/go/)

## License

This project is a demo application for educational purposes.

## Contributing

Feel free to submit issues and enhancement requests!
