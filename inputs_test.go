package mdma_test

import (
	"errors"
	"testing"

	mdma "github.com/Dastfox/mdma-go"
)

const inputsTestSource = `@inputs
title: string
count: number = 3
tags: string[] = []
draft: boolean

<body>
{title}
`

func TestGetInputsReturnsDeclaredInputsInOrder(t *testing.T) {
	inputs, err := mdma.GetInputs(inputsTestSource)
	if err != nil {
		t.Fatalf("GetInputs: %v", err)
	}
	wantNames := []string{"title", "count", "tags", "draft"}
	wantTypes := []string{"string", "number", "string[]", "boolean"}
	if len(inputs) != len(wantNames) {
		t.Fatalf("got %d inputs, want %d", len(inputs), len(wantNames))
	}
	for i, decl := range inputs {
		if decl.Name != wantNames[i] || decl.Type != wantTypes[i] {
			t.Fatalf("inputs[%d] = %+v, want name=%q type=%q", i, decl, wantNames[i], wantTypes[i])
		}
	}
}

func TestGetInputsCarriesDefaults(t *testing.T) {
	inputs, err := mdma.GetInputs(inputsTestSource)
	if err != nil {
		t.Fatalf("GetInputs: %v", err)
	}
	byName := map[string]mdma.InputDecl{}
	for _, d := range inputs {
		byName[d.Name] = d
	}
	if !byName["count"].HasDefault || byName["count"].Default.(float64) != 3 {
		t.Fatalf("count default = %+v", byName["count"])
	}
	tagsDefault, ok := byName["tags"].Default.([]any)
	if !byName["tags"].HasDefault || !ok || len(tagsDefault) != 0 {
		t.Fatalf("tags default = %+v", byName["tags"])
	}
	if byName["title"].HasDefault {
		t.Fatalf("title should not have a default")
	}
}

func TestValidateInputsReturnsResolvedInputsWithDefaults(t *testing.T) {
	resolved, err := mdma.ValidateInputs(inputsTestSource, map[string]any{"title": "Hi", "draft": false})
	if err != nil {
		t.Fatalf("ValidateInputs: %v", err)
	}
	if resolved["title"] != "Hi" || resolved["count"] != 3.0 || resolved["draft"] != false {
		t.Fatalf("resolved = %+v", resolved)
	}
	tags, ok := resolved["tags"].([]any)
	if !ok || len(tags) != 0 {
		t.Fatalf("resolved[tags] = %+v", resolved["tags"])
	}
}

func TestValidateInputsMissingRequiredInput(t *testing.T) {
	_, err := mdma.ValidateInputs(inputsTestSource, map[string]any{"title": "Hi"})
	var missing *mdma.MissingInputError
	if !errors.As(err, &missing) {
		t.Fatalf("expected *mdma.MissingInputError, got %T (%v)", err, err)
	}
}

func TestValidateInputsMistypedInput(t *testing.T) {
	_, err := mdma.ValidateInputs(inputsTestSource, map[string]any{"title": 1.0, "draft": false})
	var terr *mdma.TypeError
	if !errors.As(err, &terr) {
		t.Fatalf("expected *mdma.TypeError, got %T (%v)", err, err)
	}
}

func TestValidateInputsIgnoresUndeclaredInputs(t *testing.T) {
	resolved, err := mdma.ValidateInputs(inputsTestSource, map[string]any{"title": "Hi", "draft": true, "extra": "x"})
	if err != nil {
		t.Fatalf("ValidateInputs: %v", err)
	}
	if _, ok := resolved["extra"]; ok {
		t.Fatalf("resolved should not contain 'extra': %+v", resolved)
	}
}

func TestValidateInputsDefaultsToEmpty(t *testing.T) {
	source := "@inputs\nname: string = \"x\"\n\n<body>\n{name}\n"
	resolved, err := mdma.ValidateInputs(source, nil)
	if err != nil {
		t.Fatalf("ValidateInputs: %v", err)
	}
	if resolved["name"] != "x" {
		t.Fatalf("resolved = %+v", resolved)
	}
}
