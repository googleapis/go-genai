// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package hooks

import (
	"bytes"
	"log"
	"net/http"
	"strings"
	"sync"
	"testing"

	"google.golang.org/genai/interactions/internal/config"
	"google.golang.org/genai/interactions/internal/globals"
)

func resetExperimentalWarningsForTest(t *testing.T) {
	t.Helper()
	for _, w := range experimentalResourceWarnings {
		w.once = sync.Once{}
	}
}

func captureLogOutput(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	origOut := log.Writer()
	origFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(origOut)
		log.SetFlags(origFlags)
	})
	return &buf
}

func TestExperimentalWarningHook_WarnsOncePerResource(t *testing.T) {
	tests := []struct {
		name        string
		baseURL     string
		apiVersion  string
		firstURL    string
		secondURL   string
		operationID string
		wantWarning string
	}{
		{
			name:        "agents",
			baseURL:     "https://generativelanguage.googleapis.com",
			firstURL:    "https://generativelanguage.googleapis.com/v1beta/agents",
			secondURL:   "https://generativelanguage.googleapis.com/v1beta/agents/agent-123",
			operationID: "ListAgents",
			wantWarning: "Agents usage is experimental and may change in future versions.",
		},
		{
			name:        "credentials",
			baseURL:     "https://generativelanguage.googleapis.com",
			firstURL:    "https://generativelanguage.googleapis.com/v1beta/credentials",
			secondURL:   "https://generativelanguage.googleapis.com/v1beta/credentials/cred-123",
			operationID: "CreateCredential",
			wantWarning: "Credentials usage is experimental and may change in future versions.",
		},
		{
			name:        "environments",
			baseURL:     "https://generativelanguage.googleapis.com",
			firstURL:    "https://generativelanguage.googleapis.com/v1beta/environments",
			secondURL:   "https://generativelanguage.googleapis.com/upload/v1beta/environments/env-1/files/foo.txt",
			operationID: "CreateEnvironment",
			wantWarning: "Environments usage is experimental and may change in future versions.",
		},
		{
			name:        "triggers",
			baseURL:     "https://generativelanguage.googleapis.com",
			firstURL:    "https://generativelanguage.googleapis.com/v1beta/triggers",
			secondURL:   "https://generativelanguage.googleapis.com/v1beta/triggers/trig-1/executions",
			operationID: "ListTriggers",
			wantWarning: "Triggers usage is experimental and may change in future versions.",
		},
		{
			name:        "baseURL_with_path_prefix",
			baseURL:     "https://proxy.example.com/custom/prefix/",
			firstURL:    "https://proxy.example.com/custom/prefix/v1beta/agents",
			secondURL:   "https://proxy.example.com/custom/prefix/v1beta/agents/agent-1",
			operationID: "GetAgent",
			wantWarning: "Agents usage is experimental and may change in future versions.",
		},
		{
			name:        "vertex_multi_segment_api_version_agents",
			baseURL:     "https://us-central1-aiplatform.googleapis.com/",
			apiVersion:  "v1beta1/projects/my-proj/locations/us-central1",
			firstURL:    "https://us-central1-aiplatform.googleapis.com/v1beta1%2Fprojects%2Fmy-proj%2Flocations%2Fus-central1/agents",
			secondURL:   "https://us-central1-aiplatform.googleapis.com/v1beta1/projects/my-proj/locations/us-central1/agents/agent-1",
			operationID: "ListAgents",
			wantWarning: "Agents usage is experimental and may change in future versions.",
		},
		{
			name:        "vertex_multi_segment_api_version_upload_environments",
			baseURL:     "https://us-central1-aiplatform.googleapis.com/",
			apiVersion:  "v1beta1/projects/my-proj/locations/us-central1",
			firstURL:    "https://us-central1-aiplatform.googleapis.com/upload/v1beta1/projects/my-proj/locations/us-central1/environments/env-1/files/foo.txt",
			secondURL:   "https://us-central1-aiplatform.googleapis.com/v1beta1/projects/my-proj/locations/us-central1/environments/env-1",
			operationID: "UploadEnvironmentFile",
			wantWarning: "Environments usage is experimental and may change in future versions.",
		},
		{
			name:        "per_request_api_version_override_fallback",
			baseURL:     "https://generativelanguage.googleapis.com",
			apiVersion:  "v1beta",
			firstURL:    "https://generativelanguage.googleapis.com/v1alpha/triggers",
			secondURL:   "https://generativelanguage.googleapis.com/v1alpha/triggers/trig-1",
			operationID: "ListTriggers",
			wantWarning: "Triggers usage is experimental and may change in future versions.",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resetExperimentalWarningsForTest(t)
			buf := captureLogOutput(t)

			// Exercise via New() to verify registration in initHooks.
			h := New()
			var apiVersionPtr *string
			if tc.apiVersion != "" {
				v := tc.apiVersion
				apiVersionPtr = &v
			}
			hookCtx := BeforeRequestContext{
				HookContext: HookContext{
					BaseURL:     tc.baseURL,
					OperationID: tc.operationID,
					SDKConfiguration: config.SDKConfiguration{
						Globals: globals.Globals{
							APIVersion: apiVersionPtr,
						},
					},
				},
			}

			req1, err := http.NewRequest(http.MethodGet, tc.firstURL, nil)
			if err != nil {
				t.Fatalf("http.NewRequest(%q) failed: %v", tc.firstURL, err)
			}
			gotReq, err := h.BeforeRequest(hookCtx, req1)
			if err != nil {
				t.Fatalf("BeforeRequest(first) returned unexpected error: %v", err)
			}
			if gotReq != req1 {
				t.Fatalf("BeforeRequest(first) returned different request pointer")
			}

			// Second call (even via a new Hooks instance) must not warn again.
			h2 := New()
			req2, err := http.NewRequest(http.MethodGet, tc.secondURL, nil)
			if err != nil {
				t.Fatalf("http.NewRequest(%q) failed: %v", tc.secondURL, err)
			}
			if _, err := h2.BeforeRequest(hookCtx, req2); err != nil {
				t.Fatalf("BeforeRequest(second) returned unexpected error: %v", err)
			}

			got := strings.TrimSpace(buf.String())
			if got != tc.wantWarning {
				t.Errorf("log output = %q, want %q", got, tc.wantWarning)
			}
			if count := strings.Count(buf.String(), tc.wantWarning); count != 1 {
				t.Errorf("warning emitted %d times, want 1", count)
			}
		})
	}
}

func TestExperimentalWarningHook_DoesNotWarnForNonExperimental(t *testing.T) {
	resetExperimentalWarningsForTest(t)
	buf := captureLogOutput(t)

	h := New()
	nonExperimental := []struct {
		operationID string
		rawURL      string
	}{
		{
			operationID: "CreateInteraction",
			rawURL:      "https://generativelanguage.googleapis.com/v1beta/interactions",
		},
		{
			operationID: "getInteractionById",
			rawURL:      "https://generativelanguage.googleapis.com/v1beta/interactions/agents",
		},
		{
			operationID: "ListWebhooks",
			rawURL:      "https://generativelanguage.googleapis.com/v1beta/webhooks",
		},
		{
			operationID: "PingWebhook",
			rawURL:      "https://generativelanguage.googleapis.com/v1beta/webhooks/triggers:ping",
		},
		{
			operationID: "ListVoices",
			rawURL:      "https://generativelanguage.googleapis.com/v1beta/voices",
		},
		{
			operationID: "CreateDecision",
			rawURL:      "https://generativelanguage.googleapis.com/v1beta/decisions",
		},
	}

	for _, tc := range nonExperimental {
		req, err := http.NewRequest(http.MethodGet, tc.rawURL, nil)
		if err != nil {
			t.Fatalf("http.NewRequest(%q) failed: %v", tc.rawURL, err)
		}
		hookCtx := BeforeRequestContext{
			HookContext: HookContext{
				BaseURL:     "https://generativelanguage.googleapis.com",
				OperationID: tc.operationID,
			},
		}
		if _, err := h.BeforeRequest(hookCtx, req); err != nil {
			t.Fatalf("BeforeRequest(%s) returned unexpected error: %v", tc.operationID, err)
		}
	}

	if buf.Len() != 0 {
		t.Errorf("expected no warnings for non-experimental operations, got %q", buf.String())
	}
}

func TestExperimentalResourceForRequest(t *testing.T) {
	tests := []struct {
		name       string
		baseURL    string
		apiVersion string
		rawURL     string
		want       string
	}{
		{
			name:    "standard_agents",
			baseURL: "https://generativelanguage.googleapis.com",
			rawURL:  "https://generativelanguage.googleapis.com/v1beta/agents/agent-123",
			want:    "agents",
		},
		{
			name:    "upload_environments",
			baseURL: "https://generativelanguage.googleapis.com",
			rawURL:  "https://generativelanguage.googleapis.com/upload/v1beta/environments/env-1/files/foo.txt",
			want:    "environments",
		},
		{
			name:    "custom_verb_on_resource",
			baseURL: "https://generativelanguage.googleapis.com",
			rawURL:  "https://generativelanguage.googleapis.com/v1beta/triggers:batchGet",
			want:    "triggers",
		},
		{
			name:       "vertex_encoded_agents",
			baseURL:    "https://us-central1-aiplatform.googleapis.com/",
			apiVersion: "v1beta1/projects/p/locations/us-central1",
			rawURL:     "https://us-central1-aiplatform.googleapis.com/v1beta1%2Fprojects%2Fp%2Flocations%2Fus-central1/agents",
			want:       "agents",
		},
		{
			name:       "vertex_upload_environments",
			baseURL:    "https://us-central1-aiplatform.googleapis.com/",
			apiVersion: "v1beta1/projects/p/locations/us-central1",
			rawURL:     "https://us-central1-aiplatform.googleapis.com/upload/v1beta1/projects/p/locations/us-central1/environments/env-1/files/a.txt",
			want:       "environments",
		},
		{
			name:       "vertex_non_experimental_interactions",
			baseURL:    "https://us-central1-aiplatform.googleapis.com/",
			apiVersion: "v1beta1/projects/p/locations/us-central1",
			rawURL:     "https://us-central1-aiplatform.googleapis.com/v1beta1/projects/p/locations/us-central1/interactions/agents",
			want:       "interactions",
		},
		{
			name:       "proxy_base_url_with_vertex_api_version",
			baseURL:    "https://proxy.example.com/custom/prefix/",
			apiVersion: "v1beta1/projects/p/locations/l",
			rawURL:     "https://proxy.example.com/custom/prefix/v1beta1/projects/p/locations/l/credentials/c1",
			want:       "credentials",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, tc.rawURL, nil)
			if err != nil {
				t.Fatalf("http.NewRequest(%q) failed: %v", tc.rawURL, err)
			}
			if got := experimentalResourceForRequest(tc.baseURL, tc.apiVersion, req); got != tc.want {
				t.Errorf("experimentalResourceForRequest(%q, %q, %q) = %q, want %q", tc.baseURL, tc.apiVersion, tc.rawURL, got, tc.want)
			}
		})
	}
}
