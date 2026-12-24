package service

import (
	"testing"

	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func TestAnsweredTaskKeepsItsIssueAndSpec(test *testing.T) {
	project, _, _ := clarifying(test, 2)
	task := startTask(test, project, 2, "Edit form")
	project.Mu.Lock()
	task.Issue, task.IssueURL, task.Planned = 7, "https://github.com/acme/app/issues/7", "message"
	task.Answered = []string{"review-1"}
	project.Mu.Unlock()
	id := act(test, project, domain.Command{Action: "answer", Key: key(task.ID), Answers: []string{"Blue"}}).(string)
	next := settled(test, project, id)
	if next.Issue != 7 || next.IssueURL != task.IssueURL || next.Planned != "message" || len(next.Answered) != 1 {
		test.Fatalf("the continued task lost its issue or spec: %+v", next)
	}
}

func TestIssueCreatedDuringQuestionsReachesTheContinuedTask(test *testing.T) {
	project, _, _ := clarifying(test, 2)
	task := startTask(test, project, 2, "Edit form")
	project.Mu.Lock()
	task.AwaitIssue = true
	project.Mu.Unlock()
	id := act(test, project, domain.Command{Action: "answer", Key: key(task.ID), Answers: []string{"Blue"}}).(string)
	settled(test, project, id)
	project.Mu.Lock()
	defer project.Mu.Unlock()
	if task.AwaitIssue || !project.Task(id).AwaitIssue {
		test.Fatal("the continued task did not take over the wait for an issue")
	}
}
