// Copyright 2024 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package genai

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	"google.golang.org/genai/interactions"
	"google.golang.org/genai/interactions/models/components"

	"cloud.google.com/go/auth"
	"cloud.google.com/go/auth/credentials"
	"cloud.google.com/go/auth/httptransport"
)

// Client is the GenAI client. It provides access to the various GenAI services.
type Client struct {
	clientConfig ClientConfig
	// Models provides access to the Models service.
	Models *Models
	// Live provides access to the Live service.
	Live *Live
	// Caches provides access to the Caches service.
	Caches *Caches
	// Chats provides util functions for creating a new chat session.
	Chats *Chats
	// Files provides access to the Files service.
	Files *Files
	// Operations provides access to long-running operations.
	Operations *Operations
	// FileSearchStores provides access to the File Search Stores service.
	FileSearchStores *FileSearchStores
	// Batches provides access to the Batch service.
	Batches *Batches
	// Tunings provides access to the Tunings service.
	Tunings *Tunings
	// Tokens provides access to the Tokens service.
	AuthTokens *Tokens

	// Interactions provides access to the Interactions service.
	Interactions *interactions.Interactions
	// Voices provides access to the Voices service.
	Voices *interactions.Voices
	// Decisions provides access to the Decisions service.
	Decisions *interactions.Decisions
	// Webhooks provides access to the Webhooks service.
	Webhooks *interactions.Webhooks
	// Agents provides access to the Agents service.
	//
	// Experimental: This field is experimental and may change in future versions.
	Agents *interactions.Agents
	// Credentials provides access to the Credentials service.
	//
	// Experimental: This field is experimental and may change in future versions.
	Credentials *interactions.Credentials
	// Environments provides access to the Environments service.
	//
	// Experimental: This field is experimental and may change in future versions.
	Environments *interactions.Environments
}

// Backend is the GenAI backend to use for the client.
type Backend int

const (
	// BackendUnspecified causes the backend determined automatically. If the
	// GOOGLE_GENAI_USE_VERTEXAI environment variable is set to "1" or "true", then
	// the backend is BackendVertexAI. Otherwise, if GOOGLE_GENAI_USE_VERTEXAI
	// is unset or set to any other value, then BackendGeminiAPI is used.  Explicitly
	// setting the backend in ClientConfig overrides the environment variable.
	BackendUnspecified Backend = iota
	// BackendGeminiAPI is the Gemini API backend.
	BackendGeminiAPI
	// BackendVertexAI is the Vertex AI backend.
	BackendVertexAI
	// BackendEnterprise is the Gemini platform backend.
	BackendEnterprise
)

// The Stringer interface for Backend.
func (t Backend) String() string {
	switch t {
	case BackendGeminiAPI:
		return "BackendGeminiAPI"
	case BackendVertexAI:
		return "BackendVertexAI"
	default:
		return "BackendUnspecified"
	}
}

var multiRegionalLocations = map[string]bool{
	"us": true,
	"eu": true,
}

// ClientConfig is the configuration for the GenAI client.
type ClientConfig struct {
	// Optional. API Key for GenAI. Required for BackendGeminiAPI.
	// Can also be set via the GOOGLE_API_KEY or GEMINI_API_KEY environment variable.
	// Get a Gemini API key: https://aistudio.google.com/docs/api-key
	APIKey string

	// Optional. Backend for GenAI. See Backend constants. Defaults to BackendGeminiAPI unless explicitly set to BackendVertexAI,
	// or the environment variable GOOGLE_GENAI_USE_VERTEXAI is set to "1" or "true".
	Backend Backend

	// Optional. GCP Project ID for Vertex AI. Required for BackendVertexAI.
	// Can also be set via the GOOGLE_CLOUD_PROJECT environment variable.
	// Find your Project ID: https://cloud.google.com/resource-manager/docs/creating-managing-projects#identifying_projects
	Project string

	// Optional. GCP Location/Region for Vertex AI. Required for BackendVertexAI.
	// Can also be set via the GOOGLE_CLOUD_LOCATION or GOOGLE_CLOUD_REGION environment variable.
	// Generative AI locations: https://cloud.google.com/vertex-ai/generative-ai/docs/learn/locations.
	Location string

	// Optional. Google credentials.  If not specified, [Application Default Credentials] will be used.
	//
	// [Application Default Credentials]: https://developers.google.com/accounts/docs/application-default-credentials
	Credentials *auth.Credentials

	// Optional HTTP client to use. If nil, a default client will be created.
	// The default client does not forward the API key on a redirect to
	// another domain, and the default client built for Vertex AI credentials
	// does not follow such a redirect at all, since its transport would sign
	// the redirected request again; a supplied client is used as given,
	// including its redirect policy.
	// For Vertex AI, this client must handle authentication appropriately.
	// Otherwise, call [UseDefaultCredentials] convenience method to add default credentials to the
	// client.
	HTTPClient *http.Client

	// Optional HTTP options to override.
	HTTPOptions HTTPOptions

	envVarProvider func() map[string]string
}

func defaultEnvVarProvider() map[string]string {
	vars := make(map[string]string)
	if v, ok := os.LookupEnv("GOOGLE_GENAI_USE_ENTERPRISE"); ok {
		vars["GOOGLE_GENAI_USE_ENTERPRISE"] = v
	}
	if v, ok := os.LookupEnv("GOOGLE_GENAI_USE_VERTEXAI"); ok {
		vars["GOOGLE_GENAI_USE_VERTEXAI"] = v
	}
	if v, ok := os.LookupEnv("GOOGLE_API_KEY"); ok {
		vars["GOOGLE_API_KEY"] = v
	}
	if v, ok := os.LookupEnv("GEMINI_API_KEY"); ok {
		vars["GEMINI_API_KEY"] = v
	}
	if v, ok := os.LookupEnv("GOOGLE_CLOUD_PROJECT"); ok {
		vars["GOOGLE_CLOUD_PROJECT"] = v
	}
	if v, ok := os.LookupEnv("GOOGLE_CLOUD_LOCATION"); ok {
		vars["GOOGLE_CLOUD_LOCATION"] = v
	}
	if v, ok := os.LookupEnv("GOOGLE_CLOUD_REGION"); ok {
		vars["GOOGLE_CLOUD_REGION"] = v
	}
	if v, ok := os.LookupEnv("GOOGLE_GEMINI_BASE_URL"); ok {
		vars["GOOGLE_GEMINI_BASE_URL"] = v
	}
	if v, ok := os.LookupEnv("GOOGLE_VERTEX_BASE_URL"); ok {
		vars["GOOGLE_VERTEX_BASE_URL"] = v
	}
	if v, ok := os.LookupEnv("GOOGLE_GENAI_API_VERSION"); ok {
		vars["GOOGLE_GENAI_API_VERSION"] = v
	}
	return vars
}

func getAPIKeyFromEnv(envVars map[string]string) string {
	googleAPIKey := envVars["GOOGLE_API_KEY"]
	geminiAPIKey := envVars["GEMINI_API_KEY"]
	if googleAPIKey != "" && geminiAPIKey != "" {
		log.Printf("Warning: Both GOOGLE_API_KEY and GEMINI_API_KEY are set. Using GOOGLE_API_KEY.")
	}
	if googleAPIKey != "" {
		return googleAPIKey
	}
	return geminiAPIKey
}

const googleAIAPIDefaultVersion = "v1"

// NewInternalAPIClient creates a new internal API client.
//
// You can configure the client by passing in a ClientConfig struct.
//
// If a nil ClientConfig is provided, the client will be configured using
// default settings and environment variables:
//
//   - Environment Variables for BackendGeminiAPI:
//
//   - GEMINI_API_KEY: Specifies the API key for the Gemini API.
//
//   - GOOGLE_API_KEY: Can also be used to specify the API key for the Gemini API.
//     If both GOOGLE_API_KEY and GEMINI_API_KEY are set, GOOGLE_API_KEY will be used.
//
//   - GOOGLE_GENAI_API_VERSION: Optional. Specifies the API version to use when
//     ClientConfig.HTTPOptions.APIVersion is not set.
//
//   - Environment Variables for BackendVertexAI:
//
//   - GOOGLE_GENAI_USE_VERTEXAI: Must be set to "1" or "true" to use the Vertex AI
//     backend.
//
//   - GOOGLE_CLOUD_PROJECT: Required. Specifies the GCP project ID.
//
//   - GOOGLE_CLOUD_LOCATION or GOOGLE_CLOUD_REGION: Required. Specifies the GCP
//     location/region.
//
//   - GOOGLE_GENAI_API_VERSION: Optional. Specifies the API version to use when
//     ClientConfig.HTTPOptions.APIVersion is not set.
//
// If using the Vertex AI backend and no credentials are provided in the
// ClientConfig, the client will attempt to use application default credentials.
func NewInternalAPIClient(ctx context.Context, cc *ClientConfig) (*InternalAPIClient, error) {
	if cc == nil {
		cc = &ClientConfig{}
	}

	if cc.envVarProvider == nil {
		cc.envVarProvider = defaultEnvVarProvider
	}
	envVars := cc.envVarProvider()

	if cc.Credentials != nil && cc.APIKey != "" {
		return nil, fmt.Errorf("credentials and API key are mutually exclusive in the client initializer. ClientConfig: %#v", cc)
	}

	if cc.Backend == BackendEnterprise {
		cc.Backend = BackendVertexAI
	}

	if cc.Backend == BackendUnspecified {
		vEnterprise, enterpriseOK := envVars["GOOGLE_GENAI_USE_ENTERPRISE"]
		vVertex, vertexOK := envVars["GOOGLE_GENAI_USE_VERTEXAI"]

		isEnterprise := enterpriseOK && (strings.ToLower(vEnterprise) == "1" || strings.ToLower(vEnterprise) == "true")

		isVertexAI := vertexOK && (strings.ToLower(vVertex) == "1" || strings.ToLower(vVertex) == "true")

		if enterpriseOK && vertexOK {
			if isEnterprise != isVertexAI {
				log.Println("Warning: Both GOOGLE_GENAI_USE_ENTERPRISE and GOOGLE_GENAI_USE_VERTEXAI are set with conflicting values. The value of GOOGLE_GENAI_USE_ENTERPRISE will be used.")
			}
		}

		if enterpriseOK {
			if isEnterprise {
				cc.Backend = BackendVertexAI
			} else {
				cc.Backend = BackendGeminiAPI
			}
		} else if vertexOK {
			if isVertexAI {
				cc.Backend = BackendVertexAI
			} else {
				cc.Backend = BackendGeminiAPI
			}
		} else {
			cc.Backend = BackendGeminiAPI
		}
	}

	// Retrieve implicitly set values from the environment.
	envAPIKey := getAPIKeyFromEnv(envVars)
	envProject := envVars["GOOGLE_CLOUD_PROJECT"]
	envLocation := ""
	if location, ok := envVars["GOOGLE_CLOUD_LOCATION"]; ok {
		envLocation = location
	} else if location, ok := envVars["GOOGLE_CLOUD_REGION"]; ok {
		envLocation = location
	}
	configAPIKey := cc.APIKey
	configProject := cc.Project
	configLocation := cc.Location
	if cc.APIKey == "" {
		cc.APIKey = envAPIKey
	}
	if cc.Project == "" {
		cc.Project = envProject
	}
	if cc.Location == "" {
		cc.Location = envLocation
	}

	if cc.Backend == BackendVertexAI {
		// Handle when to use Vertex AI in express mode (api key).
		// Explicit initializer arguments are already validated above.
		if cc.Credentials != nil && envAPIKey != "" {
			log.Println("Warning: The user provided Google Cloud credentials will take precedence over the API key from the environment variable.")
			cc.APIKey = ""
		} else if configAPIKey != "" && configProject == "" && configLocation == "" && (envProject != "" || envLocation != "") {
			// Explicit API key takes precedence over implicit project/location.
			log.Println("Warning: The user provided Vertex AI API key will take precedence over the project/location from the environment variables.")
			cc.Project = ""
			cc.Location = ""
		} else if (configProject != "" || configLocation != "") && configAPIKey == "" && envAPIKey != "" {
			// Explicit project/location takes precedence over implicit API key.
			log.Println("Warning: The user provided project/location will take precedence over the API key from the environment variable.")
			cc.APIKey = ""
		} else if configProject == "" && configLocation == "" && configAPIKey == "" && (envProject != "" || envLocation != "") && envAPIKey != "" {
			// Implicit project/location takes precedence over implicit API key.
			log.Println("Warning: The project/location from the environment variables will take precedence over the API key from the environment variable.")
			cc.APIKey = ""
		}

		// Resolve BaseURL early to determine if we have a custom base URL.
		baseURL := getBaseURL(cc.Backend, &cc.HTTPOptions, envVars)
		if baseURL != "" {
			cc.HTTPOptions.BaseURL = baseURL
		}

		// If no location, no API key, and no custom Base URL, default to global.
		if cc.Location == "" && cc.APIKey == "" && cc.HTTPOptions.BaseURL == "" {
			cc.Location = "global"
		}

		configHasSufficientAuth := (configProject != "" && configLocation != "") || configAPIKey != ""
		hasSufficientAuth := (cc.Project != "" && cc.Location != "") || cc.APIKey != ""
		hasCustomBaseURL := cc.HTTPOptions.BaseURL != ""

		if !hasSufficientAuth && !hasCustomBaseURL {
			return nil, fmt.Errorf("project/location or API key must be set when using Vertex AI backend. ClientConfig: %#v", cc)
		}

		// If we have a custom Base URL and NO standard auth, clear Project/Location to avoid prefixing.
		// If we have a custom Base URL (and it's not the default googleapis ones effectively, though here we just check if it overrides),
		// and we DON'T have sufficient auth (Project/Location or APIKey), assume the Base URL handles it (e.g. proxy) or the user knows what they are doing.
		// In this case, we clear Project and Location to avoid 'projects//locations//' path construction if they were partial.
		if hasCustomBaseURL && !configHasSufficientAuth {
			cc.Project = ""
			cc.Location = ""
		}

		// Set default BaseURL if still empty.
		if cc.HTTPOptions.BaseURL == "" {
			if cc.Location == "global" || cc.APIKey != "" {
				cc.HTTPOptions.BaseURL = "https://aiplatform.googleapis.com/"
			} else if multiRegionalLocations[cc.Location] {
				cc.HTTPOptions.BaseURL = fmt.Sprintf("https://aiplatform.%s.rep.googleapis.com/", cc.Location)
			} else {
				cc.HTTPOptions.BaseURL = fmt.Sprintf("https://%s-aiplatform.googleapis.com/", cc.Location)
			}
		}
	} else {
		// Mldev API
		// Resolve BaseURL for Gemini API
		baseURL := getBaseURL(cc.Backend, &cc.HTTPOptions, envVars)
		if baseURL != "" {
			cc.HTTPOptions.BaseURL = baseURL
		}
		if cc.HTTPOptions.BaseURL == "" {
			cc.HTTPOptions.BaseURL = "https://generativelanguage.googleapis.com/"
		}

		if cc.APIKey == "" {
			return nil, fmt.Errorf("api key is required for Google AI backend. ClientConfig: %#v.\nYou can get the API key from https://aistudio.google.com/docs/api-key", cc)
		}
		if configProject != "" || configLocation != "" {
			return nil, fmt.Errorf("project and location are not supported for Gemini API backend. ClientConfig: %#v", cc)
		}
	}

	skipADC := cc.HTTPOptions.BaseURL != "" && cc.Project == "" && cc.Location == "" && cc.APIKey == ""
	if cc.Backend == BackendVertexAI && cc.Credentials == nil && cc.APIKey == "" && cc.HTTPClient == nil && !skipADC {
		cred, err := credentials.DetectDefault(&credentials.DetectOptions{
			Scopes: []string{"https://www.googleapis.com/auth/cloud-platform"},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to find default credentials: %w", err)
		}
		cc.Credentials = cred
	}

	if cc.HTTPOptions.APIVersion == "" {
		if apiVersion, ok := envVars["GOOGLE_GENAI_API_VERSION"]; ok && apiVersion != "" {
			if apiVersion == "beta" {
				if cc.Backend == BackendVertexAI {
					cc.HTTPOptions.APIVersion = "v1beta1"
				} else {
					cc.HTTPOptions.APIVersion = "v1beta"
				}
			} else {
				cc.HTTPOptions.APIVersion = apiVersion
			}
		} else if cc.Backend == BackendVertexAI {
			cc.HTTPOptions.APIVersion = "v1beta1"
		} else {
			cc.HTTPOptions.APIVersion = googleAIAPIDefaultVersion
		}
	}

	if cc.HTTPClient == nil {
		// x-goog-api-key header is set for Express mode in api_client.go
		if cc.Backend == BackendVertexAI && cc.APIKey == "" && cc.Credentials != nil {
			quotaProjectID, err := cc.Credentials.QuotaProjectID(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to get quota project ID: %w", err)
			}
			client, err := httptransport.NewClient(&httptransport.Options{
				Credentials: cc.Credentials,
				Headers: http.Header{
					"X-Goog-User-Project": []string{quotaProjectID},
				},
			})
			if err != nil {
				return nil, fmt.Errorf("failed to create HTTP client: %w", err)
			}
			// The transport sets Authorization on every request it sends,
			// so a redirect to another domain must not be followed at all;
			// deleting the header in CheckRedirect would not keep it off.
			if client.CheckRedirect == nil {
				client.CheckRedirect = stopAtCrossDomainRedirect
			}
			cc.HTTPClient = client
		} else {
			cc.HTTPClient = &http.Client{CheckRedirect: stripCredentialsOnCrossDomainRedirect}
		}
	}
	return &apiClient{clientConfig: cc}, nil
}

func newInteractionsClient(apiClient *InternalAPIClient) *interactions.GenAI {
	cc := apiClient.clientConfig

	var opts []interactions.SDKOption
	sec := components.Security{}
	if cc.APIKey != "" {
		sec.APIKey = &cc.APIKey
	}
	headers := make(http.Header)
	if cc.HTTPOptions.Headers != nil {
		headers = cc.HTTPOptions.Headers.Clone()
	}
	appendSDKHeaders(headers)
	sec.DefaultHeaders = make(map[string]string, len(headers))
	for key, values := range headers {
		if len(values) > 0 {
			sec.DefaultHeaders[key] = strings.Join(values, " ")
		}
	}
	if sec.APIKey != nil || len(sec.DefaultHeaders) > 0 {
		opts = append(opts, interactions.WithSecurity(sec))
	}

	apiVersion := cc.HTTPOptions.APIVersion
	if apiVersion != "" && cc.Backend == BackendVertexAI && cc.Project != "" && cc.Location != "" {
		apiVersion = fmt.Sprintf("%s/projects/%s/locations/%s", apiVersion, cc.Project, cc.Location)
	}
	if strings.Contains(apiVersion, "/") {
		var httpClient interactions.HTTPClient = &http.Client{}
		if cc.HTTPClient != nil {
			httpClient = cc.HTTPClient
		}
		opts = append(opts, interactions.WithClient(&vertexInteractionsPathClient{client: httpClient, apiVersion: apiVersion}))
	} else if cc.HTTPClient != nil {
		opts = append(opts, interactions.WithClient(cc.HTTPClient))
	}
	if cc.HTTPOptions.BaseURL != "" {
		opts = append(opts, interactions.WithServerURL(cc.HTTPOptions.BaseURL))
	}
	if apiVersion != "" {
		opts = append(opts, interactions.WithAPIVersion(apiVersion))
	}
	if cc.HTTPOptions.Timeout != nil {
		opts = append(opts, interactions.WithTimeout(*cc.HTTPOptions.Timeout))
	}

	return interactions.New(opts...)
}

// vertexInteractionsPathClient sends a multi-segment API version with literal
// slashes, which the generated client escapes as one path parameter.
type vertexInteractionsPathClient struct {
	client     interactions.HTTPClient
	apiVersion string
}

func (c *vertexInteractionsPathClient) Do(req *http.Request) (*http.Response, error) {
	u, ok := unescapeAPIVersionSegment(req.URL, c.apiVersion)
	if !ok {
		return c.client.Do(req)
	}
	r := req.Clone(req.Context())
	r.URL = u
	return c.client.Do(r)
}

// unescapeAPIVersionSegment returns a copy of u whose escaped apiVersion
// segment is re-encoded with literal slashes. It reports whether u changed.
func unescapeAPIVersionSegment(u *url.URL, apiVersion string) (*url.URL, bool) {
	segments := strings.Split(u.EscapedPath(), "/")
	for i, seg := range segments {
		if !strings.Contains(seg, "%2F") {
			continue
		}
		if unescaped, err := url.PathUnescape(seg); err != nil || unescaped != apiVersion {
			continue
		}
		parts := strings.Split(apiVersion, "/")
		for j, p := range parts {
			parts[j] = url.PathEscape(p)
		}
		segments[i] = strings.Join(parts, "/")
		out := *u
		out.RawPath = strings.Join(segments, "/")
		return &out, true
	}
	return u, false
}

// NewClient creates a new GenAI client.
//
// You can configure the client by passing in a ClientConfig struct.
//
// If a nil ClientConfig is provided, the client will be configured using
// default settings and environment variables:
//
//   - Environment Variables for BackendGeminiAPI:
//
//   - GEMINI_API_KEY: Specifies the API key for the Gemini API.
//
//   - GOOGLE_API_KEY: Can also be used to specify the API key for the Gemini API.
//     If both GOOGLE_API_KEY and GEMINI_API_KEY are set, GOOGLE_API_KEY will be used.
//
//   - GOOGLE_GENAI_API_VERSION: Optional. Specifies the API version to use when
//     ClientConfig.HTTPOptions.APIVersion is not set.
//
//   - Environment Variables for BackendVertexAI:
//
//   - GOOGLE_GENAI_USE_VERTEXAI: Must be set to "1" or "true" to use the Vertex AI
//     backend.
//
//   - GOOGLE_CLOUD_PROJECT: Required. Specifies the GCP project ID.
//
//   - GOOGLE_CLOUD_LOCATION or GOOGLE_CLOUD_REGION: Required. Specifies the GCP
//     location/region.
//
//   - GOOGLE_GENAI_API_VERSION: Optional. Specifies the API version to use when
//     ClientConfig.HTTPOptions.APIVersion is not set.
//
// If using the Vertex AI backend and no credentials are provided in the
// ClientConfig, the client will attempt to use application default credentials.
func NewClient(ctx context.Context, cc *ClientConfig) (*Client, error) {
	if cc == nil {
		cc = &ClientConfig{}
	}
	ac, err := NewInternalAPIClient(ctx, cc)
	if err != nil {
		return nil, err
	}
	interactionsClient := newInteractionsClient(ac)
	c := &Client{
		clientConfig:     *cc,
		Models:           &Models{apiClient: ac},
		Live:             &Live{apiClient: ac},
		Caches:           &Caches{apiClient: ac},
		Chats:            &Chats{apiClient: ac},
		Operations:       &Operations{apiClient: ac},
		FileSearchStores: &FileSearchStores{apiClient: ac, Documents: &Documents{apiClient: ac}},
		Files:            &Files{apiClient: ac},
		Batches:          &Batches{apiClient: ac},
		Tunings:          &Tunings{apiClient: ac},
		AuthTokens:       &Tokens{apiClient: ac},
		Interactions:     interactionsClient.Interactions,
		Voices:           interactionsClient.Voices,
		Decisions:        interactionsClient.Decisions,
		Webhooks:         interactionsClient.Webhooks,
		Agents:           interactionsClient.Agents,
		Credentials:      interactionsClient.Credentials,
		Environments:     interactionsClient.Environments,
	}
	return c, nil
}

// ClientConfig returns the ClientConfig for the client.
//
// The returned ClientConfig is a copy of the ClientConfig used to create the client.
func (c Client) ClientConfig() ClientConfig {
	return c.clientConfig
}

// UseDefaultCredentials sets the credentials to use default credentials and
// add authorization middleware to the HTTP client.
//
// If the ClientConfig already has credentials, this method will return an error.
//
// Use this method if your provided HTTPClient doesn't handles credentials.
func (cc *ClientConfig) UseDefaultCredentials() error {
	if cc.Credentials != nil {
		return fmt.Errorf("Credentials are already set")
	}
	if cc.Credentials == nil {
		cred, err := credentials.DetectDefault(&credentials.DetectOptions{
			Scopes: []string{"https://www.googleapis.com/auth/cloud-platform"},
		})
		if err != nil {
			return fmt.Errorf("failed to find default credentials: %w", err)
		}
		cc.Credentials = cred
	}
	if cc.HTTPClient != nil {
		err := httptransport.AddAuthorizationMiddleware(cc.HTTPClient, cc.Credentials)
		if err != nil {
			return fmt.Errorf("failed to create HTTP client: %w", err)
		}
	}
	return nil
}
