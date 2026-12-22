package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	handoffapi "github.com/meltus-bwire/openet/internal/handoff/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func submittedPrompt(test *testing.T, project *projectapi.Project, id string) string {
	test.Helper()
	wait(test, project, func() bool {
		state := project.Task(id).State
		return state != projectapi.StateQueued && state != projectapi.StateRunning
	})
	if state := project.Task(id).State; state != projectapi.StateReview {
		test.Fatal(state, project.Details(project.Task(id)).Result)
	}
	data, err := os.ReadFile(filepath.Join(project.Task(id).Folder, "notes.txt"))
	testkit.Check(test, err)
	return string(data)
}

func blockTask(project *projectapi.Project, id, need string) {
	project.Mu.Lock()
	defer project.Mu.Unlock()
	project.Task(id).State = projectapi.StateBlocked
	project.Task(id).Need = need
}

func TestEveryAnswerStaysWithTheTask(test *testing.T) {
	project, _, _ := fixture(test)
	first := act(test, project, domain.Command{Action: "task", Assignment: projectapi.Assignment{Agent: 2, Title: "Edit form"}}).(string)
	submittedPrompt(test, project, first)
	blockTask(project, first, "Which colour?")
	second := act(test, project, domain.Command{Action: "resume-task", Key: key(first), Body: "Use blue"}).(string)
	submittedPrompt(test, project, second)
	blockTask(project, second, "Which size?")
	third := act(test, project, domain.Command{Action: "resume-task", Key: key(second), Body: "Use large"}).(string)
	submittedPrompt(test, project, third)
	fourth := act(test, project, domain.Command{Action: "revise", Key: key(third), Body: "Add a border"}).(string)
	prompt := submittedPrompt(test, project, fourth)
	position := -1
	for _, expected := range []string{"Which colour?", "Use blue", "Which size?", "Use large", "Add a border"} {
		next := strings.Index(prompt, expected)
		if next <= position {
			test.Fatalf("%q is missing or out of order", expected)
		}
		position = next
	}
}

func TestLongHistoryKeepsTheLatestAnswersAndSaysSo(test *testing.T) {
	project, _, _ := fixture(test)
	project.Mu.Lock()
	previous := ""
	for index := 0; index < 14; index++ {
		earlier := project.Add(projectapi.Assignment{Agent: 2, Title: "Edit form"})
		earlier.State = projectapi.StateCanceled
		earlier.Previous = previous
		earlier.Feedback = earlier.ID + "-note " + strings.Repeat("x", 2900)
		previous = earlier.ID
	}
	latest := project.Add(projectapi.Assignment{Agent: 2, Title: "Edit form"})
	latest.Previous = previous
	project.Schedule()
	project.Mu.Unlock()
	prompt := submittedPrompt(test, project, latest.ID)
	if !strings.Contains(prompt, previous+"-note") || strings.Contains(prompt, "BC-101-note") || !strings.Contains(prompt, "oldest entries were left out") {
		test.Fatal("wrong history kept, or the cut was not reported")
	}
}

func TestOwnerAnswersDoNotUseAutomaticResumes(test *testing.T) {
	project := projectapi.Simulator(testEnv(), true)
	defer project.Close()
	project.Paused = true
	task := project.Add(projectapi.Assignment{Agent: 2, Title: "Configure service"})
	for range 5 {
		task.State = projectapi.StateBlocked
		id, err := handoffapi.ResumeTask(project, task, "Ready")
		testkit.Check(test, err)
		task = project.Task(id)
	}
	if task.Resumes != 0 {
		test.Fatal("owner answers counted as automatic resumes:", task.Resumes)
	}
}
