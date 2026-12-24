package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func TestClarifyingAgentWaitsForProjectInformation(test *testing.T) {
	project, repo, _ := clarifying(test, 2)
	act(test, project, domain.Command{Action: "information"})
	if other := startTask(test, project, 1, "Work without clarifying"); other.State != projectapi.StateReview {
		test.Fatal("an agent that does not clarify first was stopped", other.State)
	}
	task := startTask(test, project, 2, "Edit form")
	if task.State != projectapi.StateBlocked || len(task.Questions) != 0 || !strings.Contains(task.Need, "Fill in: Purpose and users") || task.Folder != "" {
		test.Fatal("the agent started without the project information", task.State, task.Need)
	}
	path := filepath.Join(repo, ".openet", "project.md")
	data, err := os.ReadFile(path)
	testkit.Check(test, err)
	testkit.Check(test, os.WriteFile(path, []byte(strings.ReplaceAll(string(data), "\nTODO\n", "\nNone\n")), 0600))
	id := act(test, project, domain.Command{Action: "resume-task", Key: key(task.ID), Body: "Filled in"}).(string)
	if next := settled(test, project, id); len(next.Questions) != 1 {
		test.Fatal("the agent did not go on to its questions", next.State, next.Need)
	}
	information, err := Information(project)
	testkit.Check(test, err)
	if !information.Exists || information.Problem() != "" {
		test.Fatal("the complete file was reported as incomplete")
	}
}

func TestWorkerReceivesTheOwnersRequest(test *testing.T) {
	for _, automatic := range []bool{false, true} {
		project, _, _ := fixture(test)
		act(test, project, domain.Command{Action: "automation", AutoAssign: automatic})
		id := act(test, project, domain.Command{Action: "chat", Assignment: projectapi.Assignment{Agent: 1}, Body: "Guests must book without an account"}).(string)
		wait(test, project, func() bool { return len(project.Active) == 0 })
		if !automatic {
			act(test, project, domain.Command{Action: "accept", Key: key(id), Assignments: []int{2, 3}})
		}
		first := project.Tasks[0].ID
		if prompt := submittedPrompt(test, project, first); !strings.Contains(prompt, "Owner: Guests must book without an account") {
			test.Fatal("the worker did not get the owner's request")
		}
		revision := act(test, project, domain.Command{Action: "revise", Key: key(first), Body: "Use fewer steps"}).(string)
		if prompt := submittedPrompt(test, project, revision); !strings.Contains(prompt, "Owner: Guests must book without an account") {
			test.Fatal("the revision lost the owner's request")
		}
	}
}

func TestQuestionsKeepTheEarlierCommit(test *testing.T) {
	project, _, _ := fixture(test)
	first := startTask(test, project, 2, "Edit form")
	agent := *project.Agent(2)
	agent.Clarify = true
	act(test, project, domain.Command{Action: "agent", Profile: agent})
	asked := settled(test, project, act(test, project, domain.Command{Action: "revise", Key: key(first.ID), Body: "Add a field"}).(string))
	if len(asked.Questions) != 1 {
		test.Fatal("expected questions", asked.State)
	}
	next := settled(test, project, act(test, project, domain.Command{Action: "answer", Key: key(asked.ID), Answers: []string{"Blue"}}).(string))
	if next.Base != first.Base || next.State != projectapi.StateReview {
		test.Fatal("lost the base", next.State)
	}
	if parent := gitParent(test, next.Folder); parent != first.Commit {
		test.Fatal("the work after the questions did not start from the earlier commit")
	}
}

func gitParent(test *testing.T, folder string) string {
	test.Helper()
	parent, err := shared.Git(folder, "rev-parse", "HEAD^")
	testkit.Check(test, err)
	return parent
}
