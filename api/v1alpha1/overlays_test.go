package v1alpha1_test

import (
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"flag"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yokecd/yoke/pkg/openapi"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/nestoca/joy/api/v1alpha1"
)

func TestOverlaysApply(t *testing.T) {
	cases := []struct {
		Name     string
		Value    map[string]any
		Overlays v1alpha1.Overlays
		Expected map[string]any
	}{
		{
			Name:  "merge patch",
			Value: map[string]any{"image": "app:v1", "env": map[string]any{"LOG": "info", "DEBUG": "true"}},
			Overlays: v1alpha1.Overlays{
				{
					Name: "merge",
					Spec: v1alpha1.OverlaySpec{
						Patch: v1alpha1.OverlayPatch{
							Merge: map[string]any{
								"image": "app:v2",
								"env":   map[string]any{"DEBUG": nil, "FOO": "bar"},
							},
						},
					},
				},
			},
			Expected: map[string]any{"image": "app:v2", "env": map[string]any{"LOG": "info", "FOO": "bar"}},
		},
		{
			Name:  "json patch",
			Value: map[string]any{"image": "app:v1", "args": []any{"--a"}},
			Overlays: v1alpha1.Overlays{
				{
					Name: "json",
					Spec: v1alpha1.OverlaySpec{
						Patch: v1alpha1.OverlayPatch{
							JSONPatch: []v1alpha1.JSONPatch{
								{Operation: "replace", Path: "/image", Value: "app:v2"},
								{Operation: "add", Path: "/args/-", Value: "--b"},
							},
						},
					},
				},
			},
			Expected: map[string]any{"image": "app:v2", "args": []any{"--a", "--b"}},
		},
		{
			Name:  "overlays apply in order of priority then name",
			Value: map[string]any{"order": []any{}},
			Overlays: v1alpha1.Overlays{
				{
					Name: "c",
					Spec: v1alpha1.OverlaySpec{
						Priority: 2,
						Patch: v1alpha1.OverlayPatch{
							JSONPatch: []v1alpha1.JSONPatch{{Operation: "add", Path: "/order/-", Value: "c"}},
						},
					},
				},
				{
					Name: "b",
					Spec: v1alpha1.OverlaySpec{
						Priority: 1,
						Patch: v1alpha1.OverlayPatch{
							JSONPatch: []v1alpha1.JSONPatch{{Operation: "add", Path: "/order/-", Value: "b"}},
						},
					},
				},
				{
					Name: "a",
					Spec: v1alpha1.OverlaySpec{
						Priority: 1,
						Patch: v1alpha1.OverlayPatch{
							JSONPatch: []v1alpha1.JSONPatch{{Operation: "add", Path: "/order/-", Value: "a"}},
						},
					},
				},
			},
			Expected: map[string]any{"order": []any{"a", "b", "c"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			result, err := tc.Overlays.Apply(tc.Value)
			require.NoError(t, err)
			require.Equal(t, tc.Expected, result)
		})
	}
}

func TestOverlaysMatch(t *testing.T) {
	cases := []struct {
		Name     string
		Labels   map[string]string
		Overlays v1alpha1.Overlays
		Expected []string
		Error    string
	}{
		{
			Name:   "nil selector matches nothing",
			Labels: map[string]string{"env": "prod"},
			Overlays: v1alpha1.Overlays{
				{Name: "everything"},
			},
			Expected: nil,
		},
		{
			Name:   "empty selector matches everything",
			Labels: map[string]string{"env": "prod"},
			Overlays: v1alpha1.Overlays{
				{Name: "everything", Spec: v1alpha1.OverlaySpec{Selector: &metav1.LabelSelector{}}},
			},
			Expected: []string{"everything"},
		},
		{
			Name:   "match labels",
			Labels: map[string]string{"env": "prod", "team": "platform"},
			Overlays: v1alpha1.Overlays{
				{
					Name: "prod",
					Spec: v1alpha1.OverlaySpec{
						Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"env": "prod"}},
					},
				},
				{
					Name: "dev",
					Spec: v1alpha1.OverlaySpec{
						Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"env": "dev"}},
					},
				},
				{
					Name: "prod-platform",
					Spec: v1alpha1.OverlaySpec{
						Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"env": "prod", "team": "platform"}},
					},
				},
			},
			Expected: []string{"prod", "prod-platform"},
		},
		{
			Name:   "match expressions",
			Labels: map[string]string{"env": "staging"},
			Overlays: v1alpha1.Overlays{
				{
					Name: "non-prod",
					Spec: v1alpha1.OverlaySpec{
						Selector: &metav1.LabelSelector{
							MatchExpressions: []metav1.LabelSelectorRequirement{
								{Key: "env", Operator: metav1.LabelSelectorOpIn, Values: []string{"dev", "staging"}},
							},
						},
					},
				},
				{
					Name: "no-team",
					Spec: v1alpha1.OverlaySpec{
						Selector: &metav1.LabelSelector{
							MatchExpressions: []metav1.LabelSelectorRequirement{
								{Key: "team", Operator: metav1.LabelSelectorOpDoesNotExist},
							},
						},
					},
				},
				{
					Name: "prod",
					Spec: v1alpha1.OverlaySpec{
						Selector: &metav1.LabelSelector{
							MatchExpressions: []metav1.LabelSelectorRequirement{
								{Key: "env", Operator: metav1.LabelSelectorOpIn, Values: []string{"prod"}},
							},
						},
					},
				},
			},
			Expected: []string{"non-prod", "no-team"},
		},
		{
			Name:   "invalid selector",
			Labels: map[string]string{"env": "prod"},
			Overlays: v1alpha1.Overlays{
				{
					Name: "invalid",
					Spec: v1alpha1.OverlaySpec{
						Selector: &metav1.LabelSelector{
							MatchExpressions: []metav1.LabelSelectorRequirement{
								{Key: "env", Operator: "Not-An-Operator"},
							},
						},
					},
				},
			},
			Error: "invalid label selector",
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			result, err := tc.Overlays.Match(tc.Labels)
			if tc.Error != "" {
				require.ErrorContains(t, err, tc.Error)
				return
			}
			require.NoError(t, err)

			var names []string
			for _, overlay := range result {
				names = append(names, overlay.Name)
			}
			require.Equal(t, tc.Expected, names)
		})
	}
}

var golden bool

func init() {
	flag.BoolVar(&golden, "golden", false, "generate golden files")
}

//go:embed overlay_openapi.json
var overlayOpenAPI string

func TestOverlaysOpenAPI(t *testing.T) {
	schema := openapi.SchemaFor[v1alpha1.Overlay]()

	data, err := json.Marshal(schema, json.OmitZeroStructFields(true), jsontext.WithIndent("  "))
	require.NoError(t, err)

	if golden {
		require.NoError(t, os.WriteFile("overlay_openapi.json", data, 0o644))
		return
	}

	require.JSONEq(t, overlayOpenAPI, string(data))
}
