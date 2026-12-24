package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/meltus-bwire/openet/internal/testkit"
)

func TestContextFileOverTheLimitIsReportedAsCut(test *testing.T) {
	folder, repo := testkit.Repo(test)
	project, err := OpenProject(nil, repo, filepath.Join(folder, "state"), 1)
	testkit.Check(test, err)
	defer project.Close()
	testkit.Check(test, os.WriteFile(filepath.Join(repo, "exact.md"), []byte(strings.Repeat("a", maximumContextFileBytes)), 0600))
	testkit.Check(test, os.WriteFile(filepath.Join(repo, "long.md"), []byte(strings.Repeat("b", maximumContextFileBytes)+"END"), 0600))
	text, files, err := project.ContextDocs([]string{"exact.md", "long.md"})
	testkit.Check(test, err)
	if files[0].Cut || !files[1].Cut || files[1].Bytes != maximumContextFileBytes+3 {
		test.Fatal("wrong files reported as cut", files)
	}
	if strings.Contains(text, "exact.md is cut") || !strings.Contains(text, "long.md is cut here. You have the first 8192 of 8195 bytes") {
		test.Fatal("the agent was not told exactly which file is cut")
	}
}
