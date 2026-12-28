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
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"cloud.google.com/go/auth"
	"github.com/google/go-cmp/cmp"
)

func snakeToPascal(s string) string {
	parts := strings.Split(s, "_")
	for i, part := range parts {
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "")
}

// methodParamType is extra mapping of method param name to its param type because reflect module cannot process private struct.
var methodParamType = map[string]map[string]reflect.Type{
	"editImage": map[string]reflect.Type{
		"referenceImages": reflect.TypeOf(([]ReferenceImage)(nil)),
	},
}

// goParameterNames overrides a test table's parameterNames, keyed by test
// method, for the methods whose Go signature does not take the same
// parameters, in the same order, as the shared test table declares.
var goParameterNames = map[string][]string{
	"models.generate_videos": {"model", "prompt", "image", "config"},
}

// parameterNamesFor returns the test table parameter names to bind against the
// Go method, applying any goParameterNames override.
func parameterNamesFor(t *testing.T, testTableFile *testTableFile, method reflect.Value) []string {
	t.Helper()
	names := testTableFile.ParameterNames
	if override, ok := goParameterNames[testTableFile.TestMethod]; ok {
		names = override
	}
	// Guard against silently mis-binding parameters: this must hold for the
	// positional mapping in extractArgs to be meaningful.
	if got, want := method.Type().NumIn()-1, len(names); got != want {
		t.Fatalf("Method %s takes %d parameters (excluding ctx) but the test table declares %d (%v). "+
			"Add an entry to goParameterNames in table_test.go mapping the Go parameters, in order, "+
			"to the test table keys.", testTableFile.TestMethod, got, want, names)
	}
	return names
}

// errorFromResponse extracts the error return value of a reflected SDK call.
// The check is kind-safe because the error's dynamic type can be a struct,
// which reflect.Value.IsNil panics on.
func errorFromResponse(response []reflect.Value) error {
	if len(response) < 2 {
		return nil
	}
	value := response[1]
	if !value.IsValid() {
		return nil
	}
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if value.IsNil() {
			return nil
		}
	}
	err, _ := value.Interface().(error)
	return err
}

// errorMatchesWant reports whether err contains the test table's expected
// exception. The table records Python's rendering, so an APIError is also
// matched against that form.
func errorMatchesWant(err error, want string) bool {
	if strings.Contains(err.Error(), want) {
		return true
	}
	var apiErr APIError
	if errors.As(err, &apiErr) {
		return strings.Contains(fmt.Sprintf("%d %s. %v", apiErr.Code, apiErr.Status, apiErr.Details), want)
	}
	return false
}

type interfaceDeserialize func([]byte) (reflect.Value, error)

// methodParamType is dedicated deserializer for each interface type because json string cannot be unmarshalled to
// interface type directly.
var interfaceDeserializer = map[string]interfaceDeserialize{
	"[]genai.ReferenceImage": func(s []byte) (reflect.Value, error) {
		var images1 []*referenceImageAPI
		if err := json.Unmarshal(s, &images1); err != nil {
			return reflect.Value{}, err
		}
		// Need to match the method type because reflect method.Call() cannot process interface type.
		var images2 []ReferenceImage
		for _, image := range images1 {
			images2 = append(images2, image)
		}
		return reflect.ValueOf(images2), nil
	},
}

func sanitizeGotSDKResponses(t *testing.T, responses []map[string]any) {
	t.Helper()
	for _, response := range responses {
		if _, ok := response["NextPageToken"].(string); ok {
			if response["NextPageToken"] != "" {
				response["nextPageToken"] = response["NextPageToken"]
			}
			delete(response, "NextPageToken")
		}
		if _, ok := response["Name"].(string); ok {
			response[response["Name"].(string)] = response["Items"]
			delete(response, "Items")
			delete(response, "Name")
		}
		if sdkResponse, ok := response["SDKHTTPResponse"].(map[string]any); ok {
			response["sdkHttpResponse"] = sdkResponse
			delete(response, "SDKHTTPResponse")
		}

	}
}

func extractArgs(ctx context.Context, t *testing.T, method reflect.Value, testTableFile *testTableFile, testTableItem *testTableItem) []reflect.Value {
	t.Helper()
	args := []reflect.Value{
		reflect.ValueOf(ctx),
	}
	fromParams := []any{ctx}
	parameterNames := parameterNamesFor(t, testTableFile, method)
	for i := 1; i < method.Type().NumIn(); i++ {
		parameterName := snakeToCamel(parameterNames[i-1])
		parameterValue, ok := testTableItem.Parameters[parameterName]
		if ok {
			// converts string contents to []*Content, required for some streaming tests.
			if parameterName == "contents" {
				if s, ok := parameterValue.(string); ok {
					part := map[string]any{"text": s}
					parameterValue = []any{
						map[string]any{"parts": []any{part}, "role": "user"},
					}
				}
			}
			paramType := method.Type().In(i)
			if paramType == nil {
				_, methodName := moduleAndMethodName(t, testTableFile)
				if pt, ok := methodParamType[methodName][parameterName]; ok {
					paramType = pt
				}
			}

			paramTypeName := paramType.String()
			if paramTypeName == "[]genai.ReferenceImage" {
				sanitizeMapWithSourceType(t, reflect.TypeOf(([]*referenceImageAPI)(nil)), parameterValue)
			} else {
				sanitizeMapWithSourceType(t, paramType, parameterValue)
			}
			sanitizeMapByPath(parameterValue, "httpOptions.headers", func(data any, path string) any {
				if _, ok := data.(map[string]any); !ok {
					log.Printf("convertStringMapToHeaderMap: data is not map[string]any: %s %T\n", data, data)
					return data
				}
				m := data.(map[string]any)
				result := make(map[string][]string)
				for k, v := range m {
					result[k] = []string{v.(string)}
				}
				return result
			}, false)
			if *mode == replayMode {
				sanitizeMapByPath(parameterValue, "httpOptions.baseUrl", func(data any, path string) any {
					return ""
				}, false)
			}
			convertedJSON, err := json.Marshal(parameterValue)
			if err != nil {
				t.Error("ExtractArgs: error marshalling:", err)
			}

			if deserializer, ok := interfaceDeserializer[paramTypeName]; ok {
				// interface types.
				convertedValue, err := deserializer(convertedJSON)
				if err != nil {
					t.Fatalf("ExtractArgs: error unmarshalling slice: %v, json: %s", err, string(convertedJSON))
				}
				args = append(args, convertedValue)
			} else {
				// struct types.
				convertedValue := reflect.New(paramType).Elem()
				if err = json.Unmarshal(convertedJSON, convertedValue.Addr().Interface()); err != nil {
					t.Error("ExtractArgs: error unmarshalling:", err, string(convertedJSON))
				}
				args = append(args, convertedValue)
			}
		} else {
			args = append(args, reflect.New(method.Type().In(i)).Elem())
		}
	}
	numParams := method.Type().NumIn()
	for i := 1; i < numParams; i++ {
		if i >= len(fromParams) {
			break
		}
	}
	return args
}

func moduleAndMethodName(t *testing.T, testTableFile *testTableFile) (string, string) {
	t.Helper()
	// Gets module path and method name.
	segments := strings.Split(testTableFile.TestMethod, ".")
	if len(segments) < 2 {
		t.Errorf("Invalid test method: %s", testTableFile.TestMethod)
	}
	modulePath := strings.Join(segments[:len(segments)-1], ".")
	methodName := segments[len(segments)-1]
	return modulePath, methodName
}

func extractMethod(t *testing.T, testTableFile *testTableFile, client *Client) reflect.Value {
	t.Helper()
	// Gets module path and method name.
	modulePath, methodName := moduleAndMethodName(t, testTableFile)

	// TODO(b/428772983): Remove this once the tests are updated.
	if methodName == "tune" && client.clientConfig.Backend != BackendVertexAI {
		methodName = "tuneMldev"
	}

	// Finds the module by traversing the path.
	module := reflect.ValueOf(*client)
	for _, segment := range strings.Split(modulePath, ".") {
		// Dereference pointer to get the module struct.
		if module.Kind() == reflect.Ptr {
			module = module.Elem()
		}
		pascalSegment := snakeToPascal(segment)
		nextModule := module.FieldByName(pascalSegment)
		if !nextModule.IsValid() {
			t.Skipf("Skipping module: %s.%s, not supported in Go", modulePath, methodName)
		}
		module = nextModule
	}
	method := module.MethodByName(snakeToPascal(methodName))
	if !method.IsValid() {
		t.Skipf("Skipping method: %s.%s, not supported in Go", modulePath, methodName)
	}
	return method
}

func extractWantException(testTableItem *testTableItem, backend Backend) string {
	exception := testTableItem.ExceptionIfMLDev
	if backend == BackendVertexAI {
		exception = testTableItem.ExceptionIfVertex
	}
	parts := strings.SplitN(exception, " ", 2)
	if len(parts) > 1 && strings.Contains(parts[0], "_") {
		parts[0] = snakeToCamel(parts[0])
		return strings.Join(parts, " ")
	}
	return exception
}

func createReplayAPIClient(t *testing.T, testTableDirectory string, testTableItem *testTableItem, backendName string) *replayAPIClient {
	t.Helper()
	replayAPIClient := newReplayAPIClient(t)
	replayFileName := testTableItem.Name
	if testTableItem.OverrideReplayID != "" {
		replayFileName = testTableItem.OverrideReplayID
	}
	replayFilePath := path.Join(testTableDirectory, fmt.Sprintf("%s.%s.json", replayFileName, backendName))
	replayAPIClient.LoadReplay(replayFilePath)
	return replayAPIClient
}

// sharedTestRetryOptions returns the retry options for the shared integration
// tests, applied to every request the test client makes so that a transient 5xx
// or 429 does not fail the nightly.
//
// The max delay is deliberately capped below the SDK default: a multistep test
// retries per request, so the backoff (about 30 s per request) has to stay well
// inside the test timeout. Keep aligned with conftest.py in the Python SDK tests.
func sharedTestRetryOptions() *HTTPRetryOptions {
	return &HTTPRetryOptions{
		Attempts:        Ptr[int32](5),
		InitialDelay:    Ptr[float64](2.0),
		MaxDelay:        Ptr[float64](16.0),
		ExpBase:         Ptr[float64](2.0),
		HTTPStatusCodes: []int32{408, 429, 500, 502, 503, 504},
	}
}

// skipIfLoadOnly skips the current test right before its SDK call when
// GOOGLE_GENAI_TESTS_LOAD_ONLY is set. Everything up to the call (the client
// built from the environment, the method and its arguments) still runs, so the
// SDK presubmit can load the nightly API-mode suite with a dummy key without
// calling the API.
func skipIfLoadOnly(t *testing.T) {
	t.Helper()
	if os.Getenv("GOOGLE_GENAI_TESTS_LOAD_ONLY") != "" {
		t.Skip("Skipping the SDK call: GOOGLE_GENAI_TESTS_LOAD_ONLY is set.")
	}
}

// TestTable only runs in apiMode or replayMode.
func TestTable(t *testing.T) {
	if *mode == unitMode {
		t.Skipf("Skipping test, mode is %s", *mode)
	}
	ctx := context.Background()
	// Read the replaypath from the ReplayAPIClient instead of the env variable to avoid future
	// breakages if the behavior of the ReplayAPIClient changes, e.g. takes the replay directory
	// from a different source, as the tests must read the replay files from the same source.
	replayPath := newReplayAPIClient(t).ReplaysDirectory
	walkPath := replayPath
	if testsSubDir := os.Getenv("GOOGLE_GENAI_TESTS_SUBDIR"); testsSubDir != "" {
		walkPath = path.Join(replayPath, "tests", testsSubDir)
	}

	for _, backend := range backends {
		t.Run(backend.name, func(t *testing.T) {
			if *mode == apiMode {
				runVertexOnly := os.Getenv("GOOGLE_GENAI_RUN_VERTEX_ONLY_IN_API_MODE") != ""
				runGeminiOnly := os.Getenv("GOOGLE_GENAI_RUN_GEMINI_ONLY_IN_API_MODE") != ""

				if backend.Backend == BackendVertexAI && runGeminiOnly {
					t.Skip("Skipping Vertex AI tests in API mode (GEMINI ONLY config enabled).")
				} else if backend.Backend == BackendGeminiAPI && runVertexOnly {
					t.Skip("Skipping Gemini API tests in API mode (VERTEX ONLY config enabled).")
				}
			}
			err := filepath.Walk(walkPath, func(testFilePath string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if info.Name() != "_test_table.json" {
					return nil
				}
				testTableDirectory := filepath.Dir(strings.TrimPrefix(testFilePath, replayPath))
				testName := strings.TrimPrefix(testTableDirectory, "/tests/")
				t.Run(testName, func(t *testing.T) {
					var testTableFile testTableFile
					if err := readFileForReplayTest(testFilePath, &testTableFile, false); err != nil {
						t.Errorf("error loading test table file, %v", err)
					}
					for _, testTableItem := range testTableFile.TestTable {
						t.Run(testTableItem.Name, func(t *testing.T) {
							t.Parallel()
							if isDisabledTest(t) {
								t.Skipf("Skipping disabled test")
							}

							if testTableItem.HasUnion {
								// TODO(b/377989301): Handle unions.
								t.Skipf("Skipping because it has union")
							}
							if testTableItem.SkipInAPIMode != "" {
								t.Skipf("Skipping because %s", testTableItem.SkipInAPIMode)
							}

							// Custom test methods (a testMethod with no ".") come from
							// customTestMethods and only run in API mode.
							if !strings.Contains(testTableFile.TestMethod, ".") && *mode != apiMode {
								t.Skipf("Custom test method %s only supported in API mode in Go", testTableFile.TestMethod)
							}

							config := ClientConfig{Backend: backend.Backend}
							if *mode == apiMode {
								config.HTTPOptions.RetryOptions = sharedTestRetryOptions()
								if backend.Backend == BackendGeminiAPI && strings.Contains(testName, "caches") {
									// The Gemini API only serves cachedContents on v1beta.
									config.HTTPOptions.APIVersion = "v1beta"
								}
							}
							if *mode == apiMode && backend.Backend == BackendVertexAI &&
								strings.Contains(testName, "tunings") &&
								os.Getenv("GOOGLE_CLOUD_LOCATION") == "global" {
								// Fine-tuning is not offered on the global endpoint.
								config.Location = "us-central1"
							}
							if *mode == apiMode && backend.Backend == BackendVertexAI &&
								testTableItem.Parameters["model"] == "gemini-embedding-001" &&
								os.Getenv("GOOGLE_CLOUD_LOCATION") == "global" {
								// gemini-embedding-001 is not served on the Vertex global endpoint, so its
								// Vertex case runs in us-central1.
								config.Location = "us-central1"
							}
							replayClient := createReplayAPIClient(t, testTableDirectory, testTableItem, backend.name)
							if *mode == replayMode {
								config.HTTPOptions.BaseURL = replayClient.GetBaseURL()
								config.HTTPClient = replayClient.server.Client()
								if backend.Backend == BackendVertexAI {
									config.Project = "fake-project"
									config.Location = "fake-location"
									config.Credentials = &auth.Credentials{}
								} else {
									config.APIKey = "fake-api-key"
								}
							}
							client, err := NewClient(ctx, &config)
							if err != nil {
								t.Fatalf("Error creating client: %v", err)
							}

							var response []reflect.Value
							if !strings.Contains(testTableFile.TestMethod, ".") {
								customMethodKey := testName
								if customMethod, ok := customTestMethods[customMethodKey]; ok {
									skipIfLoadOnly(t)
									response = customMethod(ctx, client, testTableItem)
								} else {
									t.Skipf("Custom test method %s (%s) not supported in Go yet", testTableFile.TestMethod, customMethodKey)
									return
								}
							} else {
								method := extractMethod(t, &testTableFile, client)

								// Sanitize replay response body segments based on the method's return type.
								// This is needed because some numeric fields in the replay files might be
								// represented as strings, which causes unmarshalling errors in the Go SDK.
								for _, interaction := range replayClient.ReplayFile.Interactions {
									for _, bodySegment := range interaction.Response.BodySegments {
										sanitizeMapWithSourceType(t, method.Type().Out(0), bodySegment)
									}
								}

								args := extractArgs(ctx, t, method, &testTableFile, testTableItem)

								// Inject unknown fields to the replay file to simulate the case where the SDK adds
								// unknown fields to the response.
								// For forward compatibility tests.
								if testName == "TestTable/vertex/models/generate_content" {
									injectUnknownFields(t, replayClient)
								}
								skipIfLoadOnly(t)
								response = method.Call(args)
							}

							if *mode == apiMode {
								// Live responses are not deterministic, so assert only that the
								// call behaved as the test table says.
								wantException := extractWantException(testTableItem, backend.Backend)
								gotErr := errorFromResponse(response)

								if gotErr != nil && strings.Contains(gotErr.Error(), "429") {
									t.Skipf("Resource Exhausted (429). Skipping test instead of failing: %v", gotErr)
								}

								if wantException != "" {
									if gotErr == nil {
										t.Errorf("Calling method expected to fail but it didn't, want err: %v", wantException)
									} else if !errorMatchesWant(gotErr, wantException) {
										t.Errorf("Exception mismatch, got: %v, want it to contain: %v", gotErr, wantException)
									}
								} else if gotErr != nil {
									t.Errorf("Calling method failed unexpectedly, err: %v", gotErr)
								}
								return
							}
							// TODO(b/399217361): Re-enable response checks after replay files record using extras.
							if *mode == replayMode && testName == "models/generate_images" &&
								(testTableItem.Name == "test_all_vertexai_config_parameters" ||
									testTableItem.Name == "test_all_mldev_config_parameters") {
								return
							}
							wantException := extractWantException(testTableItem, backend.Backend)
							if wantException != "" && len(response) > 1 {
								if response[1].IsNil() {
									t.Fatalf("Calling method expected to fail but it didn't, err: %v", wantException)
								}
								gotException := response[1].Interface().(error).Error()
								if diff := cmp.Diff(gotException, wantException, cmp.Comparer(func(x, y string) bool {
									// Check the contains on both sides (x->y || y->x) because comparer has to be
									// symmetric (https://pkg.go.dev/github.com/google/go-cmp/cmp#Comparer)
									return strings.Contains(x, y) || strings.Contains(y, x)
								})); diff != "" {
									t.Errorf("Exceptions had diff (-got +want):\n%v", diff)
								}
							} else {
								// If the response is nil, it means the call was successful but the response is
								// empty. For example, batches.cancel() returns an empty response.
								if len(response) == 1 {
									return
								}
								// Assert there was no error when the call is successful.
								if !response[1].IsNil() {
									t.Fatalf("Calling method failed unexpectedly, err: %v", response[1].Interface().(error).Error())
								}
								// Assert the response when the call is successful.
								var resp any
								if response[0].Kind() == reflect.Ptr {
									resp = response[0].Elem().Interface()
								} else {
									resp = response[0].Interface()
								}
								got := convertSDKResponseToMatchReplayType(t, resp, testTableItem.IgnoreKeys)
								sanitizeGotSDKResponses(t, got)
								for _, v := range got {
									sanitizeMapWithSourceType(t, reflect.TypeOf(resp), v)
								}
								want := replayClient.LatestInteraction().Response.SDKResponseSegments
								if testTableItem.IgnoreKeys != nil {
									for _, keyToIgnore := range testTableItem.IgnoreKeys {
										for _, m := range want {
											delete(m, keyToIgnore)
										}
									}
								}

								// Format SDKHTTPResponse headers for comparison
								for _, item := range got {
									sanitizeHeadersForComparison(item)
								}
								for _, item := range want {
									sanitizeHeadersForComparison(item)
								}

								// only verifies the content-length header if exists in replay, ignores otherwise
								for i := range got {
									if len(want) <= i {
										continue
									}

									gotSDKHResponse, gotOK := got[i]["sdkHttpResponse"].(map[string]any)
									wantSDKHResponse, wantOK := want[i]["sdkHttpResponse"].(map[string]any)
									if !gotOK || !wantOK {
										continue
									}

									gotHeaders, gotOK := gotSDKHResponse["headers"].(map[string][]string)
									wantHeaders, wantOK := wantSDKHResponse["headers"].(map[string][]string)
									if !gotOK || !wantOK {
										continue
									}

									if _, existsInWant := wantHeaders["content-length"]; !existsInWant {
										delete(gotHeaders, "content-length")
									}
								}

								for _, v := range want {
									_ = convertFloat64ToString(v)
								}
								for _, v := range got {
									_ = convertFloat64ToString(v)
								}
								omitEmptyValues(want)
								omitEmptyValues(got)
								opts := cmp.Options{stringComparator(), floatComparator()}
								if diff := cmp.Diff(got, want, opts); diff != "" {
									t.Errorf("Responses had diff (-got +want):\n%v\n %v\n\n %v", diff, got, want)
								}
							}
						})
					}
				})
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func convertSDKResponseToMatchReplayType(t *testing.T, response any, ignoreKeys []string) []map[string]any {
	t.Helper()
	responseJSON, err := json.MarshalIndent([]any{response}, "", "  ")
	if err != nil {
		t.Fatal("Error marshalling gotJSON:", err)
	}
	responseMap := []map[string]any{}
	if err = json.Unmarshal(responseJSON, &responseMap); err != nil {
		t.Fatal("Error unmarshalling want:", err)
	}
	omitEmptyValues(responseMap)
	// Remove the keys in ignoreKeys
	if ignoreKeys != nil {
		for _, m := range responseMap {
			for _, keyToIgnore := range ignoreKeys {
				delete(m, keyToIgnore)
			}
		}
	}
	return responseMap
}

func injectUnknownFields(t *testing.T, replayClient *replayAPIClient) {
	t.Helper()
	var inject func(in any) int
	inject = func(in any) int {
		counter := 0
		switch in := in.(type) {
		case map[string]any:
			for _, v := range in {
				inject(v)
			}
			in["unknownFieldString"] = "unknownValue"
			in["unknownFieldNumber"] = 0
			in["unknownFieldMap"] = map[string]any{"unknownFieldString": "unknownValue"}
			in["unknownFieldArray"] = []any{map[string]any{"unknownFieldString": "unknownValue"}}
			counter++
		case []any:
			for _, v := range in {
				inject(v)
			}
		}
		return counter
	}
	for _, interaction := range replayClient.ReplayFile.Interactions {
		for _, bodySegment := range interaction.Response.BodySegments {
			// This ensures that the injection actually happened to avoid false positives test results.
			if inject(bodySegment) == 0 {
				t.Fatal("No unknown fields were injected. There must be at least one unknown field added to the body segments.")
			}
		}
	}
}
