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
	"testing"

	"google.golang.org/genai"
)

func TestCountTokensWithFunctionDeclarationResponseAndSchemaFields(t *testing.T) {
	tok, err := NewLocalTokenizer("gemini-2.5-flash")
	if err != nil {
		t.Fatal(err)
	}

	count := func(date, response *genai.Schema) int32 {
		t.Helper()
		fd := &genai.FunctionDeclaration{
			Name:     "get_weather",
			Response: response,
			Parameters: &genai.Schema{
				Type:       genai.TypeObject,
				Properties: map[string]*genai.Schema{"date": date},
			},
		}
		res, err := tok.CountTokens(genai.Text("What is the weather in Paris?"),
			&genai.CountTokensConfig{
				Tools: []*genai.Tool{{FunctionDeclarations: []*genai.FunctionDeclaration{fd}}},
			})
		if err != nil {
			t.Fatal(err)
		}
		return res.TotalTokens
	}

	plain := &genai.Schema{Type: genai.TypeString}
	rich := &genai.Schema{Type: genai.TypeString, Format: "date-time", Example: "2026-12-24T09:00:00Z"}
	response := &genai.Schema{
		Type:        genai.TypeObject,
		Description: "Current weather conditions",
		Properties: map[string]*genai.Schema{
			"temp": {Type: genai.TypeNumber, Description: "Temperature in Celsius"},
		},
	}

	base := count(plain, nil)
	if base != 11 {
		t.Errorf("count without Response, Format or Example = %d, want 11", base)
	}
	if got := count(plain, response); got != 18 {
		t.Errorf("count with FunctionDeclaration.Response = %d, want 18", got)
	}
	if got := count(rich, nil); got != 34 {
		t.Errorf("count with Schema.Format and Schema.Example = %d, want 34", got)
	}
}

func TestTextsAccumulatorSchemaFields(t *testing.T) {
	ta := newTextsAccumulator()
	ta.addTools([]*genai.Tool{{
		FunctionDeclarations: []*genai.FunctionDeclaration{{
			Name: "get_weather",
			Parameters: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"date": {Type: genai.TypeString, Format: "date-time", Example: "2026-12-24T09:00:00Z"},
				},
			},
			Response: &genai.Schema{
				Type:        genai.TypeObject,
				Description: "Current weather conditions",
				Properties: map[string]*genai.Schema{
					"temp": {Type: genai.TypeNumber, Description: "Temperature in Celsius", Format: "float", Example: "21.5"},
				},
			},
		}},
	}})

	got := ta.getTexts()
	want := []string{
		"get_weather",
		"date", "date-time", "2026-12-24T09:00:00Z",
		"Current weather conditions", "temp", "float", "Temperature in Celsius", "21.5",
	}
	if len(got) != len(want) {
		t.Fatalf("getTexts() = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("getTexts()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestTextsAccumulatorSchemaExampleTraversal(t *testing.T) {
	ta := newTextsAccumulator()
	ta.addSchema(&genai.Schema{
		Example: map[string]any{
			"city": "Paris",
			"days": []any{"today", "tomorrow"},
		},
	})

	got := map[string]int{}
	for _, text := range ta.getTexts() {
		got[text]++
	}
	want := map[string]int{"city": 1, "Paris": 1, "days": 1, "today": 1, "tomorrow": 1}
	if len(got) != len(want) {
		t.Fatalf("getTexts() = %v, want %v", got, want)
	}
	for text, n := range want {
		if got[text] != n {
			t.Errorf("getTexts() count for %q = %d, want %d", text, got[text], n)
		}
	}
}
