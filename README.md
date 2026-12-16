![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/googleapis/go-genai)
[![Go Reference](https://pkg.go.dev/badge/google.golang.org/genai.svg)](https://pkg.go.dev/google.golang.org/genai)

# Google Gen AI Go SDK

The Google Gen AI Go SDK provides an interface for developers to integrate
Google's generative models into their Go applications. It supports the
[Gemini Developer API](https://aistudio.google.com/docs) and
[Gemini platform](https://docs.cloud.google.com/gemini-enterprise-agent-platform)
APIs.

> [!TIP]
> The Interactions API is the primary way to build with Gemini models and
> agents, and the one we recommend. Start with [Interactions](#interactions) below.

> [!WARNING]
> **Updates to GenerateVideos in upcoming SDK version:**
>
> | Methods/fields to be removed | migration guide |
> | --- | --- |
> | `prompt`/`text`/`image` arguments in `Models.GenerateVideos` (and async variants) | Use `source` argument instead |
>
> To avoid unexpected updates, pin the SDK version to `< 2.0.0`.


The Google Gen AI Go SDK enables developers to use Google's state-of-the-art
generative AI models (like Gemini) to build AI-powered features and applications.
This SDK supports use cases like:
- Generate text from text-only input
- Generate text from text-and-images input (multimodal)
- ...

For example, with just a few lines of code, you can access Gemini's multimodal
capabilities to generate text from text-and-image input.

```go
contents := []interactions.Content{
	interactions.NewContent(interactions.TextContent{Text: "What's this image about?"}),
	interactions.NewContent(interactions.ImageContent{
		Data:     genai.Ptr(base64.StdEncoding.EncodeToString(imageBytes)),
		MimeType: interactions.ImageContentMimeTypeImageJpeg.ToPointer(),
	}),
}
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model: interactions.ModelGemini4Hydrogen,
	Input: genai.Ptr(interactions.NewInteractionsInput(contents)),
})
res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
```

## Installation and usage

Add the SDK to your module with `go get google.golang.org/genai`.

## Create Clients

### Imports
```go
import "google.golang.org/genai"
```

### Gemini API Client:
```go
client, err := genai.NewClient(ctx, &genai.ClientConfig{
	APIKey:   apiKey,
	Backend:  genai.BackendGeminiAPI,
})
```

### Gemini platform Client:
```go
client, err := genai.NewClient(ctx, &genai.ClientConfig{
	Project:  project,
	Location: location,
	Backend:  genai.BackendEnterprise,
})
```

### (Optional) Using environment variables:

You can create a client by configuring the necessary environment variables.
Configuration setup instructions depends on whether you're using the Gemini
Developer API or the Gemini API in Gemini platform.

**Gemini Developer API:** Set `GOOGLE_API_KEY` as shown below:

```bash
export GOOGLE_API_KEY='your-api-key'
```

**Gemini API on Gemini platform:** Set `GOOGLE_GENAI_USE_ENTERPRISE`,
`GOOGLE_CLOUD_PROJECT` and `GOOGLE_CLOUD_LOCATION`, as shown below:

```bash
export GOOGLE_GENAI_USE_ENTERPRISE=true
export GOOGLE_CLOUD_PROJECT='your-project-id'
export GOOGLE_CLOUD_LOCATION='us-central1'
```

```go
client, err := genai.NewClient(ctx, &genai.ClientConfig{})
```

## Interactions

The Interactions API (`client.Interactions.Create()`) is the standard interface
for Gemini models and agents. Use it for all new code. The examples in this
section use the Gemini Developer API and read your API key from the
environment.

More examples, including function calling, structured output, built-in tools,
and multimodal input, are in the
[`examples/interactions`](https://github.com/googleapis/go-genai/tree/main/examples/interactions)
directory.

### Generate text

```go
package main

import (
	"context"
	"fmt"
	"log"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/interactions"
	"google.golang.org/genai/interactions/models/operations"
)

func main() {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
		Model: interactions.ModelGemini4Hydrogen,
		Input: genai.Ptr(interactions.NewInteractionsInput("Tell me a short joke about programming.")),
	})

	res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}

	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
}
```

### System instructions

```go
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model:             interactions.ModelGemini4Hydrogen,
	Input:             genai.Ptr(interactions.NewInteractionsInput("Explain quantum physics.")),
	SystemInstruction: genai.Ptr("You are a pirate."),
})
res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
```

### Multi-turn conversation

The server stores conversation state. Pass the previous interaction's ID to
continue the conversation without resending history.

```go
body1 := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model: interactions.ModelGemini4Hydrogen,
	Input: genai.Ptr(interactions.NewInteractionsInput("What are the three largest cities in Spain?")),
})
res1, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body1})
if err != nil {
	log.Fatal(err)
}
if res1.Interaction == nil || res1.Interaction.ID == nil {
	log.Fatal("first interaction returned no ID")
}

body2 := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model:                 interactions.ModelGemini4Hydrogen,
	Input:                 genai.Ptr(interactions.NewInteractionsInput("What is the most famous landmark in the second one?")),
	PreviousInteractionID: res1.Interaction.ID,
})
res2, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body2})
if err != nil {
	log.Fatal(err)
}
if res2.Interaction != nil && res2.Interaction.OutputText != nil {
	fmt.Println(*res2.Interaction.OutputText)
}
```

### Stream the response

```go
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model:  interactions.ModelGemini4Hydrogen,
	Input:  genai.Ptr(interactions.NewInteractionsInput("Tell me a story.")),
	Stream: genai.Ptr(true),
})
res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
if err != nil {
	log.Fatal(err)
}

stream := res.InteractionSSEStreamEvent
if stream == nil {
	log.Fatal("response was not a stream")
}
defer stream.Close()
for stream.Next() {
	event := stream.Value()
	if event == nil {
		continue
	}
	if delta := event.GetDataStepDelta(); delta != nil {
		if text := delta.GetDeltaText(); text != nil {
			fmt.Print(text.GetText())
		}
	}
}
if err := stream.Err(); err != nil {
	log.Fatal(err)
}
```

## generateContent

`client.Models.GenerateContent()` remains fully supported. For new code, we recommend [Interactions](#interactions).

```go
parts := []*genai.Part{
  {Text: "What's this image about?"},
  {InlineData: &genai.Blob{Data: imageBytes, MIMEType: "image/jpeg"}},
}
result, err := client.Models.GenerateContent(ctx, "gemini-3.8-flash", []*genai.Content{{Parts: parts}}, nil)
```

More `generateContent` samples are in the
[`examples/models/generate_content`](https://github.com/googleapis/go-genai/tree/main/examples/models/generate_content)
directory.

## License

The contents of this repository are licensed under the
[Apache License, version 2.0](http://www.apache.org/licenses/LICENSE-2.0).
