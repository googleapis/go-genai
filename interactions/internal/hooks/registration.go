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
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

func initHooks(h *Hooks) {
	// Hooks are registered per SDK instance, and are valid for the lifetime of the SDK instance.
	// Add any hooks you wish to add here. Feel free to define your hooks in this file or in
	// separate files in the hooks package.
	//
	// The following methods are available for registering hooks:
	_ = h.registerSDKInitHook
	_ = h.registerBeforeRequestHook
	_ = h.registerAfterSuccessHook
	_ = h.registerAfterErrorHook

	h.registerBeforeRequestHook(&GoogleGenAIAuthHook{})
	h.registerBeforeRequestHook(&ExperimentalWarningHook{})
}

type experimentalResourceWarning struct {
	once    sync.Once
	message string
}

var experimentalResourceWarnings = map[string]*experimentalResourceWarning{
	"agents": {
		message: "Agents usage is experimental and may change in future versions.",
	},
	"credentials": {
		message: "Credentials usage is experimental and may change in future versions.",
	},
	"environments": {
		message: "Environments usage is experimental and may change in future versions.",
	},
	"triggers": {
		message: "Triggers usage is experimental and may change in future versions.",
	},
}

// ExperimentalWarningHook logs a once-per-process warning when an experimental
// resource is accessed.
type ExperimentalWarningHook struct{}

var _ beforeRequestHook = (*ExperimentalWarningHook)(nil)

func (h *ExperimentalWarningHook) BeforeRequest(hookCtx BeforeRequestContext, req *http.Request) (*http.Request, error) {
	var apiVersion string
	if hookCtx.SDKConfiguration.Globals.APIVersion != nil {
		apiVersion = *hookCtx.SDKConfiguration.Globals.APIVersion
	}
	resource := experimentalResourceForRequest(hookCtx.BaseURL, apiVersion, req)
	if warning, ok := experimentalResourceWarnings[resource]; ok {
		warning.once.Do(func() {
			log.Println(warning.message)
		})
	}
	return req, nil
}

// experimentalResourceForRequest extracts the top-level API resource segment
// from the request path, handling standard ("/{api_version}/{resource}...") and
// upload ("/upload/{api_version}/{resource}...") paths, multi-segment Vertex AI
// API versions (e.g., "v1beta1/projects/{project}/locations/{location}"), and
// base URLs with a path prefix.
func experimentalResourceForRequest(baseURL, apiVersion string, req *http.Request) string {
	if req == nil || req.URL == nil {
		return ""
	}

	path := req.URL.Path
	if baseURL != "" {
		if parsedBase, err := url.Parse(baseURL); err == nil && parsedBase.Path != "" {
			basePath := strings.TrimRight(parsedBase.Path, "/")
			if basePath != "" && strings.HasPrefix(path, basePath+"/") {
				path = strings.TrimPrefix(path, basePath)
			}
		}
	}

	trimmed := strings.TrimPrefix(path, "/")
	trimmed = strings.TrimPrefix(trimmed, "upload/")

	apiVersion = strings.Trim(apiVersion, "/")
	if apiVersion != "" && strings.HasPrefix(trimmed, apiVersion+"/") {
		trimmed = strings.TrimPrefix(trimmed, apiVersion+"/")
	} else {
		_, rest, ok := strings.Cut(trimmed, "/")
		if !ok {
			return ""
		}
		trimmed = rest
	}

	segment, _, _ := strings.Cut(trimmed, "/")
	resource, _, _ := strings.Cut(segment, ":")
	return resource
}
