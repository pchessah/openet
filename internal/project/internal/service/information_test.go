package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/meltus-bwire/openet/internal/testkit"
)

func informationProject(test *testing.T) (*Project, string) {
	test.Helper()
	folder, repo := testkit.Repo(test)
	project, err := OpenProject(nil, repo, filepath.Join(folder, "state"), 1)
	testkit.Check(test, err)
	test.Cleanup(project.Close)
	return project, repo
}

func TestProjectInformationIsCreatedOnce(test *testing.T) {
	project, repo := informationProject(test)
	information, err := project.Information()
	testkit.Check(test, err)
	if information.Exists || information.Problem() != "" {
		test.Fatal("a project without the file was reported")
	}
	testkit.Check(test, project.CreateInformation())
	path := filepath.Join(repo, ".openet", "project.md")
	testkit.Check(test, os.WriteFile(path, []byte("## Data\nPostgres\n"), 0600))
	if project.CreateInformation() == nil {
		test.Fatal("an existing file was replaced")
	}
	data, err := os.ReadFile(path)
	testkit.Check(test, err)
	if string(data) != "## Data\nPostgres\n" {
		test.Fatal("the owner's text was changed")
	}
}

func TestProjectInformationStaysInsideTheProject(test *testing.T) {
	project, repo := informationProject(test)
	outside := test.TempDir()
	if err := os.Symlink(outside, filepath.Join(repo, ".openet")); err != nil {
		test.Skip("symbolic links are not available")
	}
	if project.CreateInformation() == nil {
		test.Fatal("wrote outside the project")
	}
	testkit.Check(test, os.WriteFile(filepath.Join(outside, "project.md"), []byte("private"), 0600))
	if _, err := project.Information(); err == nil {
		test.Fatal("read outside the project")
	}
}

func TestProjectInformationComesFirstForEveryAgent(test *testing.T) {
	project, repo := informationProject(test)
	testkit.Check(test, project.CreateInformation())
	testkit.Check(test, os.WriteFile(filepath.Join(repo, "notes.md"), []byte("chosen"), 0600))
	for _, chosen := range [][]string{nil, {"notes.md"}, {"notes.md", "./.openet/project.md"}} {
		project.ContextFiles = chosen
		text, files, err := project.ProjectDocs()
		testkit.Check(test, err)
		if count := strings.Count(text, "# Project information"); count != 1 {
			test.Fatal("the project information was included", count, "times for", chosen)
		}
		if len(chosen) < 2 && files[0].Name != ".openet/project.md" {
			test.Fatal("the project information was not first", files)
		}
		if !strings.Contains(text, "is not complete. Fill in: Purpose and users") {
			test.Fatal("the agent was not told what is missing")
		}
	}
}
