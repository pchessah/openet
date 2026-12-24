package service

import (
	"strings"
	"testing"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
)

func TestLeadSeesAllItsOwnQuestions(test *testing.T) {
	lead := agentapi.Agent{ID: 1, Name: "Nia", Lead: true, Clarify: true}
	questions := strings.Repeat("a", 4000) + "Question four"
	project := &projectapi.Project{State: projectapi.State{Agents: []agentapi.Agent{lead, {ID: 2, Name: "Juma"}}, Messages: []*projectapi.Message{
		{To: 1, Body: "Add a discount"},
		{Agent: 1, Body: questions},
		{Agent: 2, Body: strings.Repeat("b", 4000) + "Other agent's end"},
	}}}
	prompt, _ := Prompt(project, lead, "A for question four")
	if !strings.Contains(prompt, "Question four") {
		test.Fatal("the lead cannot see all of its own questions")
	}
	if strings.Contains(prompt, "Other agent's end") {
		test.Fatal("other agents' messages are no longer limited")
	}
	plan := &projectapi.Message{Agent: 1}
	project.Messages = append(project.Messages, &projectapi.Message{To: 1, Body: "A for question four"}, plan)
	if request := ownerRequest(project, plan); !strings.Contains(request, "Question four") {
		test.Fatal("the worker cannot see which question the owner answered")
	}
}
