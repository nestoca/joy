package v1alpha1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	Group           = "joy.nesto.ca"
	Version         = "v1alpha1"
	ReleaseKind     = "Release"
	EnvironmentKind = "Environment"
	ProjectKind     = "Project"
	CatalogKind     = "Catalog"
	OverlayKind     = "Overlay"
)

// PreviewLabel marks a release as a preview copy created by `joy release preview`.
// `joy build promote` always excludes releases carrying this label.
const (
	PreviewLabel        = "joy.nesto.ca/preview"
	PruneArgoAnnotation = "argocd.nesto.ca/sync.prune"
)

var GroupVersion = schema.GroupVersion{Group: Group, Version: Version}

var (
	EnvironmentGK = schema.GroupKind{Group: Group, Kind: EnvironmentKind}
	ProjectGK     = schema.GroupKind{Group: Group, Kind: ProjectKind}
	ReleaseGK     = schema.GroupKind{Group: Group, Kind: ReleaseKind}
	CatalogGK     = schema.GroupKind{Group: Group, Kind: CatalogKind}
	OverlayGK     = schema.GroupKind{Group: Group, Kind: OverlayKind}
)

var (
	EnvironmentGVK = schema.GroupVersionKind{Group: Group, Version: Version, Kind: EnvironmentKind}
	ProjectGVK     = schema.GroupVersionKind{Group: Group, Version: Version, Kind: ProjectKind}
	ReleaseGVK     = schema.GroupVersionKind{Group: Group, Version: Version, Kind: ReleaseKind}
	CatalogGVK     = schema.GroupVersionKind{Group: Group, Version: Version, Kind: CatalogKind}
	OverlayGVK     = schema.GroupVersionKind{Group: Group, Version: Version, Kind: OverlayKind}
)

// GroupVersionResource identifiers, using the plural resource names defined by
// the generated CRDs (see joy-operator/cmd/crd-gen).
var (
	EnvironmentGVR = GroupVersion.WithResource("environments")
	ProjectGVR     = GroupVersion.WithResource("projects")
	ReleaseGVR     = GroupVersion.WithResource("releases")
	CatalogGVR     = GroupVersion.WithResource("catalogs")
	OverlayGVR     = GroupVersion.WithResource("overlays")
)
