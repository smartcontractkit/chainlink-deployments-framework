package renderer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/smartcontractkit/chainlink-deployments-framework/engine/cld/mcms/proposalanalysis/analyzer"
	experimentalanalyzer "github.com/smartcontractkit/chainlink-deployments-framework/experimental/analyzer"
)

// valueNode is a decoded value as a tree: a leaf, struct fields or array items.
type valueNode struct {
	Kind   valueKind
	Leaf   string
	Fields []valueField
	Items  []valueNode
}

type valueField struct {
	Name  string
	Type  string
	Value valueNode
}

type valueKind string

const (
	valueKindLeaf   valueKind = "leaf"
	valueKindStruct valueKind = "struct"
	valueKindArray  valueKind = "array"
)

// paramValueTree keeps formatParam's comma grouping for top-level integers.
func paramValueTree(param analyzer.AnalyzedParameter) valueNode {
	if strings.Contains(param.Type(), "int") {
		if n := toValueTree(param.Value()); n.Kind == valueKindLeaf {
			return valueNode{Kind: valueKindLeaf, Leaf: formatParam(param)}
		}
	}

	return toValueTree(param.Value())
}

func toValueTree(v any) valueNode {
	switch val := v.(type) {
	case experimentalanalyzer.StructField:
		fields := make([]valueField, 0, len(val.GetFields()))
		for _, f := range val.GetFields() {
			fields = append(fields, valueField{Name: f.Name, Type: f.TypeName, Value: toValueTree(f.Value)})
		}

		return valueNode{Kind: valueKindStruct, Fields: fields}
	case experimentalanalyzer.ArrayField:
		items := make([]valueNode, 0, len(val.GetElements()))
		for _, e := range val.GetElements() {
			items = append(items, toValueTree(e))
		}

		return valueNode{Kind: valueKindArray, Items: items}
	}

	s := formatValue(v)
	if strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
		// formatValue renders Go structs, slices and maps as JSON; decode it
		// keeping key order.
		if n, err := jsonValueTree(s); err == nil {
			return n
		}
	}

	return valueNode{Kind: valueKindLeaf, Leaf: s}
}

// jsonValueTree decodes JSON, keeping object key order.
func jsonValueTree(s string) (valueNode, error) {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()

	n, err := decodeJSONValue(dec)
	if err != nil {
		return valueNode{}, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return valueNode{}, errors.New("trailing data after JSON value")
	}

	return n, nil
}

func decodeJSONValue(dec *json.Decoder) (valueNode, error) {
	tok, err := dec.Token()
	if err != nil {
		return valueNode{}, err
	}

	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			n := valueNode{Kind: valueKindStruct, Fields: []valueField{}}
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return valueNode{}, err
				}
				key, ok := keyTok.(string)
				if !ok {
					return valueNode{}, fmt.Errorf("unexpected object key %v", keyTok)
				}
				child, err := decodeJSONValue(dec)
				if err != nil {
					return valueNode{}, err
				}
				n.Fields = append(n.Fields, valueField{Name: key, Value: child})
			}
			_, err := dec.Token() // '}'

			return n, err
		case '[':
			n := valueNode{Kind: valueKindArray, Items: []valueNode{}}
			for dec.More() {
				child, err := decodeJSONValue(dec)
				if err != nil {
					return valueNode{}, err
				}
				n.Items = append(n.Items, child)
			}
			_, err := dec.Token() // ']'

			return n, err
		default:
			return valueNode{}, fmt.Errorf("unexpected delimiter %v", t)
		}
	case nil:
		return valueNode{Kind: valueKindLeaf, Leaf: "null"}, nil
	case string:
		return valueNode{Kind: valueKindLeaf, Leaf: t}, nil
	case bool:
		return valueNode{Kind: valueKindLeaf, Leaf: strconv.FormatBool(t)}, nil
	case json.Number:
		return valueNode{Kind: valueKindLeaf, Leaf: t.String()}, nil
	default:
		var buf bytes.Buffer
		fmt.Fprint(&buf, t)

		return valueNode{Kind: valueKindLeaf, Leaf: buf.String()}, nil
	}
}
