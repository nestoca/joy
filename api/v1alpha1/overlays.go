package v1alpha1

import (
	"cmp"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"

	jsonpatch "github.com/evanphx/json-patch/v5"
	"github.com/yokecd/yoke/pkg/openapi"
	apiext "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	sigsyaml "sigs.k8s.io/yaml"

	"github.com/nestoca/joy/internal/yml"
)

type Overlay struct {
	metav1.TypeMeta
	metav1.ObjectMeta `json:"metadata"`
	Spec              OverlaySpec `json:"spec"`
	File              *yml.File   `json:"-"`
}

type OverlaySpec struct {
	// Overlays should specify a priority that will be applied in ascending order.
	Priority int `json:"priority"`
	// Selector is used to match overlays againt a set of labels to determine if a given overlay should apply.
	Selector *metav1.LabelSelector `json:"selector"`
	// Patches represents a set of json patches to apply. Takes precedence over
	Patch OverlayPatch `json:"patch,omitzero"`
}

type OverlayPatch struct {
	JSONPatch []JSONPatch    `json:"json,omitzero"`
	Merge     map[string]any `json:"merge,omitzero"`
}

func (OverlayPatch) OpenAPISchema() *apiext.JSONSchemaProps {
	type alt OverlayPatch
	schema := openapi.SchemaFor[alt]()
	schema.XValidations = apiext.ValidationRules{
		{
			Rule:    "has(self.json) != has(self.merge)",
			Message: "json and merge patches are mutually exclusive and one is required",
		},
	}
	return schema
}

type JSONPatch struct {
	Operation string `json:"op" Enum:"add,remove,replace,copy,move,test"`
	Path      string `json:"path"`
	From      string `json:"from,omitzero"`
	Value     any    `json:"value,omitzero"`
}

// NewOverlay creates a new overlay from given yaml file.
func NewOverlay(file *yml.File) (*Overlay, error) {
	data, err := file.Yaml()
	if err != nil {
		return nil, err
	}
	var overlay Overlay
	if err := sigsyaml.UnmarshalStrict(data, &overlay); err != nil {
		return nil, fmt.Errorf("unmarshalling project: %w", err)
	}
	overlay.File = file
	return &overlay, nil
}

type Overlays []*Overlay

func (overlays Overlays) Apply(value map[string]any) (map[string]any, error) {
	if len(overlays) == 0 {
		return value, nil
	}

	doc, err := jsonv2.Marshal(value, marshalFloats)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal value: %w", err)
	}

	for _, overlay := range slices.SortedFunc(slices.Values(overlays), func(a, b *Overlay) int {
		return cmp.Or(
			cmp.Compare(a.Spec.Priority, b.Spec.Priority),
			cmp.Compare(a.Name, b.Name),
		)
	}) {
		if patches := overlay.Spec.Patch.JSONPatch; patches != nil {
			data, err := jsonv2.Marshal(patches, marshalFloats)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal json patch: %w", err)
			}
			patch, err := jsonpatch.DecodePatch(data)
			if err != nil {
				return nil, fmt.Errorf("failed to decode json patch: %w", err)
			}
			doc, err = patch.Apply(doc)
			if err != nil {
				return nil, fmt.Errorf("failed to apply json patch: %w", err)
			}
			continue
		}
		if merge := overlay.Spec.Patch.Merge; merge != nil {
			patch, err := json.Marshal(merge)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal merge patch: %w", err)
			}
			doc, err = jsonpatch.MergePatch(doc, patch)
			if err != nil {
				return nil, fmt.Errorf("failed to apply merge patch: %w", err)
			}
		}
	}

	var result map[string]any
	if err := jsonv2.Unmarshal(doc, &result, unmarshalNumbers); err != nil {
		return nil, fmt.Errorf("failed to unmarshal final result: %w", err)
	}

	return result, nil
}

func (overlays Overlays) Match(set map[string]string) (Overlays, error) {
	result := make(Overlays, 0, len(overlays))
	for _, overlay := range overlays {
		selector, err := metav1.LabelSelectorAsSelector(overlay.Spec.Selector)
		if err != nil {
			return nil, fmt.Errorf("invalid label selector: %w", err)
		}
		if selector.Matches(labels.Set(set)) {
			result = append(result, overlay)
		}
	}
	return result, nil
}

func IsValidOverlay(apiVersion, kind string) bool {
	return apiVersion == GroupVersion.Identifier() && kind == OverlayKind
}

var (
	// marshalFloats formats floats such trailing .0 if they would otherwise marhsal to an ambiguous value like a round integer.
	// This allows us to disambiguate ints from floats when unmarshalling.
	marshalFloats = jsonv2.WithMarshalers(jsonv2.MarshalToFunc(func(enc *jsontext.Encoder, f float64) error {
		if math.Floor(f) == f {
			return enc.WriteValue(jsontext.Value(strconv.Itoa(int(f)) + ".0"))
		}
		return enc.WriteValue(jsontext.Value(strconv.FormatFloat(f, 'G', -1, 64)))
	}))
	// unmarshalNumbers disambiguates between floats and  integers. Must be used from json that has been marshalled with marshalFloats.
	unmarshalNumbers = jsonv2.WithUnmarshalers(jsonv2.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *any) error {
		if dec.PeekKind() != jsontext.KindNumber {
			return errors.ErrUnsupported
		}
		token, err := dec.ReadToken()
		if err != nil {
			return err
		}
		if value, err := strconv.Atoi(token.String()); err == nil {
			*v = value
			return nil
		}
		value, err := token.Float()
		if err != nil {
			return err
		}
		*v = value
		return nil
	}))
)
