// The MIT License (MIT)
//
// Copyright (c) 2023 Cypherpunk LLC and contributors
// Copyright (c) 2017 Ian Coleman
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, Subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or Substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package orderedmap

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestOrderedMap(t *testing.T) {
	o := New()
	o.Set("number", 3) // number
	v := o.Get("number")
	if v.(int) != 3 {
		t.Error("Set number")
	}
	o.Set("string", "x") // string
	v = o.Get("string")
	if v.(string) != "x" {
		t.Error("Set string")
	}
	o.Set("strings", []string{ // string slice
		"t",
		"u",
	})
	v = o.Get("strings")
	if v.([]string)[0] != "t" {
		t.Error("Set strings first index")
	}
	if v.([]string)[1] != "u" {
		t.Error("Set strings second index")
	}
	o.Set("mixed", []any{ // mixed slice
		1,
		"1",
	})
	v = o.Get("mixed")
	if v.([]any)[0].(int) != 1 {
		t.Error("Set mixed int")
	}
	if v.([]any)[1].(string) != "1" {
		t.Error("Set mixed string")
	}

	// overriding existing key
	o.Set("number", 4)
	v = o.Get("number")
	if v.(int) != 4 {
		t.Error("Override existing key")
	}

	// Keys method
	keys := o.Keys()
	expectedKeys := []string{
		"number",
		"string",
		"strings",
		"mixed",
	}
	for i, key := range keys {
		if key != expectedKeys[i] {
			t.Error("Keys method", key, "!=", expectedKeys[i])
		}
	}

	// Values method
	values := o.Values()
	expectedValues := []any{
		4, // 3 is overwritten
		"x",
		[]string{"t", "u"},
		[]any{1, "1"},
	}
	for i, val := range values {
		if !reflect.DeepEqual(expectedValues[i], val) {
			t.Error("Values method", expectedValues[i], "!=", val)
		}
	}

	// KeysValues method
	kv := o.KeysValues()
	ekv := map[string]any{
		"number":  4, // 3 is overwritten
		"string":  "x",
		"strings": []string{"t", "u"},
		"mixed":   []any{1, "1"},
	}

	if !reflect.DeepEqual(kv, ekv) {
		t.Error("KeysValues method is incorrect")
	}

}

// TODO fixthis
func TestOrderedMapDelete(t *testing.T) {
	o := New()
	o.Set("strings", "stringValue")
	o.Delete("strings")
	o.Delete("not a key being used")
	_ = o.Get("strings")
	if len(o.Keys()) != 0 { // Demonstrates that delete isn't set to nil, but is removed.
		t.Error("Delete did not remove 'strings' key")
	}
}

func TestBlankMarshalJSON(t *testing.T) {
	o := New()
	// blank map
	b, err := json.Marshal(o)
	if err != nil {
		t.Error("Marshalling blank map to json", err)
	}
	s := string(b)
	// check json is correctly ordered
	if s != `{}` {
		t.Error("JSON Marshaling blank map value is incorrect", s)
	}
	// convert to indented json
	bi, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		t.Error("Marshalling indented json for blank map", err)
	}

	ei := `{}`
	if string(bi) != ei {
		t.Error("JSON MarshalIndent blank map value is incorrect", ei)
	}
}

func TestMarshalJSON(t *testing.T) {
	o := New()
	o.Set("number", 3)                    // number
	o.Set("string", "x")                  // string
	o.Set("specialstring", "\\.<>[]{}_-") // string
	o.Set("number", 4)                    // new value keeps key in old position
	// keys not sorted alphabetically
	o.Set("z", 1)
	o.Set("a", 2)
	o.Set("b", 3)
	o.Set("slice", []any{ // slice
		"1",
		1,
	})

	v := New()
	v.Set("e", 1)
	v.Set("a", 2)
	o.Set("orderedmap", v)
	o.Set("test\n\r\t\\\"ing", 9) // escape key

	// convert to indented json
	bi, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		t.Error("Marshalling indented json", err)
	}
	ei := `{
  "number": 4,
  "string": "x",
  "specialstring": "\\.\u003c\u003e[]{}_-",
  "z": 1,
  "a": 2,
  "b": 3,
  "slice": [
    "1",
    1
  ],
  "orderedmap": {
    "e": 1,
    "a": 2
  },
  "test\n\r\t\\\"ing": 9
}`
	if ei != string(bi) {
		t.Error("JSON MarshalIndent value is incorrect", ei)
	}
}

func TestMarshalJSONNoEscapeHTML(t *testing.T) {
	o := New()
	// string special characters
	o.Set("specialstring", "\\.<>[]{}_-")
	// convert to json
	b, err := o.MarshalJSON()
	if err != nil {
		t.Error("Marshalling json", err)
	}
	s := string(b)
	// check json is correctly ordered
	if s != `{"specialstring":"\\.<>[]{}_-"}` {
		t.Error("JSON Marshal value is incorrect", s)
	}
}

func TestMarshalJSONNoEscapeHTMLRecursive(t *testing.T) {
	src := `{"x":"<>","y":[{"z":["<>"]}]}`
	o := New()
	err := json.Unmarshal([]byte(src), &o)
	if err != nil {
		t.Error("JSON Unmarshal error with special chars", err)
	}
	b, err := o.MarshalJSON()
	if err != nil {
		t.Error("Marshalling json", err)
	}
	s := string(b)
	if s != src {
		t.Error("JSON Marshal value is incorrect", s)
	}
}

func TestUnmarshalJSON(t *testing.T) {
	s := `{
  "number": 4,
  "string": "x",
  "z": 1,
  "a": "should not break with unclosed { character in value",
  "b": 3,
  "slice": [
    "1",
    1
  ],
  "orderedmap": {
    "e": 1,
    "a { nested key with brace": "with a }}}} }} {{{ brace value",
	"after": {
		"link": "test {{{ with even deeper nested braces }"
	}
  },
  "test\"ing": 9,
  "after": 1,
  "multitype_array": [
    "test",
	1,
	{ "map": "obj", "it" : 5, ":colon in key": "colon: in value" },
	[{"inner": "map"}]
  ],
  "should not break with { character in key": 1
}`
	o := New()
	err := json.Unmarshal([]byte(s), &o)
	if err != nil {
		t.Error("JSON Unmarshal error", err)
	}
	// Check the root keys
	expectedKeys := []string{
		"number",
		"string",
		"z",
		"a",
		"b",
		"slice",
		"orderedmap",
		"test\"ing",
		"after",
		"multitype_array",
		"should not break with { character in key",
	}
	k := o.Keys()
	for i := range k {
		if k[i] != expectedKeys[i] {
			t.Error("Unmarshal root key order", i, k[i], "!=", expectedKeys[i])
		}
	}
	// Check nested maps are converted to orderedmaps
	// nested 1 level deep
	expectedKeys = []string{
		"e",
		"a { nested key with brace",
		"after",
	}
	vi := o.Get("orderedmap")
	v := vi.(OrderedMap) // panics if not correct type
	k = v.Keys()
	for i := range k {
		if k[i] != expectedKeys[i] {
			t.Error("Key order for nested map 1 deep ", i, k[i], "!=", expectedKeys[i])
		}
	}
	// nested 2 levels deep
	expectedKeys = []string{
		"link",
	}
	vi = v.Get("after")
	v = vi.(OrderedMap) // panics if not correct type
	k = v.Keys()
	for i := range k {
		if k[i] != expectedKeys[i] {
			t.Error("Key order for nested map 2 deep", i, k[i], "!=", expectedKeys[i])
		}
	}
	// multitype array
	expectedKeys = []string{
		"map",
		"it",
		":colon in key",
	}
	vislice := o.Get("multitype_array")
	vslice := vislice.([]any) // panics if not correct type
	vmap := vslice[2].(OrderedMap)
	k = vmap.Keys()
	for i := range k {
		if k[i] != expectedKeys[i] {
			t.Error("Key order for nested map 2 deep", i, k[i], "!=", expectedKeys[i])
		}
	}
	// nested map 3 deep
	vislice = o.Get("multitype_array")
	vslice = vislice.([]any) // panics if not correct type
	expectedKeys = []string{"inner"}
	vinnerslice := vslice[3].([]any)
	vinnermap := vinnerslice[0].(OrderedMap)
	k = vinnermap.Keys()
	for i := range k {
		if k[i] != expectedKeys[i] {
			t.Error("Key order for nested map 3 deep", i, k[i], "!=", expectedKeys[i])
		}
	}
}

// TestOrderedMapUnmarshalJSONDuplicate tests that orderedMap errors on
// duplicate JSON fields.
func TestOrderedMapUnmarshalJSONDuplicate(t *testing.T) {
	s := `{
		"a": [{}, []],
		"b": {"x":[1]},
		"c": "x",
		"d": {"x":1},
		"b": [{"x":[]}]
	}`
	o := New()
	err := json.Unmarshal([]byte(s), &o)
	if err == nil {
		t.Errorf("orderedMap unmarshal did not error on duplicate key")
	} else if !errors.Is(err, ErrJSONDuplicate) {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestUnmarshalJSONNull(t *testing.T) {
	// json.Unmarshal into a *OrderedMap (not **OrderedMap). Passing &o would
	// set o to nil without calling UnmarshalJSON.
	o := New()
	o.Set("a", 1)
	if err := json.Unmarshal([]byte("null"), o); err != nil {
		t.Fatal(err)
	}
	if len(o.Keys()) != 0 {
		t.Fatalf("keys after null: %v", o.Keys())
	}
	if vals := o.Values(); len(vals) != 0 {
		t.Fatalf("values after null: %v", vals)
	}

	o = New()
	o.Set("a", 1)
	if err := json.Unmarshal([]byte(" \nnull\t"), o); err != nil {
		t.Fatal(err)
	}
	if len(o.Keys()) != 0 {
		t.Fatalf("keys after padded null: %v", o.Keys())
	}

	b, err := o.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{}` {
		t.Fatalf("marshal empty after null: %q", b)
	}
}

func TestUnmarshalJSONSpecialChars(t *testing.T) {
	s := `{ " \u0041\n\r\t\\\\\\\\\\\\ "  : { "\\\\\\" : "\\\\\"\\" }, "\\":  " \\\\ test ", "\n": "\r" }`
	o := New()
	err := json.Unmarshal([]byte(s), &o)
	if err != nil {
		t.Error("JSON Unmarshal error with special chars", err)
	}
	expectedKeys := []string{
		" \u0041\n\r\t\\\\\\\\\\\\ ",
		"\\",
		"\n",
	}
	keys := o.Keys()
	if len(keys) != len(expectedKeys) {
		t.Error("Unmarshal key count", len(keys), "!=", len(expectedKeys))
	}
	for i, key := range keys {
		if key != expectedKeys[i] {
			t.Errorf("Unmarshal root key order: %d, %q != %q", i, key, expectedKeys[i])
		}
	}
}

func TestUnmarshalJSONArrayOfMaps(t *testing.T) {
	s := `
{
  "name": "test",
  "percent": 6,
  "breakdown": [
    {
      "name": "a",
      "percent": 0.9
    },
    {
      "name": "b",
      "percent": 0.9
    },
    {
      "name": "d",
      "percent": 0.4
    },
    {
      "name": "e",
      "percent": 2.7
    }
  ]
}
`
	o := New()
	err := json.Unmarshal([]byte(s), &o)
	if err != nil {
		t.Error("JSON Unmarshal error", err)
	}
	// Check the root keys
	expectedKeys := []string{
		"name",
		"percent",
		"breakdown",
	}
	k := o.Keys()
	for i := range k {
		if k[i] != expectedKeys[i] {
			t.Error("Unmarshal root key order", i, k[i], "!=", expectedKeys[i])
		}
	}
	// Check nested maps are converted to orderedMaps
	// nested 1 level deep
	expectedKeys = []string{
		"name",
		"percent",
	}
	vi := o.Get("breakdown")
	vs := vi.([]any)
	for _, vInterface := range vs {
		v := vInterface.(OrderedMap)
		k = v.Keys()
		for i := range k {
			if k[i] != expectedKeys[i] {
				t.Error("Key order for nested map 1 deep ", i, k[i], "!=", expectedKeys[i])
			}
		}
	}
}

func TestUnmarshalJSONStruct(t *testing.T) {
	var v struct {
		Data *OrderedMap `json:"data"`
	}

	err := json.Unmarshal([]byte(`{ "data": { "x": 1 } }`), &v)
	if err != nil {
		t.Fatalf("JSON unmarshal error: %v", err)
	}

	x := v.Data.Get("x")
	if x != float64(1) {
		t.Errorf("unexpected value: %#v", x)
	}
}

func TestOrderedMap_SortKeys(t *testing.T) {
	s := `
{
  "b": 2,
  "a": 1,
  "c": 3
}
`
	o := New()
	json.Unmarshal([]byte(s), &o)

	o.SortKeys(sort.Strings)

	// Check the root keys
	expectedKeys := []string{
		"a",
		"b",
		"c",
	}
	k := o.Keys()
	for i := range k {
		if k[i] != expectedKeys[i] {
			t.Error("SortKeys root key order", i, k[i], "!=", expectedKeys[i])
		}
	}
}

func TestOrderedMap_Sort(t *testing.T) {
	s := `
{
  "b": 2,
  "a": 1,
  "c": 3
}
`
	o := New()
	json.Unmarshal([]byte(s), &o)
	o.Sort(func(a *pair, b *pair) bool {
		return a.value.(float64) > b.value.(float64)
	})

	// Check the root keys
	expectedKeys := []string{
		"c",
		"b",
		"a",
	}
	k := o.Keys()
	for i := range k {
		if k[i] != expectedKeys[i] {
			t.Error("Sort root key order", i, k[i], "!=", expectedKeys[i])
		}
	}
}

// https://github.com/iancoleman/orderedmap/issues/11
func TestOrderedMap_empty_array(t *testing.T) {
	srcStr := `{"x":[]}`
	src := []byte(srcStr)
	om := New()
	json.Unmarshal(src, om)
	bs, _ := json.Marshal(om)
	marshalledStr := string(bs)
	if marshalledStr != srcStr {
		t.Error("Empty array does not serialize to json correctly")
		t.Error("Expect", srcStr)
		t.Error("Got", marshalledStr)
	}
}

// Inspired by
// https://github.com/iancoleman/orderedmap/issues/11
// but using empty maps instead of empty slices
func TestOrderedMap_empty_map(t *testing.T) {
	srcStr := `{"x":{}}`
	src := []byte(srcStr)
	om := New()
	json.Unmarshal(src, om)
	bs, _ := json.Marshal(om)
	marshalledStr := string(bs)
	if marshalledStr != srcStr {
		t.Error("Empty map does not serialize to json correctly")
		t.Error("Expect", srcStr)
		t.Error("Got", marshalledStr)
	}
}

func TestErrJSONDuplicate(t *testing.T) {
	plain := fmt.Errorf("orderedmap: JSON duplicate field %q", "a")
	if errors.Is(plain, ErrJSONDuplicate) {
		t.Fatal("plain fmt.Errorf should not match ErrJSONDuplicate")
	}
	var de *DuplicateFieldError
	if errors.As(plain, &de) {
		t.Fatal("plain fmt.Errorf should not match DuplicateFieldError")
	}

	err := CheckDuplicate(json.NewDecoder(strings.NewReader(`{"a":1,"a":2}`)))
	if err == nil {
		t.Fatal("expected duplicate error")
	}
	if !errors.Is(err, ErrJSONDuplicate) {
		t.Fatalf("errors.Is failed: %v", err)
	}
	if !errors.As(err, &de) {
		t.Fatalf("errors.As failed: %v", err)
	}
	if de.Field != "a" {
		t.Fatalf("Field = %q, want a", de.Field)
	}
	if err.Error() != `orderedmap: JSON duplicate field "a"` {
		t.Fatalf("Error() = %q", err.Error())
	}
}

func TestMarshalJSONNoNewlines(t *testing.T) {
	o := New()
	o.Set("a", 1)
	o.Set("b", "x\ny")
	b, err := o.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "\n") {
		t.Errorf("MarshalJSON left newlines: %q", b)
	}
	if string(b) != `{"a":1,"b":"x\ny"}` {
		t.Errorf("MarshalJSON = %s", b)
	}
}

func TestUnmarshalJSONStrict(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		dup      bool // expect a duplicate-name error
	}{
		{"duplicate", `{"a":1,"a":2}`, true},
		{"escaped duplicate", `{"a":1,"\u0061":2}`, true},
		{"nested duplicate", `{"a":[{"b":1,"b":2}]}`, true},
		{"invalid UTF-8 value", "{\"a\":\"\xff\"}", false},
		{"invalid UTF-8 name", "{\"\xff\":1}", false},
		{"lone surrogate", `{"a":"\ud800"}`, false},
		{"trailing data", `{"a":1} {"b":2}`, false},
	} {
		o := New()
		err := o.UnmarshalJSON([]byte(tc.in))
		if err == nil {
			t.Errorf("%s: expected error", tc.name)
		} else if errors.Is(err, ErrJSONDuplicate) != tc.dup {
			t.Errorf("%s: duplicate=%v, want %v: %v", tc.name, !tc.dup, tc.dup, err)
		}
	}
}

func TestGetOK(t *testing.T) {
	o := New()
	o.Set("a", nil)
	if v, ok := o.GetOK("a"); !ok || v != nil {
		t.Errorf("GetOK(a) = %v, %v; want nil, true", v, ok)
	}
	if v, ok := o.GetOK("missing"); ok || v != nil {
		t.Errorf("GetOK(missing) = %v, %v; want nil, false", v, ok)
	}
	o.Delete("a")
	if _, ok := o.GetOK("a"); ok {
		t.Error("GetOK(a) after Delete: want false")
	}
}
