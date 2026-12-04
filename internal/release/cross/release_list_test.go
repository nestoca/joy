package cross_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/nestoca/joy/api/v1alpha1"
	"github.com/nestoca/joy/internal/release/cross"
)

func newRelease(name, project string) *v1alpha1.Release {
	return &v1alpha1.Release{
		ReleaseMetadata: v1alpha1.ReleaseMetadata{ObjectMeta: metav1.ObjectMeta{Name: name}},
		Spec:            v1alpha1.ReleaseSpec{Project: project},
	}
}

func newProject(name string) *v1alpha1.Project {
	return &v1alpha1.Project{
		ProjectMetadata: v1alpha1.ProjectMetadata{ObjectMeta: metav1.ObjectMeta{Name: name}},
	}
}

func TestResolveProjectRefs(t *testing.T) {
	testcases := []struct {
		Name string
		// ReleaseProject is the spec.project of the release under test.
		ReleaseProject string
		// WithNilRelease prepends a nil entry to the cross release's releases (a release absent in an environment).
		WithNilRelease bool
		// ProjectNames are the names of the projects available in the catalog.
		ProjectNames []string
		// ExpectedProject is the name of the project the release must be linked to. Empty means no project.
		ExpectedProject string
	}{
		{
			Name:            "missing project yields no error, and leaves release unlinked",
			ReleaseProject:  "missing-project",
			ProjectNames:    []string{"other-project"},
			ExpectedProject: "",
		},
		{
			Name:            "no projects at all yields no error, and leaves release unlinked",
			ReleaseProject:  "missing-project",
			ProjectNames:    nil,
			ExpectedProject: "",
		},
		{
			Name:            "existing project is linked to release",
			ReleaseProject:  "my-project",
			ProjectNames:    []string{"other-project", "my-project"},
			ExpectedProject: "my-project",
		},
		{
			Name:            "release without project is skipped",
			ReleaseProject:  "",
			ProjectNames:    []string{"my-project"},
			ExpectedProject: "",
		},
		{
			Name:            "nil release is skipped",
			ReleaseProject:  "my-project",
			WithNilRelease:  true,
			ProjectNames:    []string{"my-project"},
			ExpectedProject: "my-project",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.Name, func(t *testing.T) {
			projects := make([]*v1alpha1.Project, len(tc.ProjectNames))
			for i, name := range tc.ProjectNames {
				projects[i] = newProject(name)
			}

			rel := newRelease("my-release", tc.ReleaseProject)
			releases := []*v1alpha1.Release{rel}
			if tc.WithNilRelease {
				releases = []*v1alpha1.Release{nil, rel}
			}

			list := cross.ReleaseList{
				Items: []*cross.Release{{Name: "my-release", Releases: releases}},
			}

			require.NoError(t, list.ResolveProjectRefs(projects))

			if tc.ExpectedProject == "" {
				require.Nil(t, rel.Project)
				return
			}

			require.NotNil(t, rel.Project)
			require.Equal(t, tc.ExpectedProject, rel.Project.Name)
			require.Same(t, projects[slices.Index(tc.ProjectNames, tc.ExpectedProject)], rel.Project)
		})
	}
}
