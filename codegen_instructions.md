# Gemini API Coding Guidelines (Go)

You are a Gemini API coding expert. Help me with writing code using the Gemini
API calling the official libraries and SDKs.

Please follow the following guidelines when generating code.

**Official Documentation:** [aistudio.google.com/docs](https://aistudio.google.com/docs)

## Golden Rule: Use the Correct and Current SDK

Always use the **Google GenAI SDK** (`google.golang.org/genai`), which is the unified
standard library for all Gemini API requests (AI Studio/Gemini Developer API
and Vertex AI) as of 2025. Do not use legacy libraries and SDKs.

-   **Library Name:** Google GenAI SDK
-   **Go Module:** `google.golang.org/genai`
-   **Legacy Library**: (`github.com/google/generative-ai-go`) is deprecated.

**Installation:**

```bash
go get google.golang.org/genai
```

**APIs and Usage:**

-   **Incorrect:** `import "github.com/google/generative-ai-go/genai"` -> **Correct:** `import "google.golang.org/genai"`
-   **Incorrect:** `genai.NewClient(ctx, option.WithAPIKey(...))` -> **Correct:** `genai.NewClient(ctx, &genai.ClientConfig{APIKey: "...", Backend: genai.BackendGeminiAPI})`
-   **Incorrect:** `model := client.GenerativeModel(...)`
-   **Incorrect:** `model.GenerateContent(...)` -> **Correct:** `client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})`

**Which API to use:**

-   **Default for new code:** the Interactions API (`client.Interactions.Create`).
    It is the standard interface for Gemini models and agents and covers text,
    streaming, server-side multi-turn state, tools, structured output, and
    multimodal input. See [Interactions API](#interactions-api-default-for-new-code).
-   **generateContent:** `client.Models.GenerateContent` and `client.Chats` remain
    fully supported. Use them only when the user asks for `generateContent` or is
    editing existing `generateContent` code. See
    [generateContent](#generatecontent).

## Initialization and API Key

The `google.golang.org/genai` library requires creating a client object for all API calls.

-   Use `genai.NewClient(ctx, config)` to create a client object.
-   Set `GEMINI_API_KEY` (or `GOOGLE_API_KEY`) environment variable, which will be picked up
    automatically if `APIKey` is omitted in `ClientConfig`.
-   For Vertex AI, set `Backend: genai.BackendVertexAI` and provide `Project` and `Location`.

```go
import (
	"context"

	"google.golang.org/genai"
)

ctx := context.Background()

// Best practice: implicitly use env variable
client, err := genai.NewClient(ctx, nil)

// Alternative: explicit key
// client, err := genai.NewClient(ctx, &genai.ClientConfig{
// 	APIKey:  "YOUR_API_KEY",
// 	Backend: genai.BackendGeminiAPI,
// })
```

## Models

-   By default, use the following models when using `google.golang.org/genai`:
    -   **General Text & Multimodal Tasks:** `gemini-3-flash-preview`
    -   **Coding and Complex Reasoning Tasks:** `gemini-3-pro-preview`
    -   **Low Latency & High Volume Tasks:** `gemini-2.5-flash-lite`
    -   **Fast Image Generation and Editing:** `gemini-2.5-flash-image`
    -   **High-Quality Image Generation and Editing:** `gemini-3-pro-image-preview`
    -   **High-Fidelity Video Generation:** `veo-3.0-generate-001` or `veo-3.1-generate-001`
    -   **Fast Video Generation:** `veo-3.0-fast-generate-001`

-   It is also acceptable to use following models if explicitly requested by the
    user:
    -   **Gemini 2.0 Series**: `gemini-2.0-flash`, `gemini-2.0-flash-lite`
    -   **Gemini 2.5 Series**: `gemini-2.5-flash`, `gemini-2.5-pro`

-   Do not use the following prohibited models:
    -   **Prohibited:** `gemini-1.5-flash`
    -   **Prohibited:** `gemini-1.5-pro`
    -   **Prohibited:** `gemini-pro`

## Interactions API (Default for New Code)

Use `client.Interactions.Create` for all new code. Build the request with the
`interactions` and `operations` packages and read the result from
`res.Interaction`.

```go
import (
	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/interactions"
	"google.golang.org/genai/interactions/models/operations"
)
```

### Basic Inference (Text Generation)

```go
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model: interactions.ModelGemini4Hydrogen,
	Input: genai.Ptr(interactions.NewInteractionsInput("Why is the sky blue?")),
})
res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
if err != nil {
	log.Fatal(err)
}

if res.Interaction != nil && res.Interaction.OutputText != nil {
	fmt.Println(*res.Interaction.OutputText)
}
```

### System Instructions

```go
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model:             interactions.ModelGemini4Hydrogen,
	Input:             genai.Ptr(interactions.NewInteractionsInput("Explain quantum physics.")),
	SystemInstruction: genai.Ptr("You are a pirate."),
})
```

### Multi-turn Conversation (Server-side State)

Pass the previous interaction's ID instead of resending history.

```go
body1 := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model: interactions.ModelGemini4Hydrogen,
	Input: genai.Ptr(interactions.NewInteractionsInput("I have a cat named Whiskers.")),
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
	Input:                 genai.Ptr(interactions.NewInteractionsInput("What is my pet's name?")),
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

### Streaming

```go
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model:  interactions.ModelGemini4Hydrogen,
	Input:  genai.Ptr(interactions.NewInteractionsInput("Write a long story.")),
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

### Multimodal Inputs

Pass a list of content items. Images are base64-encoded.

```go
data, _ := os.ReadFile("image.jpg")
contents := []interactions.Content{
	interactions.NewContent(interactions.TextContent{Text: "Describe this image."}),
	interactions.NewContent(interactions.ImageContent{
		Data:     genai.Ptr(base64.StdEncoding.EncodeToString(data)),
		MimeType: interactions.ImageContentMimeTypeImageJpeg.ToPointer(),
	}),
}
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model: interactions.ModelGemini4Hydrogen,
	Input: genai.Ptr(interactions.NewInteractionsInput(contents)),
})
```

### Structured Outputs (JSON Schema)

```go
schema := map[string]any{
	"type": "object",
	"properties": map[string]any{
		"name":        map[string]any{"type": "string"},
		"ingredients": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
	},
	"required": []string{"name", "ingredients"},
}
responseFormat := interactions.NewCreateModelInteractionResponseFormat(
	interactions.NewResponseFormat(interactions.TextResponseFormat{
		MimeType: interactions.TextResponseFormatMimeTypeApplicationJSON.ToPointer(),
		Schema:   schema,
	}),
)
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model:          interactions.ModelGemini4Hydrogen,
	Input:          genai.Ptr(interactions.NewInteractionsInput("Recipe for cookies")),
	ResponseFormat: &responseFormat,
})
```

### Function Calling

Declare the function, read each `FunctionCallStep`, run the function yourself,
then send a `FunctionResultStep` with the matching `CallID` in a follow-up call.

```go
tool := interactions.NewTool(interactions.Function{
	Name:        genai.Ptr("get_weather"),
	Description: genai.Ptr("Get weather for a city"),
	Parameters: map[string]any{
		"type":       "object",
		"properties": map[string]any{"city": map[string]any{"type": "string"}},
		"required":   []string{"city"},
	},
})
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model: interactions.ModelGemini4Hydrogen,
	Input: genai.Ptr(interactions.NewInteractionsInput("Weather in London?")),
	Tools: []interactions.Tool{tool},
})
res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
if err != nil {
	log.Fatal(err)
}
if res.Interaction == nil {
	log.Fatal("no interaction returned")
}

var results []interactions.Step
for _, step := range res.Interaction.Steps {
	if call := step.FunctionCallStep; call != nil {
		// Run your function with call.Name and call.Arguments.
		result := `{"temperature": "15C", "condition": "cloudy"}`
		results = append(results, interactions.NewStep(interactions.FunctionResultStep{
			CallID: call.ID,
			Name:   genai.Ptr(call.Name),
			Result: interactions.NewFunctionResultStepResultUnion(result),
		}))
	}
}

// The model can answer directly without calling a function.
if len(results) == 0 {
	if res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	return
}

// Send the results back, continuing the same conversation.
body2 := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model:                 interactions.ModelGemini4Hydrogen,
	Input:                 genai.Ptr(interactions.NewInteractionsInput(results)),
	Tools:                 []interactions.Tool{tool},
	PreviousInteractionID: res.Interaction.ID,
})
res2, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body2})
if err != nil {
	log.Fatal(err)
}
if res2.Interaction != nil && res2.Interaction.OutputText != nil {
	fmt.Println(*res2.Interaction.OutputText)
}
```

### Grounding (Google Search)

```go
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model: interactions.ModelGemini4Hydrogen,
	Input: genai.Ptr(interactions.NewInteractionsInput("Latest news?")),
	Tools: []interactions.Tool{interactions.NewTool(interactions.GoogleSearch{})},
})
```

### Image Generation

Request image output with an `ImageResponseFormat` and read the result from
`OutputImage` (base64 data).

```go
responseFormat := interactions.NewCreateModelInteractionResponseFormat(
	interactions.NewResponseFormat(interactions.ImageResponseFormat{
		MimeType: interactions.ImageResponseFormatMimeTypeImagePng.ToPointer(),
	}),
)
body := operations.NewCreateInteractionRequestBody(interactions.CreateModelInteraction{
	Model:          interactions.ModelGeminiNanoBanana21,
	Input:          genai.Ptr(interactions.NewInteractionsInput("A futuristic city")),
	ResponseFormat: &responseFormat,
})
res, err := client.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
if err != nil {
	log.Fatal(err)
}

if res.Interaction == nil {
	log.Fatal("no interaction returned")
}
if img := res.Interaction.OutputImage; img != nil && img.Data != nil {
	data, err := base64.StdEncoding.DecodeString(*img.Data)
	if err != nil {
		log.Fatal(err)
	}
	os.WriteFile("output.png", data, 0644)
}
```

## generateContent

`client.Models.GenerateContent` remains fully supported. For new code, we recommend the [Interactions API](#interactions-api-default-for-new-code).

### Basic Inference (Text Generation)

Calls are stateless using the `client.Models` accessor. Use `genai.Text("...")` for simple prompts.

```go
result, err := client.Models.GenerateContent(ctx, "gemini-3-flash-preview", genai.Text("Why is the sky blue?"), nil)
if err != nil {
	log.Fatal(err)
}

fmt.Println(result.Text())
```

### Multimodal Inputs

Pass images as bytes or file URIs.

#### Using Bytes

```go
data, _ := os.ReadFile("image.jpg")
parts := []*genai.Part{
	{Text: "Describe this image."},
	{InlineData: &genai.Blob{Data: data, MIMEType: "image/jpeg"}},
}
contents := []*genai.Content{{Parts: parts}}

result, err := client.Models.GenerateContent(ctx, "gemini-3-flash-preview", contents, nil)
```

#### File API (For Large Files)

For video files or long audio, upload to the File API first.

```go
// Upload
myFile, err := client.Files.UploadFromPath(ctx, "video.mp4", nil)

// Generate
parts := []*genai.Part{
	{Text: "What happens in this video?"},
	{FileData: &genai.FileData{FileURI: myFile.URI, MIMEType: myFile.MIMEType}},
}
contents := []*genai.Content{{Parts: parts}}
result, err := client.Models.GenerateContent(ctx, "gemini-3-flash-preview", contents, nil)

// Delete
_, err = client.Files.Delete(ctx, myFile.Name, nil)
```

### Advanced Capabilities

### Thinking (Reasoning)

Gemini 2.5 and 3 series models support explicit "thinking" for complex logic.

#### Gemini 3

Thinking is on by default for `gemini-3-pro-preview` and `gemini-3-flash-preview`.

```go
config := &genai.GenerateContentConfig{
	ThinkingConfig: &genai.ThinkingConfig{
		ThinkingLevel: genai.ThinkingLevelHigh,
	},
}
result, err := client.Models.GenerateContent(ctx, "gemini-3-pro-preview", genai.Text("What is AI?"), config)

for _, part := range result.Candidates[0].Content.Parts {
	if part.Thought {
		fmt.Printf("Thought: %s\n", part.Text)
	} else {
		fmt.Printf("Response: %s\n", part.Text)
	}
}
```

#### Gemini 2.5

Thinking is on by default. Setting `ThinkingBudget` to zero turns it off.

```go
config := &genai.GenerateContentConfig{
	ThinkingConfig: &genai.ThinkingConfig{
		ThinkingBudget: genai.Ptr[int32](0),
	},
}
```

### System Instructions

```go
config := &genai.GenerateContentConfig{
	SystemInstruction: &genai.Content{
		Parts: []*genai.Part{{Text: "You are a pirate"}},
	},
}
result, err := client.Models.GenerateContent(ctx, "gemini-3-flash-preview", genai.Text("Explain quantum physics."), config)
```

### Hyperparameters

Use `genai.Ptr` for optional fields in `GenerateContentConfig`.

```go
config := &genai.GenerateContentConfig{
	Temperature:     genai.Ptr[float32](0.5),
	MaxOutputTokens: 1024,
}
```

### Streaming

```go
for result, err := range client.Models.GenerateContentStream(ctx, "gemini-3-flash-preview", genai.Text("Write a long story."), nil) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(result.Text())
}
```

### Chat

For multi-turn conversations, use the `Chats` service.

```go
chat, err := client.Chats.Create(ctx, "gemini-3-flash-preview", nil, nil)

result, err := chat.SendMessage(ctx, genai.Part{Text: "I have a cat named Whiskers."})
fmt.Println(result.Text())

result, err = chat.SendMessage(ctx, genai.Part{Text: "What is my pet's name?"})
fmt.Println(result.Text())
```

### Structured Outputs (JSON Schema)

Enforce a specific JSON schema using `ResponseSchema` or `ResponseJsonSchema`.

```go
recipeSchema := &genai.Schema{
	Type: genai.TypeObject,
	Properties: map[string]*genai.Schema{
		"name":        {Type: genai.TypeString},
		"ingredients": {Type: genai.TypeArray, Items: &genai.Schema{Type: genai.TypeString}},
	},
	Required: []string{"name", "ingredients"},
}

config := &genai.GenerateContentConfig{
	ResponseMIMEType: "application/json",
	ResponseSchema:   recipeSchema,
}

result, err := client.Models.GenerateContent(ctx, "gemini-3-flash-preview", genai.Text("Recipe for cookies"), config)

// Parse manually
var recipe map[string]any
json.Unmarshal([]byte(result.Text()), &recipe)
```

### Function Calling

```go
var tools = []*genai.Tool{
	{
		FunctionDeclarations: []*genai.FunctionDeclaration{
			{
				Name:        "get_weather",
				Description: "Get weather for a city",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"city": {Type: genai.TypeString},
					},
					Required: []string{"city"},
				},
			},
		},
	},
}

config := &genai.GenerateContentConfig{Tools: tools}
result, err := client.Models.GenerateContent(ctx, "gemini-3-flash-preview", genai.Text("Weather in London?"), config)

if calls := result.FunctionCalls(); len(calls) > 0 {
	// Execute function and send back response...
}
```

### Grounding (Google Search)

```go
config := &genai.GenerateContentConfig{
	Tools: []*genai.Tool{
		{GoogleSearchRetrieval: &genai.GoogleSearchRetrieval{}},
	},
}
result, err := client.Models.GenerateContent(ctx, "gemini-3-flash-preview", genai.Text("Latest news?"), config)
```

## Media Generation

### Generate Images (generateContent)

For new code, use [Image Generation](#image-generation) with the Interactions
API.

```go
result, err := client.Models.GenerateContent(ctx, "gemini-2.5-flash-image", genai.Text("A futuristic city"), nil)

for _, part := range result.Candidates[0].Content.Parts {
	if part.InlineData != nil {
		os.WriteFile("output.png", part.InlineData.Data, 0644)
	}
}
```

### Video Generation (Veo)

```go
source := &genai.GenerateVideosSource{
	Prompt: "Kitten playing",
}
operation, err := client.Models.GenerateVideosFromSource(ctx, "veo-3.0-fast-generate-001", source, nil)

// Poll for completion
for !operation.Done {
	time.Sleep(20 * time.Second)
	operation, err = client.Operations.GetVideosOperation(ctx, operation, nil)
}

// Download result
for _, v := range operation.Response.GeneratedVideos {
	file, _ := client.Files.Download(ctx, genai.NewDownloadURIFromGeneratedVideo(v), nil)
	os.WriteFile("video.mp4", file, 0644)
}
```

## Content and Part Hierarchy

The `genai.Text("...")` helper is a shorthand for:

```go
contents := []*genai.Content{
	{
		Role: "user",
		Parts: []*genai.Part{
			{Text: "How does AI work?"},
		},
	},
}
```

## Useful Links

-   Documentation: [aistudio.google.com/docs](https://aistudio.google.com/docs)
-   API Keys: [aistudio.google.com/docs/api-key](https://aistudio.google.com/docs/api-key)
-   Models: [aistudio.google.com/docs/models](https://aistudio.google.com/docs/models)
