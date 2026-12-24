package service

import (
	"testing"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
)

func TestIssueIsRecordedOnTheTaskThatReplacedIt(test *testing.T) {
	first := &projectapi.Task{ID: "BC-101", Next: "BC-102"}
	second := &projectapi.Task{ID: "BC-102", Next: "BC-103"}
	third := &projectapi.Task{ID: "BC-103"}
	project := &projectapi.Project{State: projectapi.State{Tasks: []*projectapi.Task{first, second, third}}}
	recordIssue(project, plannedIssue{id: first.ID, owner: 2}, 7, "https://github.com/acme/app/issues/7", nil)
	for _, task := range project.Tasks {
		if task.Issue != 7 || task.IssueURL == "" {
			test.Fatalf("%s has no issue", task.ID)
		}
	}
}
