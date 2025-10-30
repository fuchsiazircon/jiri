// Copyright 2018 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package subcommands

import (
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.fuchsia.dev/jiri/cipd"
	"go.fuchsia.dev/jiri/jiritest"
)

func runCommand(t *testing.T, cmd manifestCmd, args []string) (string, error) {
	t.Helper()

	// Set up a fake Jiri root to pass to our command.
	fake := jiritest.NewFakeJiriRoot(t)

	stdout, _, err := collectStdio(fake.X, args, cmd.run)
	return stdout, err
}

func createTestManifestFile(t *testing.T) string {
	t.Helper()
	// Create a test manifest file.
	testManifestFile, err := os.CreateTemp(t.TempDir(), "test_manifest")
	if err != nil {
		t.Fatalf("failed to create test manifest: %s", err)
	}
	testManifestFile.WriteString(`
<?xml version="1.0" encoding="UTF-8"?>
<manifest>
	<imports>
		<import name="the_import"
			manifest="the_import_manifest"
			remote="https://fuchsia.googlesource.com/the_import"
			revision="the_import_revision"
			remotebranch="the_import_remotebranch"
			root="the_import_root"/>
	</imports>
	<projects>
		<project name="the_project"
			path="path/to/the_project"
			remote="https://fuchsia.googlesource.com/the_project"
			remotebranch="the_project_remotebranch"
			revision="the_project_revision"
			githooks="the_project_githooks"
			gerrithost="https://fuchsia-review.googlesource.com"
			historydepth="2"/>
	</projects>
	<packages>
		<package name="the_package/${platform}"
			version="the_package_version"
			path="path/to/the_package"
			internal="false" />
	</packages>
</manifest>
`)
	if err := testManifestFile.Close(); err != nil {
		t.Fatal(err)
	}
	return testManifestFile.Name()
}

func TestManifest_Success(t *testing.T) {
	t.Parallel()

	var defaultPlatforms []string
	for _, p := range cipd.DefaultPlatforms() {
		defaultPlatforms = append(defaultPlatforms, p.String())
	}

	tests := []struct {
		name string
		cmd  manifestCmd
		want string
	}{
		{
			name: "should read <project> attributes",
			cmd: manifestCmd{
				ElementName: "the_project",
				Template: strings.Join([]string{
					"{{.Name}}",
					"{{.Remote}}",
					"{{.Revision}}",
					"{{.RemoteBranch}}",
					"{{.Path}}",
				}, "\n"),
			},
			want: strings.Join(
				[]string{
					"the_project",
					"https://fuchsia.googlesource.com/the_project",
					"the_project_revision",
					"the_project_remotebranch",
					"path/to/the_project",
				}, "\n"),
		},
		{
			name: "should read <import> attributes",
			cmd: manifestCmd{
				ElementName: "the_import",
				Template: strings.Join(
					[]string{
						"{{.Name}}",
						"{{.Remote}}",
						"{{.Manifest}}",
						"{{.Revision}}",
						"{{.RemoteBranch}}",
					}, "\n"),
			},
			want: strings.Join(
				[]string{
					"the_import",
					"https://fuchsia.googlesource.com/the_import",
					"the_import_manifest",
					"the_import_revision",
					"the_import_remotebranch",
				}, "\n"),
		},
		{
			name: "should read <package> attributes",
			cmd: manifestCmd{
				ElementName: "the_package/${platform}",
				Template: strings.Join(
					[]string{
						"{{.Name}}",
						"{{.Version}}",
						"{{.Path}}",
						"{{.Platforms}}",
						"{{.Internal}}",
					}, "\n"),
			},
			want: strings.Join(
				[]string{
					"the_package/${platform}",
					"the_package_version",
					"path/to/the_package",
					strings.Join(defaultPlatforms, ","),
					"false",
				}, "\n"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			testManifestFile := createTestManifestFile(t)
			stdout, err := runCommand(t, test.cmd, []string{testManifestFile})
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			got := strings.Trim(stdout, " \n")
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("Unexpected diff (-want +got):\n%s", diff)
			}
		})
	}
}

func TestManifest_Failure(t *testing.T) {
	t.Parallel()
	testManifestFile := createTestManifestFile(t)

	tests := []struct {
		name string
		cmd  manifestCmd
		args []string
	}{
		{
			name: "should fail if manifest file is missing for import",
			cmd: manifestCmd{
				ElementName: "the_import",
				Template:    "{{.Name}}",
			},
			args: []string{},
		},
		{
			name: "should fail if manifest file is missing for project",
			cmd: manifestCmd{
				ElementName: "the_project",
				Template:    "{{.Name}}",
			},
			args: []string{},
		},
		{
			name: "should fail if -template is missing for import",
			cmd:  manifestCmd{ElementName: "the_import"},
			args: []string{testManifestFile},
		},
		{
			name: "should fail if -template is missing for project",
			cmd:  manifestCmd{ElementName: "the_project"},
			args: []string{testManifestFile},
		},
		{
			name: "should fail if -element is missing",
			cmd:  manifestCmd{Template: "{{.Name}}"},
			args: []string{testManifestFile},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			stdout, err := runCommand(t, test.cmd, test.args)
			if err == nil {
				t.Errorf("expected an error, got %s", stdout)
			}
		})
	}
}
