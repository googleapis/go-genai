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
	"testing"

	"google.golang.org/genai"
)

func TestComputeTokensDecodesSentencePieceMarker(t *testing.T) {
	tok, err := NewLocalTokenizer("gemini-2.5-flash")
	if err != nil {
		t.Fatal(err)
	}

	input := "What is your name?\n\tok"
	got, err := tok.ComputeTokens([]*genai.Content{genai.NewContentFromText(input, "user")})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.TokensInfo) != 1 {
		t.Fatalf("got %d TokensInfo, want 1", len(got.TokensInfo))
	}

	info := got.TokensInfo[0]
	want := []string{"What", " is", " your", " name", "?", "\n", "\t", "ok"}
	if len(info.Tokens) != len(want) {
		t.Fatalf("got %d tokens %q, want %d %q", len(info.Tokens), info.Tokens, len(want), want)
	}
	for i, b := range info.Tokens {
		if string(b) != want[i] {
			t.Errorf("token %d (id %d) = %q, want %q", i, info.TokenIDs[i], b, want[i])
		}
	}
}

func TestComputeTokensDecodesByteFallbackPieces(t *testing.T) {
	tok, err := NewLocalTokenizer("gemini-2.5-flash")
	if err != nil {
		t.Fatal(err)
	}

	input := "I \U0001D518 \uA66E \U0001F600"
	got, err := tok.ComputeTokens([]*genai.Content{genai.NewContentFromText(input, "user")})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.TokensInfo) != 1 {
		t.Fatalf("got %d TokensInfo, want 1", len(got.TokensInfo))
	}

	info := got.TokensInfo[0]

	// Each byte-fallback piece must decode to its raw byte, so joining all
	// token bytes reproduces the input.
	var joined []byte
	for i, b := range info.Tokens {
		if bytes.Contains(b, []byte("<0x")) {
			t.Errorf("token %d (id %d) still has a byte-fallback piece name: %q", i, info.TokenIDs[i], b)
		}
		joined = append(joined, b...)
	}
	if string(joined) != input {
		t.Errorf("joined tokens = %q, want %q", joined, input)
	}

	want := [][]byte{
		[]byte("I"), []byte(" "),
		{0xF0}, {0x9D}, {0x94}, {0x98}, []byte(" "),
		{0xEA}, {0x99}, {0xAE}, []byte(" 😀"),
	}
	if len(info.Tokens) != len(want) {
		t.Fatalf("got %d tokens %q, want %d", len(info.Tokens), info.Tokens, len(want))
	}
	for i, b := range info.Tokens {
		if !bytes.Equal(b, want[i]) {
			t.Errorf("token %d (id %d) = %q, want %q", i, info.TokenIDs[i], b, want[i])
		}
	}
}

func TestTokenTextToBytes(t *testing.T) {
	tests := []struct {
		text string
		want []byte
	}{
		{"What", []byte("What")},
		{"\u2581is", []byte(" is")},
		{"\u2581", []byte(" ")},
		{"<0xF0>", []byte{0xF0}},
		{"<0x00>", []byte{0x00}},
		{"<0xZZ>", []byte("<0xZZ>")},
		{"<0xF>", []byte("<0xF>")},
	}
	for _, tt := range tests {
		if got := tokenTextToBytes(tt.text); !bytes.Equal(got, tt.want) {
			t.Errorf("tokenTextToBytes(%q) = %q, want %q", tt.text, got, tt.want)
		}
	}
}
