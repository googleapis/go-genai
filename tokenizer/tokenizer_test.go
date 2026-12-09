// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package tokenizer

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"google.golang.org/genai"
)

func TestDownload(t *testing.T) {
	config := tokenizers["gemma2"]
	b, err := downloadModelFile(config.modelURL)
	if err != nil {
		t.Fatal(err)
	}

	if hashString(b) != config.modelHash {
		t.Errorf("gemma model hash doesn't match")
	}
}

func TestLoadModelData(t *testing.T) {
	config := tokenizers["gemma2"]
	// Tests that loadModelData manages to load the model properly, and download
	// a new one as needed.
	checkDataAndErr := func(data []byte, err error) {
		t.Helper()
		if err != nil {
			t.Error(err)
		}
		gotHash := hashString(data)
		if gotHash != config.modelHash {
			t.Errorf("got hash=%v, want=%v", gotHash, config.modelHash)
		}
	}

	data, err := loadModelData(config.modelURL, config.modelHash)
	checkDataAndErr(data, err)

	// The cache should exist now and have the right data, try again.
	data, err = loadModelData(config.modelURL, config.modelHash)
	checkDataAndErr(data, err)

	// Overwrite cache file with wrong data, and try again.
	cacheDir, err := tokenizerCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	cachePath := filepath.Join(cacheDir, hashString([]byte(config.modelURL)))
	_ = os.MkdirAll(cacheDir, 0700)
	_ = os.WriteFile(cachePath, []byte{0, 1, 2, 3}, 0600)
	data, err = loadModelData(config.modelURL, config.modelHash)
	checkDataAndErr(data, err)
}

func TestCreateLocalTokenizer(t *testing.T) {
	// Create a tokenizer successfully with gemma2 model
	_, err := NewLocalTokenizer("gemini-1.5-flash")
	if err != nil {
		t.Error(err)
	}

	// Create a tokenizer successfully with gemma3 model
	_, err = NewLocalTokenizer("gemini-2.5-pro")
	if err != nil {
		t.Error(err)
	}

	// Create a tokenizer with stable version
	_, err = NewLocalTokenizer("gemini-2.0-flash-001")
	if err != nil {
		t.Error(err)
	}

	// Create a tokenizer with gemini-3-pro-preview
	_, err = NewLocalTokenizer("gemini-3-pro-preview")
	if err != nil {
		t.Error(err)
	}

	// Create a tokenizer with an unsupported model
	_, err = NewLocalTokenizer("gemini-0.92")
	if err == nil {
		t.Errorf("got no error, want error")
	}
}

func TestCountTokens(t *testing.T) {
	var tests = []struct {
		contents  []*genai.Content
		wantCount int32
	}{
		{[]*genai.Content{genai.NewContentFromText("hello world", "user")}, 2},
		{[]*genai.Content{genai.NewContentFromText("<table><th></th></table>", "user")}, 4},
		{[]*genai.Content{
			genai.NewContentFromText("hello world", "user"),
			genai.NewContentFromText("<table><th></th></table>", "user"),
		}, 6},
	}

	tok, err := NewLocalTokenizer("gemini-1.5-flash")
	if err != nil {
		t.Error(err)
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			got, err := tok.CountTokens(tt.contents, nil)
			if err != nil {
				t.Error(err)
			}
			if got.TotalTokens != tt.wantCount {
				t.Errorf("got %v, want %v", got.TotalTokens, tt.wantCount)
			}
		})
	}
}

func TestCountTokensNonText(t *testing.T) {
	tok, err := NewLocalTokenizer("gemini-1.5-flash")
	if err != nil {
		t.Error(err)
	}

	// Create content with non-text parts
	content := &genai.Content{
		Parts: []*genai.Part{
			genai.NewPartFromText("foo"),
			genai.NewPartFromBytes([]byte{0, 1}, "image/png"),
		},
		Role: "user",
	}

	// The new CountTokens method should handle this gracefully by only processing text parts
	got, err := tok.CountTokens([]*genai.Content{content}, nil)
	if err != nil {
		t.Error("unexpected error:", err)
	}
	// Should only count tokens for the text part "foo"
	if got.TotalTokens == 0 {
		t.Error("expected tokens for text part, got 0")
	}
}

func TestCountTokensWithSystemInstruction(t *testing.T) {
	tok, err := NewLocalTokenizer("gemini-2.5-flash")
	if err != nil {
		t.Error(err)
	}

	content := genai.NewContentFromText("hello world", "user")
	systemInstruction := genai.NewContentFromText("you are a helpful assistant", "system")

	config := &genai.CountTokensConfig{
		SystemInstruction: systemInstruction,
	}

	got, err := tok.CountTokens([]*genai.Content{content}, config)
	if err != nil {
		t.Error(err)
	}

	// Should count tokens for both content and system instruction
	if got.TotalTokens <= 2 {
		t.Errorf("expected more than 2 tokens (content + system instruction), got %v", got.TotalTokens)
	}

	// Compare with content only
	gotContentOnly, err := tok.CountTokens([]*genai.Content{content}, nil)
	if err != nil {
		t.Error(err)
	}

	if got.TotalTokens <= gotContentOnly.TotalTokens {
		t.Errorf("expected system instruction to add tokens, got %v for content+system vs %v for content only", got.TotalTokens, gotContentOnly.TotalTokens)
	}
}

func TestCountTokensWithTools(t *testing.T) {
	tok, err := NewLocalTokenizer("gemini-2.5-flash")
	if err != nil {
		t.Error(err)
	}

	content := genai.NewContentFromText("hello world", "user")

	// Create a tool with function declarations
	tool := &genai.Tool{
		FunctionDeclarations: []*genai.FunctionDeclaration{
			{
				Name:        "get_weather",
				Description: "Get the current weather for a location",
				Parameters: &genai.Schema{
					Type:        "object",
					Description: "Weather function parameters",
					Properties: map[string]*genai.Schema{
						"location": {
							Type:        "string",
							Description: "The location to get weather for",
						},
					},
					Required: []string{"location"},
				},
			},
		},
	}

	config := &genai.CountTokensConfig{
		Tools: []*genai.Tool{tool},
	}

	got, err := tok.CountTokens([]*genai.Content{content}, config)
	if err != nil {
		t.Error(err)
	}

	// Should count tokens for both content and tools
	if got.TotalTokens <= 2 {
		t.Errorf("expected more than 2 tokens (content + tools), got %v", got.TotalTokens)
	}

	// Compare with content only
	gotContentOnly, err := tok.CountTokens([]*genai.Content{content}, nil)
	if err != nil {
		t.Error(err)
	}

	if got.TotalTokens <= gotContentOnly.TotalTokens {
		t.Errorf("expected tools to add tokens, got %v for content+tools vs %v for content only", got.TotalTokens, gotContentOnly.TotalTokens)
	}
}

func TestCountTokensWithResponseSchema(t *testing.T) {
	tok, err := NewLocalTokenizer("gemini-2.5-flash")
	if err != nil {
		t.Error(err)
	}

	content := genai.NewContentFromText("hello world", "user")

	responseSchema := &genai.Schema{
		Type:        "object",
		Description: "Response schema for structured output",
		Properties: map[string]*genai.Schema{
			"answer": {
				Type:        "string",
				Description: "The answer to the question",
			},
			"confidence": {
				Type:        "number",
				Description: "Confidence score",
			},
		},
		Required: []string{"answer"},
	}

	config := &genai.CountTokensConfig{
		GenerationConfig: &genai.GenerationConfig{
			ResponseSchema: responseSchema,
		},
	}

	got, err := tok.CountTokens([]*genai.Content{content}, config)
	if err != nil {
		t.Error(err)
	}

	// Should count tokens for both content and response schema
	if got.TotalTokens <= 2 {
		t.Errorf("expected more than 2 tokens (content + schema), got %v", got.TotalTokens)
	}

	// Compare with content only
	gotContentOnly, err := tok.CountTokens([]*genai.Content{content}, nil)
	if err != nil {
		t.Error(err)
	}

	if got.TotalTokens <= gotContentOnly.TotalTokens {
		t.Errorf("expected response schema to add tokens, got %v for content+schema vs %v for content only", got.TotalTokens, gotContentOnly.TotalTokens)
	}
}

func TestComputeTokens(t *testing.T) {
	tok, err := NewLocalTokenizer("gemini-2.5-flash")
	if err != nil {
		t.Error(err)
	}

	tests := []struct {
		name     string
		contents []*genai.Content
	}{
		{
			name: "single_content_single_part",
			contents: []*genai.Content{
				genai.NewContentFromText("hello world", "user"),
			},
		},
		{
			name: "single_content_multiple_parts",
			contents: []*genai.Content{
				{
					Parts: []*genai.Part{
						genai.NewPartFromText("hello"),
						genai.NewPartFromText("world"),
					},
					Role: "user",
				},
			},
		},
		{
			name: "multiple_contents",
			contents: []*genai.Content{
				genai.NewContentFromText("hello", "user"),
				genai.NewContentFromText("world", "model"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tok.ComputeTokens(tt.contents)
			if err != nil {
				t.Error(err)
			}

			if got.TokensInfo == nil {
				t.Error("expected TokensInfo to be non-nil")
				return
			}

			// Verify that we have token information
			totalTokens := 0
			for _, info := range got.TokensInfo {
				if info.TokenIDs == nil || info.Tokens == nil {
					t.Error("expected TokenIDs and Tokens to be non-nil")
				}
				if len(info.TokenIDs) != len(info.Tokens) {
					t.Errorf("expected TokenIDs and Tokens to have same length, got %v vs %v", len(info.TokenIDs), len(info.Tokens))
				}
				if info.Role == "" {
					t.Error("expected Role to be non-empty")
				}
				totalTokens += len(info.TokenIDs)
			}

			if totalTokens == 0 {
				t.Error("expected some tokens to be computed")
			}
		})
	}
}

func TestComputeTokensWithNonText(t *testing.T) {
	tok, err := NewLocalTokenizer("gemini-2.5-flash")
	if err != nil {
		t.Error(err)
	}

	// Create content with both text and non-text parts
	content := &genai.Content{
		Parts: []*genai.Part{
			genai.NewPartFromText("foo"),
			genai.NewPartFromBytes([]byte{0, 1}, "image/png"),
			genai.NewPartFromText("bar"),
		},
		Role: "user",
	}

	got, err := tok.ComputeTokens([]*genai.Content{content})
	if err != nil {
		t.Error("unexpected error:", err)
	}

	if got.TokensInfo == nil {
		t.Error("expected TokensInfo to be non-nil")
		return
	}

	// Should have tokens for both text parts "foo" and "bar"
	if len(got.TokensInfo) != 2 {
		t.Errorf("expected 2 TokensInfo entries (for 2 text parts), got %v", len(got.TokensInfo))
	}

	totalTokens := 0
	for _, info := range got.TokensInfo {
		totalTokens += len(info.TokenIDs)
	}

	if totalTokens == 0 {
		t.Error("expected some tokens for text parts")
	}
}

func TestComputeTokensEmptyContent(t *testing.T) {
	tok, err := NewLocalTokenizer("gemini-2.5-flash")
	if err != nil {
		t.Error(err)
	}

	// Test with empty content slice
	got, err := tok.ComputeTokens([]*genai.Content{})
	if err != nil {
		t.Error("unexpected error:", err)
	}

	if len(got.TokensInfo) != 0 {
		t.Errorf("expected empty TokensInfo for empty content, got %v entries", len(got.TokensInfo))
	}

	// Test with nil content
	got, err = tok.ComputeTokens([]*genai.Content{nil})
	if err != nil {
		t.Error("unexpected error:", err)
	}

	if len(got.TokensInfo) != 0 {
		t.Errorf("expected empty TokensInfo for nil content, got %v entries", len(got.TokensInfo))
	}
}

func setTestUserCacheDir(t *testing.T, fn func() (string, error)) {
	t.Helper()
	orig := userCacheDir
	userCacheDir = fn
	t.Cleanup(func() {
		userCacheDir = orig
	})
}

func newTestModelServer(t *testing.T, payload []byte) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
	}))
	t.Cleanup(srv.Close)
	return srv, &requests
}

func TestLoadModelDataCacheHitAndCorruption(t *testing.T) {
	baseCache := t.TempDir()
	setTestUserCacheDir(t, func() (string, error) { return baseCache, nil })

	payload := []byte("valid-tokenizer-model-payload")
	wantHash := hashString(payload)
	srv, requests := newTestModelServer(t, payload)

	// First load downloads and populates the per-user cache.
	got, err := loadModelData(srv.URL, wantHash)
	if err != nil {
		t.Fatalf("first loadModelData failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("got %q, want %q", got, payload)
	}
	if requests.Load() != 1 {
		t.Fatalf("expected 1 download request, got %d", requests.Load())
	}

	// Second load should be served from cache without hitting the server.
	got, err = loadModelData(srv.URL, wantHash)
	if err != nil {
		t.Fatalf("second loadModelData failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("got %q, want %q", got, payload)
	}
	if requests.Load() != 1 {
		t.Fatalf("expected cache hit (1 request total), got %d", requests.Load())
	}

	// Corrupt the cached file and verify loadModelData re-downloads and heals it.
	cachePath := filepath.Join(baseCache, tokenizerCacheDirName, hashString([]byte(srv.URL)))
	if err := os.WriteFile(cachePath, []byte("corrupted"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err = loadModelData(srv.URL, wantHash)
	if err != nil {
		t.Fatalf("loadModelData after corruption failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("got %q, want %q", got, payload)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected 2 download requests after corruption, got %d", requests.Load())
	}
}

func TestLoadModelDataDoesNotUseTempDir(t *testing.T) {
	baseCache := t.TempDir()
	setTestUserCacheDir(t, func() (string, error) { return baseCache, nil })

	payload := []byte("tokenizer-payload-no-tmp")
	wantHash := hashString(payload)
	srv, _ := newTestModelServer(t, payload)

	if _, err := loadModelData(srv.URL, wantHash); err != nil {
		t.Fatalf("loadModelData failed: %v", err)
	}

	urlHash := hashString([]byte(srv.URL))
	tmpCachePath := filepath.Join(os.TempDir(), tokenizerCacheDirName, urlHash)
	if _, err := os.Lstat(tmpCachePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no cache file in os.TempDir (%s), got err=%v", tmpCachePath, err)
	}

	userCachePath := filepath.Join(baseCache, tokenizerCacheDirName, urlHash)
	if _, err := os.Lstat(userCachePath); err != nil {
		t.Fatalf("expected cache file in user cache dir (%s), got err=%v", userCachePath, err)
	}
}

func TestLoadModelDataSymlinkClobber(t *testing.T) {
	baseCache := t.TempDir()
	setTestUserCacheDir(t, func() (string, error) { return baseCache, nil })

	payload := []byte("downloaded-tokenizer-model-bytes")
	wantHash := hashString(payload)
	srv, _ := newTestModelServer(t, payload)

	victimDir := t.TempDir()
	victimPath := filepath.Join(victimDir, "victim_bashrc")
	victimOrig := []byte("# original victim file -- must not be overwritten\n")
	if err := os.WriteFile(victimPath, victimOrig, 0600); err != nil {
		t.Fatal(err)
	}

	cacheDir := filepath.Join(baseCache, tokenizerCacheDirName)
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		t.Fatal(err)
	}
	cachePath := filepath.Join(cacheDir, hashString([]byte(srv.URL)))
	if err := os.Symlink(victimPath, cachePath); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlinks not supported on this Windows environment: %v", err)
		}
		t.Fatal(err)
	}

	got, err := loadModelData(srv.URL, wantHash)
	if err != nil {
		t.Fatalf("loadModelData failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("got %q, want %q", got, payload)
	}

	// Victim file must remain completely untouched.
	victimAfter, err := os.ReadFile(victimPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(victimAfter, victimOrig) {
		t.Fatalf("victim file was clobbered: got %q, want %q", victimAfter, victimOrig)
	}

	// Cache entry must now be a regular file, not a symlink.
	info, err := os.Lstat(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("expected cache entry to be a regular file, got mode %v", info.Mode())
	}

	// Ensure no temporary files were left behind.
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected exactly 1 file in cache dir, got %d", len(entries))
	}
}

func TestLoadModelDataReadSymlinkIgnored(t *testing.T) {
	baseCache := t.TempDir()
	setTestUserCacheDir(t, func() (string, error) { return baseCache, nil })

	payload := []byte("valid-payload-behind-symlink")
	wantHash := hashString(payload)
	srv, requests := newTestModelServer(t, payload)

	// Plant a symlink pointing to an external file that happens to hold valid bytes.
	targetPath := filepath.Join(t.TempDir(), "external_target")
	if err := os.WriteFile(targetPath, payload, 0600); err != nil {
		t.Fatal(err)
	}
	cacheDir := filepath.Join(baseCache, tokenizerCacheDirName)
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		t.Fatal(err)
	}
	cachePath := filepath.Join(cacheDir, hashString([]byte(srv.URL)))
	if err := os.Symlink(targetPath, cachePath); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlinks not supported on this Windows environment: %v", err)
		}
		t.Fatal(err)
	}

	got, err := loadModelData(srv.URL, wantHash)
	if err != nil {
		t.Fatalf("loadModelData failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("got %q, want %q", got, payload)
	}
	if requests.Load() != 1 {
		t.Fatalf("expected symlink cache entry to be ignored and re-downloaded, got %d requests", requests.Load())
	}
	info, err := os.Lstat(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("expected symlink to be replaced with a regular file, got mode %v", info.Mode())
	}
}

func TestLoadModelDataSymlinkCacheDirRejected(t *testing.T) {
	baseCache := t.TempDir()
	setTestUserCacheDir(t, func() (string, error) { return baseCache, nil })

	payload := []byte("tokenizer-payload-symlink-dir")
	wantHash := hashString(payload)
	srv, _ := newTestModelServer(t, payload)

	victimDir := t.TempDir()
	cacheDir := filepath.Join(baseCache, tokenizerCacheDirName)
	if err := os.Symlink(victimDir, cacheDir); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlinks not supported on this Windows environment: %v", err)
		}
		t.Fatal(err)
	}

	if _, err := loadModelData(srv.URL, wantHash); err == nil {
		t.Fatal("expected error when cache dir is a symlink, got nil")
	}

	entries, err := os.ReadDir(victimDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected victim dir to remain empty, got %d entries", len(entries))
	}
}

func TestLoadModelDataCachePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix file mode bits are not enforced on Windows")
	}

	baseCache := t.TempDir()
	setTestUserCacheDir(t, func() (string, error) { return baseCache, nil })

	payload := []byte("tokenizer-payload-perms")
	wantHash := hashString(payload)
	srv, _ := newTestModelServer(t, payload)

	if _, err := loadModelData(srv.URL, wantHash); err != nil {
		t.Fatalf("loadModelData failed: %v", err)
	}

	cacheDir := filepath.Join(baseCache, tokenizerCacheDirName)
	dirInfo, err := os.Lstat(cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := dirInfo.Mode().Perm(); perm != 0700 {
		t.Errorf("cache dir permissions = %o, want 0700", perm)
	}

	cachePath := filepath.Join(cacheDir, hashString([]byte(srv.URL)))
	fileInfo, err := os.Lstat(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if perm := fileInfo.Mode().Perm(); perm != 0600 {
		t.Errorf("cache file permissions = %o, want 0600", perm)
	}
}

func TestLoadModelDataNoUserCacheDir(t *testing.T) {
	setTestUserCacheDir(t, func() (string, error) {
		return "", errors.New("cache dir unavailable")
	})

	payload := []byte("tokenizer-payload-no-cache-dir")
	wantHash := hashString(payload)
	srv, requests := newTestModelServer(t, payload)

	got, err := loadModelData(srv.URL, wantHash)
	if err != nil {
		t.Fatalf("loadModelData failed when UserCacheDir unavailable: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("got %q, want %q", got, payload)
	}
	if requests.Load() != 1 {
		t.Fatalf("expected 1 download request, got %d", requests.Load())
	}

	// Must not fall back to os.TempDir().
	tmpCachePath := filepath.Join(os.TempDir(), tokenizerCacheDirName, hashString([]byte(srv.URL)))
	if _, err := os.Lstat(tmpCachePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no fallback file in os.TempDir, got err=%v", err)
	}
}

func TestDownloadModelFileSizeLimit(t *testing.T) {
	t.Run("exact_limit_succeeds", func(t *testing.T) {
		payload := bytes.Repeat([]byte("a"), 64)
		srv, _ := newTestModelServer(t, payload)

		got, err := downloadModelFileWithLimit(srv.URL, 64)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatalf("payload mismatch")
		}
	})

	t.Run("content_length_exceeds_limit", func(t *testing.T) {
		payload := bytes.Repeat([]byte("a"), 65)
		srv, _ := newTestModelServer(t, payload)

		_, err := downloadModelFileWithLimit(srv.URL, 64)
		if err == nil || !strings.Contains(err.Error(), "exceeds maximum allowed size") {
			t.Fatalf("expected size limit error, got %v", err)
		}
	})

	t.Run("chunked_body_exceeds_limit", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			flusher, ok := w.(http.Flusher)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(bytes.Repeat([]byte("b"), 40))
			if ok {
				flusher.Flush()
			}
			_, _ = w.Write(bytes.Repeat([]byte("b"), 40))
		}))
		t.Cleanup(srv.Close)

		_, err := downloadModelFileWithLimit(srv.URL, 64)
		if err == nil || !strings.Contains(err.Error(), "exceeds maximum allowed size") {
			t.Fatalf("expected size limit error on chunked response, got %v", err)
		}
	})

	t.Run("non_200_status_rejected", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "not found", http.StatusNotFound)
		}))
		t.Cleanup(srv.Close)

		_, err := downloadModelFileWithLimit(srv.URL, 64)
		if err == nil || !strings.Contains(err.Error(), "404") {
			t.Fatalf("expected HTTP 404 error, got %v", err)
		}
	})
}
