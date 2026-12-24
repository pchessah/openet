package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	handoffapi "github.com/meltus-bwire/openet/internal/handoff/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

const questionFormat = `{"understanding":"what the owner wants and how you plan to do it","questions":[{"question":"one decision in plain words","why":"what changes depending on the answer","options":[{"label":"your recommendation","reason":"why it fits this project"},{"label":"an alternative","reason":"what it gains and costs"}]}]}`

const clarifyRule = "Clarify round. You have read-only access and must not start the work. Read the project context and the files this task needs. Then ask the owner what you need to know to understand their intent and how this should be built.\n" +
	"Ask one to four questions, most important first. Never ask what the context, the code or an earlier answer already settles. Give every question one to four options and put your own recommendation first, with a reason based on this project. Do not add an option for other answers, because the owner can always write their own. If everything is clear, ask one question that confirms your understanding and approach.\n" +
	"Respond with JSON only: " + questionFormat + "\n"

const questionRule = "\nThe owner has answered your questions. Their own words win over your recommendation. If a new question comes up that would change the result, do not guess: stop and finish with one line " + questionMarker + " followed by JSON on the same line: " + questionFormat + "\n"

const sampleQuestions = `{"understanding":"You want this change built the way the rest of the project works.","questions":[{"question":"Which screen should this feel like?","why":"It decides the layout and the components.","options":[{"label":"The existing account page","reason":"It already uses the same form and people know it."},{"label":"A new layout","reason":"More freedom, but more to design and test."}]},{"question":"What should happen when saving fails?","options":[{"label":"Keep the text and show the reason","reason":"Nobody loses their work."},{"label":"Close the form and show a message","reason":"Simpler, but the text is lost."}]}]}`

func needsClarifying(agent agentapi.Agent, task *projectapi.Task) bool {
	return agent.Clarify && !task.Clarified
}

func parseClarification(text string) (projectapi.Clarification, error) {
	var clarification projectapi.Clarification
	start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if start < 0 || end < start {
		return clarification, errors.New("respond with the JSON object only")
	}
	if err := json.Unmarshal([]byte(text[start:end+1]), &clarification); err != nil {
		return clarification, errors.New("respond with valid JSON")
	}
	return clarification, clarification.Check()
}

func clarificationOrText(text string) projectapi.Clarification {
	if clarification, err := parseClarification(text); err == nil {
		return clarification
	}
	return projectapi.Clarification{Questions: []projectapi.Question{{Text: shared.Limit(strings.TrimSpace(text), maximumRawQuestionBytes)}}}
}

func questionLine(result string) (string, bool) {
	for _, line := range strings.Split(result, "\n") {
		if raw, found := strings.CutPrefix(strings.TrimSpace(line), questionMarker+" "); found && strings.TrimSpace(raw) != "" {
			return raw, true
		}
	}
	return "", false
}

func askOwner(project *projectapi.Project, task *projectapi.Task, clarification projectapi.Clarification) {
	task.Understanding = clarification.Understanding
	task.Questions = clarification.Questions
	amount := "1 question"
	if len(task.Questions) > 1 {
		amount = fmt.Sprintf("%d questions", len(task.Questions))
	}
	task.Need = "Your answer to " + amount
	task.State = projectapi.StateBlocked
	project.Event(task.Agent, "Asked "+amount+" · "+task.ID)
	project.Say(task.Agent, "I have "+amount+" about “"+task.Title+"”. I will continue when you answer.").Task = task.ID
}

// Answer records the owner's answers to an agent's questions and queues the task to
// continue with them.
// @param project the project that owns the task
// @param task the task that is waiting for answers
// @param answers one answer per question, in the order of the questions
// @returns the ID of the continuing task, or an error when the task is not waiting for
// answers or an answer is missing or too long.
func Answer(project *projectapi.Project, task *projectapi.Task, answers []string) (string, error) {
	if task == nil || task.State != projectapi.StateBlocked || len(task.Questions) == 0 {
		return "", errors.New("this task is not waiting for answers")
	}
	if len(answers) != len(task.Questions) {
		return "", errors.New("answer every question")
	}
	var record strings.Builder
	for index, answer := range answers {
		if !shared.Valid(answer, maximumAnswerCharacters) {
			return "", errors.New("answer every question in up to 2000 characters")
		}
		fmt.Fprintf(&record, "Question: %s\nAnswer: %s\n", task.Questions[index].Text, strings.TrimSpace(answer))
	}
	id, err := handoffapi.ContinueTask(project, task, strings.TrimSpace(record.String()))
	if err != nil {
		return "", err
	}
	project.Task(id).Clarified = true
	return id, nil
}
