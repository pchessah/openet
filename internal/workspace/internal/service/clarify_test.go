package service

import (
	"context"
	"strings"
	"testing"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	planningapi "github.com/meltus-bwire/openet/internal/planning/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func clarifying(test *testing.T, id int) (*projectapi.Project, string, string) {
	test.Helper()
	project, repo, store := fixture(test)
	agent := *project.Agent(id)
	agent.Clarify = true
	act(test, project, domain.Command{Action: "agent", Profile: agent})
	return project, repo, store
}

func startTask(test *testing.T, project *projectapi.Project, agent int, title string) *projectapi.Task {
	test.Helper()
	id := act(test, project, domain.Command{Action: "task", Assignment: projectapi.Assignment{Agent: agent, Title: title}}).(string)
	return settled(test, project, id)
}

func settled(test *testing.T, project *projectapi.Project, id string) *projectapi.Task {
	test.Helper()
	wait(test, project, func() bool {
		state := project.Task(id).State
		return state != projectapi.StateQueued && state != projectapi.StateRunning
	})
	return project.Task(id)
}

func TestAgentAsksBeforeItCanEdit(test *testing.T) {
	for _, agent := range []int{1, 2} {
		project, _, _ := clarifying(test, agent)
		task := startTask(test, project, agent, "Edit form")
		if task.State != projectapi.StateBlocked || len(task.Questions) != 1 || task.Understanding != "A form" {
			test.Fatal(task.State, project.Details(task).Result)
		}
		if task.Branch != "" || task.Commit != "" || task.Access != agentapi.AccessRead {
			test.Fatal("the clarify round had edit access")
		}
	}
}

func TestReadOnlyAgentAsksFirst(test *testing.T) {
	project, _, _ := clarifying(test, 3)
	task := startTask(test, project, 3, "Review form")
	if len(task.Questions) != 1 {
		test.Fatal("no questions", project.Details(task).Result)
	}
	id := act(test, project, domain.Command{Action: "answer", Key: key(task.ID), Answers: []string{"Blue"}}).(string)
	if next := settled(test, project, id); next.State != projectapi.StateReview {
		test.Fatal(next.State)
	}
}

func TestWorkStartsWithTheOwnersOwnAnswer(test *testing.T) {
	project, _, _ := clarifying(test, 2)
	task := startTask(test, project, 2, "Edit form")
	id := act(test, project, domain.Command{Action: "answer", Key: key(task.ID), Answers: []string{"Green, like the logo"}}).(string)
	prompt := submittedPrompt(test, project, id)
	if !strings.Contains(prompt, "Question: Which colour?\nAnswer: Green, like the logo") || strings.Contains(prompt, "Clarify round.") {
		test.Fatal("the answer did not reach the work round")
	}
	revision := act(test, project, domain.Command{Action: "revise", Key: key(id), Body: "Add a border"}).(string)
	if prompt = submittedPrompt(test, project, revision); !strings.Contains(prompt, "Green, like the logo") {
		test.Fatal("the answer was lost in the revision")
	}
}

func TestQuestionsNeedOneAnswerEachAndOnlyOnce(test *testing.T) {
	project, _, _ := clarifying(test, 2)
	task := startTask(test, project, 2, "Edit form")
	refuse := func(command domain.Command) {
		test.Helper()
		command.Key = key(task.ID)
		if _, err := Apply(project, context.Background(), command); err == nil {
			test.Fatal("accepted", command.Action, command.Answers)
		}
	}
	refuse(domain.Command{Action: "answer"})
	refuse(domain.Command{Action: "answer", Answers: []string{" "}})
	refuse(domain.Command{Action: "answer", Answers: []string{"Blue", "Red"}})
	refuse(domain.Command{Action: "answer", Answers: []string{strings.Repeat("x", 2001)}})
	refuse(domain.Command{Action: "resume-task", Body: "Just start"})
	act(test, project, domain.Command{Action: "answer", Key: key(task.ID), Answers: []string{"Blue"}})
	refuse(domain.Command{Action: "answer", Answers: []string{"Blue"}})
}

func TestUnusableQuestionsAreShownAsText(test *testing.T) {
	project, _, _ := clarifying(test, 2)
	task := startTask(test, project, 2, "plain-question")
	if task.State != projectapi.StateBlocked || len(task.Questions) != 1 || task.Questions[0].Text != "Which colour do you want?" || len(task.Questions[0].Options) != 0 {
		test.Fatal("lost the agent's question", task.State, task.Questions)
	}
	if !strings.Contains(strings.Join(project.Details(task).Log, "\n"), "once more") {
		test.Fatal("the agent did not get a second attempt")
	}
}

func TestAgentCanAskAgainWhileWorking(test *testing.T) {
	project, _, _ := clarifying(test, 2)
	first := startTask(test, project, 2, "late-question")
	second := settled(test, project, act(test, project, domain.Command{Action: "answer", Key: key(first.ID), Answers: []string{"Blue"}}).(string))
	if second.State != projectapi.StateBlocked || len(second.Questions) != 1 || second.Commit == "" {
		test.Fatal("the later question was not asked", second.State)
	}
	third := settled(test, project, act(test, project, domain.Command{Action: "answer", Key: key(second.ID), Answers: []string{"Late decision"}}).(string))
	if third.State != projectapi.StateReview || third.Base != second.Base {
		test.Fatal("the work did not continue from the saved commit", third.State)
	}
}

func TestQuestionsSurviveARestart(test *testing.T) {
	project, repo, store := clarifying(test, 2)
	id := startTask(test, project, 2, "Edit form").ID
	wait(test, project, func() bool { return project.BusyCount() == 0 })
	project.Close()
	reopened, err := projectapi.OpenProject(testEnv(), repo, store, 2)
	testkit.Check(test, err)
	defer reopened.Close()
	if task := reopened.Task(id); len(task.Questions) != 1 || task.Questions[0].Options[0].Reason == "" || !reopened.Agent(2).Clarify {
		test.Fatal("questions were not saved")
	}
}

func TestLeadIsToldToClarifyBeforePlanning(test *testing.T) {
	project, _, _ := clarifying(test, 1)
	const instruction = "Before you propose tasks"
	prompt, _ := planningapi.Prompt(project, *project.Agent(1), "Build a page")
	if !strings.Contains(prompt, instruction) {
		test.Fatal("the lead was not told to clarify")
	}
	lead := *project.Agent(1)
	lead.Clarify = false
	if prompt, _ = planningapi.Prompt(project, lead, "Build a page"); strings.Contains(prompt, instruction) {
		test.Fatal("the setting was ignored")
	}
}
