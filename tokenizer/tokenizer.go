// Copyright 2025 Google LLC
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

// Package tokenizer provides local token counting for Gemini models. This
// tokenizer downloads its model from the web, but otherwise doesn't require
// an API call for every [CountTokens] invocation.
package tokenizer

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	sentencepiece "github.com/eliben/go-sentencepiece"
	"google.golang.org/genai"
)

// geminiModelsToLocalTokenizerNames maps model names to their tokenizer types
var geminiModelsToLocalTokenizerNames = map[string]string{
	"gemini-1.0-pro":        "gemma2",
	"gemini-1.5-pro":        "gemma2",
	"gemini-1.5-flash":      "gemma2",
	"gemini-2.5-pro":        "gemma3",
	"gemini-2.5-flash":      "gemma3",
	"gemini-2.5-flash-lite": "gemma3",
	"gemini-2.0-flash":      "gemma3",
	"gemini-2.0-flash-lite": "gemma3",
}

// geminiStableModelsToLocalTokenizerNames maps stable model names to their tokenizer types
var geminiStableModelsToLocalTokenizerNames = map[string]string{
	"gemini-1.0-pro-001":                  "gemma2",
	"gemini-1.0-pro-002":                  "gemma2",
	"gemini-1.5-pro-001":                  "gemma2",
	"gemini-1.5-flash-001":                "gemma2",
	"gemini-1.5-flash-002":                "gemma2",
	"gemini-1.5-pro-002":                  "gemma2",
	"gemini-2.5-pro-preview-06-05":        "gemma3",
	"gemini-2.5-pro-preview-05-06":        "gemma3",
	"gemini-2.5-pro-exp-03-25":            "gemma3",
	"gemini-live-2.5-flash":               "gemma3",
	"gemini-2.5-flash-preview-05-20":      "gemma3",
	"gemini-2.5-flash-preview-04-17":      "gemma3",
	"gemini-2.5-flash-lite-preview-06-17": "gemma3",
	"gemini-2.0-flash-001":                "gemma3",
	"gemini-2.0-flash-lite-001":           "gemma3",
	"gemini-3-pro-preview":                "gemma3",
}

// tokenizerConfig holds the configuration for a tokenizer
type tokenizerConfig struct {
	modelURL  string
	modelHash string
}

// tokenizers maps tokenizer names to their configurations
var tokenizers = map[string]tokenizerConfig{
	"gemma2": {
		modelURL:  "https://raw.githubusercontent.com/google/gemma_pytorch/33b652c465537c6158f9a472ea5700e5e770ad3f/tokenizer/tokenizer.model",
		modelHash: "61a7b147390c64585d6c3543dd6fc636906c9af3865a5548f27f31aee1d4c8e2",
	},
	"gemma3": {
		modelURL:  "https://raw.githubusercontent.com/google/gemma_pytorch/014acb7ac4563a5f77c76d7ff98f31b568c16508/tokenizer/gemma3_cleaned_262144_v2.spiece.model",
		modelHash: "1299c11d7cf632ef3b4e11937501358ada021bbdf7c47638d13c0ee982f2e79c",
	},
}

// getLocalTokenizerName returns the tokenizer name for the given model name
func getLocalTokenizerName(modelName string) (string, error) {
	if tokenizerName, ok := geminiModelsToLocalTokenizerNames[modelName]; ok {
		return tokenizerName, nil
	}
	if tokenizerName, ok := geminiStableModelsToLocalTokenizerNames[modelName]; ok {
		return tokenizerName, nil
	}

	// Build list of supported models for error message
	var supportedModels []string
	for model := range geminiModelsToLocalTokenizerNames {
		supportedModels = append(supportedModels, model)
	}
	for model := range geminiStableModelsToLocalTokenizerNames {
		supportedModels = append(supportedModels, model)
	}

	return "", fmt.Errorf("model %s is not supported. Supported models: %v", modelName, supportedModels)
}

// LocalTokenizer is a local tokenizer for text.
type LocalTokenizer struct {
	processor *sentencepiece.Processor
}

var experimentalWarningLocalTokenizer sync.Once

// NewLocalTokenizer creates a new [LocalTokenizer] from a model name; the model name is the same
// as you would pass to a [genai.Client.GenerativeModel].
func NewLocalTokenizer(modelName string) (*LocalTokenizer, error) {
	experimentalWarningLocalTokenizer.Do(func() {
		fmt.Println("Warning: The SDK's local tokenizer implementation is experimental and may change in the future. It only supports text based tokenization.")
	})

	tokenizerName, err := getLocalTokenizerName(modelName)
	if err != nil {
		return nil, fmt.Errorf("model %s is not supported", modelName)
	}

	config, ok := tokenizers[tokenizerName]
	if !ok {
		return nil, fmt.Errorf("model %s is not supported", modelName)
	}

	data, err := loadModelData(config.modelURL, config.modelHash)
	if err != nil {
		return nil, fmt.Errorf("loading model: %w", err)
	}

	processor, err := sentencepiece.NewProcessor(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("creating processor: %w", err)
	}

	return &LocalTokenizer{processor: processor}, nil
}

// CountTokens counts tokens in the given contents with optional configuration,
// similar to the Python LocalLocalTokenizer.count_tokens method.
func (tok *LocalTokenizer) CountTokens(contents []*genai.Content, config *genai.CountTokensConfig) (*genai.CountTokensResult, error) {
	textAccumulator := newTextsAccumulator()

	// Add main contents
	textAccumulator.addContents(contents)

	// Process config if provided
	if config != nil {
		if config.Tools != nil {
			textAccumulator.addTools(config.Tools)
		}

		if config.SystemInstruction != nil {
			textAccumulator.addContents([]*genai.Content{config.SystemInstruction})
		}

		if config.GenerationConfig != nil && config.GenerationConfig.ResponseSchema != nil {
			textAccumulator.addSchema(config.GenerationConfig.ResponseSchema)
		}
	}

	// Encode all accumulated texts and sum token counts
	texts := textAccumulator.getTexts()
	totalTokens := 0

	for _, text := range texts {
		if text != "" {
			tokens := tok.processor.Encode(text)
			totalTokens += len(tokens)
		}
	}

	return &genai.CountTokensResult{TotalTokens: int32(totalTokens)}, nil
}

// ComputeTokens computes detailed token information for the given contents,
// similar to the Python LocalLocalTokenizer.compute_tokens method.
func (tok *LocalTokenizer) ComputeTokens(contents []*genai.Content) (*genai.ComputeTokensResult, error) {
	var tokensInfo []*genai.TokensInfo

	for _, content := range contents {
		if content == nil || content.Parts == nil {
			continue
		}

		for _, part := range content.Parts {
			if part.Text != "" {
				tokens := tok.processor.Encode(part.Text)

				tokenIDs := make([]int64, len(tokens))
				tokenBytes := make([][]byte, len(tokens))

				for i, token := range tokens {
					tokenIDs[i] = int64(token.ID)
					tokenBytes[i] = tokenTextToBytes(token.Text)
				}

				role := "user" // Default role
				if content.Role != "" {
					role = content.Role
				}

				tokensInfo = append(tokensInfo, &genai.TokensInfo{
					TokenIDs: tokenIDs,
					Tokens:   tokenBytes,
					Role:     role,
				})
			}
		}
	}

	return &genai.ComputeTokensResult{TokensInfo: tokensInfo}, nil
}

// sentencePieceMarker is the word-boundary marker SentencePiece emits in
// place of spaces (U+2581, "▁").
const sentencePieceMarker = "▁"

// tokenTextToBytes converts a SentencePiece piece to the raw bytes it
// represents, matching the Python and JS local tokenizers: byte-fallback
// pieces such as "<0xF0>" decode to their single byte value, and any other
// piece has its SentencePiece marker replaced by a space.
func tokenTextToBytes(text string) []byte {
	if len(text) == 6 && strings.HasPrefix(text, "<0x") && strings.HasSuffix(text, ">") {
		if v, err := strconv.ParseUint(text[3:5], 16, 8); err == nil {
			return []byte{byte(v)}
		}
	}
	return []byte(strings.ReplaceAll(text, sentencePieceMarker, " "))
}

// textsAccumulator accumulates text from Content objects for tokenization.
type textsAccumulator struct {
	texts []string
}

// newTextsAccumulator creates a new textsAccumulator.
func newTextsAccumulator() *textsAccumulator {
	return &textsAccumulator{
		texts: make([]string, 0),
	}
}

// getTexts returns the accumulated texts.
func (ta *textsAccumulator) getTexts() []string {
	return ta.texts
}

// addContents processes multiple Content objects and extracts text.
func (ta *textsAccumulator) addContents(contents []*genai.Content) {
	for _, content := range contents {
		ta.addContent(content)
	}
}

// addContent processes a single Content object and extracts text.
func (ta *textsAccumulator) addContent(content *genai.Content) {
	if content == nil || content.Parts == nil {
		return
	}

	for _, part := range content.Parts {
		if part.Text != "" {
			ta.texts = append(ta.texts, part.Text)
		}
		if part.FunctionCall != nil {
			ta.addFunctionCall(part.FunctionCall)
		}
		if part.FunctionResponse != nil {
			ta.addFunctionResponse(part.FunctionResponse)
		}
	}
}

// addFunctionCall extracts text from a function call.
func (ta *textsAccumulator) addFunctionCall(fc *genai.FunctionCall) {
	if fc == nil {
		return
	}
	if fc.Name != "" {
		ta.texts = append(ta.texts, fc.Name)
	}
	if fc.Args != nil {
		ta.traverseMap(fc.Args)
	}
}

// addFunctionResponse extracts text from a function response.
func (ta *textsAccumulator) addFunctionResponse(fr *genai.FunctionResponse) {
	if fr == nil {
		return
	}
	if fr.Name != "" {
		ta.texts = append(ta.texts, fr.Name)
	}
	if fr.Response != nil {
		ta.traverseMap(fr.Response)
	}
}

// addTools processes tools and extracts text.
func (ta *textsAccumulator) addTools(tools []*genai.Tool) {
	for _, tool := range tools {
		ta.addTool(tool)
	}
}

// addTool processes a single tool and extracts text.
func (ta *textsAccumulator) addTool(tool *genai.Tool) {
	if tool == nil || tool.FunctionDeclarations == nil {
		return
	}

	for _, fd := range tool.FunctionDeclarations {
		if fd.Name != "" {
			ta.texts = append(ta.texts, fd.Name)
		}
		if fd.Description != "" {
			ta.texts = append(ta.texts, fd.Description)
		}
		if fd.Parameters != nil {
			ta.addSchema(fd.Parameters)
		}
	}
}

// addSchema processes a schema and extracts text.
func (ta *textsAccumulator) addSchema(schema *genai.Schema) {
	if schema == nil {
		return
	}

	if schema.Description != "" {
		ta.texts = append(ta.texts, schema.Description)
	}
	if schema.Enum != nil {
		ta.texts = append(ta.texts, schema.Enum...)
	}
	if schema.Required != nil {
		ta.texts = append(ta.texts, schema.Required...)
	}
	if schema.Properties != nil {
		for key, prop := range schema.Properties {
			ta.texts = append(ta.texts, key)
			ta.addSchema(prop)
		}
	}
	if schema.Items != nil {
		ta.addSchema(schema.Items)
	}
}

// traverseMap recursively extracts strings from a map.
func (ta *textsAccumulator) traverseMap(m map[string]any) {
	for key, value := range m {
		ta.texts = append(ta.texts, key)
		ta.traverseAny(value)
	}
}

// traverseAny recursively extracts strings from any value.
func (ta *textsAccumulator) traverseAny(value any) {
	switch v := value.(type) {
	case string:
		ta.texts = append(ta.texts, v)
	case map[string]any:
		ta.traverseMap(v)
	case []any:
		for _, item := range v {
			ta.traverseAny(item)
		}
	}
}

const (
	tokenizerCacheDirName = "vertexai_tokenizer_model"
	// maxModelFileSize bounds downloaded and cached SentencePiece model files
	// (current models are ~4-5 MiB) to prevent unbounded memory consumption.
	maxModelFileSize = 16 * 1024 * 1024
)

// userCacheDir returns the per-user cache directory. Overridden in tests.
var userCacheDir = os.UserCacheDir

func tokenizerCacheDir() (string, error) {
	baseDir, err := userCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(baseDir, tokenizerCacheDirName), nil
}

// downloadModelFile downloads a file from the given URL, enforcing a maximum
// size cap to prevent unbounded memory allocation.
func downloadModelFile(url string) ([]byte, error) {
	return downloadModelFileWithLimit(url, maxModelFileSize)
}

func downloadModelFileWithLimit(url string, maxSize int64) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}
	if resp.ContentLength > maxSize {
		return nil, fmt.Errorf("model file size %d exceeds maximum allowed size of %d bytes", resp.ContentLength, maxSize)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxSize {
		return nil, fmt.Errorf("model file exceeds maximum allowed size of %d bytes", maxSize)
	}
	return data, nil
}

// hashString computes a hex string of the SHA256 hash of data.
func hashString(data []byte) string {
	hash256 := sha256.Sum256(data)
	return hex.EncodeToString(hash256[:])
}

// readCacheFile reads name from cacheDir without following symlinks or
// exceeding maxModelFileSize.
func readCacheFile(cacheDir, name string) ([]byte, error) {
	dirInfo, err := os.Lstat(cacheDir)
	if err != nil {
		return nil, err
	}
	if !dirInfo.IsDir() {
		return nil, fmt.Errorf("cache dir %q is not a directory", cacheDir)
	}

	root, err := os.OpenRoot(cacheDir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("cache entry %q is not a regular file", name)
	}

	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("cache entry %q is not a regular file", name)
	}

	data, err := io.ReadAll(io.LimitReader(f, maxModelFileSize+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxModelFileSize {
		return nil, fmt.Errorf("cached model file exceeds maximum allowed size of %d bytes", maxModelFileSize)
	}
	return data, nil
}

// createTempInRoot creates a uniquely named 0600 file inside root using
// O_CREATE|O_EXCL so pre-existing files and symlinks are never followed.
func createTempInRoot(root *os.Root, prefix string) (*os.File, string, error) {
	var randBytes [8]byte
	for i := 0; i < 10000; i++ {
		if _, err := rand.Read(randBytes[:]); err != nil {
			return nil, "", err
		}
		tmpName := prefix + hex.EncodeToString(randBytes[:]) + ".tmp"
		f, err := root.OpenFile(tmpName, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
		if err == nil {
			return f, tmpName, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, "", err
		}
	}
	return nil, "", fmt.Errorf("creating unique temp file in cache dir: too many collisions")
}

// writeCacheFile writes data to name inside cacheDir using a private 0700
// directory, an O_EXCL 0600 temp file, and an atomic rename so symlinks at
// cacheDir or name are never followed.
func writeCacheFile(cacheDir, name string, data []byte) error {
	if info, err := os.Lstat(cacheDir); err == nil && !info.IsDir() {
		return fmt.Errorf("cache dir %q is not a directory", cacheDir)
	}
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		return fmt.Errorf("creating cache dir: %w", err)
	}
	dirInfo, err := os.Lstat(cacheDir)
	if err != nil {
		return fmt.Errorf("inspecting cache dir: %w", err)
	}
	if !dirInfo.IsDir() {
		return fmt.Errorf("cache dir %q is not a directory", cacheDir)
	}

	root, err := os.OpenRoot(cacheDir)
	if err != nil {
		return fmt.Errorf("opening cache dir: %w", err)
	}
	defer root.Close()

	tmpFile, tmpName, err := createTempInRoot(root, name+".")
	if err != nil {
		return fmt.Errorf("creating temp cache file: %w", err)
	}

	renamed := false
	defer func() {
		if !renamed {
			_ = root.Remove(tmpName)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("writing temp cache file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("closing temp cache file: %w", err)
	}

	if err := root.Rename(tmpName, name); err != nil {
		return fmt.Errorf("renaming cache file: %w", err)
	}
	renamed = true
	return nil
}

// loadModelData loads model data from the given URL, using a per-user local
// file-system cache. wantHash is the hash (as returned by [hashString])
// expected on the loaded data.
//
// Caching logic:
//
// Using the per-user cache directory returned by [os.UserCacheDir], this
// function stores the file at $USER_CACHE_DIR/vertexai_tokenizer_model/$urlhash,
// where $urlhash is hashString(url). If the user cache directory cannot be
// determined, disk caching is skipped.
//
// If this cache file doesn't exist, or the data it contains doesn't match
// wantHash, downloads data from the URL and atomically writes it into the
// cache. If the URL's data doesn't match the hash, an error is returned.
func loadModelData(url string, wantHash string) ([]byte, error) {
	urlhash := hashString([]byte(url))
	cacheDir, cacheErr := tokenizerCacheDir()

	if cacheErr == nil {
		if cacheData, err := readCacheFile(cacheDir, urlhash); err == nil && hashString(cacheData) == wantHash {
			return cacheData, nil
		}
	}

	cacheData, err := downloadModelFile(url)
	if err != nil {
		return nil, fmt.Errorf("loading cache and downloading model: %w", err)
	}

	if hashString(cacheData) != wantHash {
		return nil, fmt.Errorf("downloaded model hash mismatch")
	}

	if cacheErr == nil {
		if err := writeCacheFile(cacheDir, urlhash, cacheData); err != nil {
			return nil, fmt.Errorf("writing cache file: %w", err)
		}
	}

	return cacheData, nil
}
