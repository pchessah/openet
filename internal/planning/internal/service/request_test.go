package service

import (
	"strings"
	"testing"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
)

func TestOwnerRequestKeepsTheConversationWithTheLead(test *testing.T) {
	plan := &projectapi.Message{Agent: 1, Pending: true}
	project := &projectapi.Project{State: projectapi.State{Messages: []*projectapi.Message{
		{To: 1, Body: "Build a booking page"},
		{To: 2, Body: "Private note to another agent"},
		{Agent: 1, Body: "Which colour?"},
		{Agent: 1, Task: "BC-101", Body: "BC-101 is ready"},
		{To: 1, Body: "Coffee talk", Room: "coffee"},
		{To: 1, Body: "Green"},
		{Agent: 1, Body: "First plan", Decision: "accept"},
		{To: 1, Body: "Next step"},
		plan,
		{To: 1, Body: "Sent later"},
	}}}
	expected := "Owner: Build a booking page\nLead: Which colour?\nOwner: Green\nLead: First plan\n[The owner accepted the plan above.]\nOwner: Next step\n"
	if text := ownerRequest(project, plan); text != expected {
		test.Fatalf("%q", text)
	}
	project.Messages[0].Body = strings.Repeat("a", maximumOwnMessageBytes)
	project.Messages[2].Body = strings.Repeat("c", maximumOwnMessageBytes)
	project.Messages[5].Body = strings.Repeat("b", maximumOwnMessageBytes)
	text := ownerRequest(project, plan)
	if !strings.HasPrefix(text, "[1 earlier entries left out]\n") && !strings.HasPrefix(text, "[2 earlier entries left out]\n") || !strings.HasSuffix(text, "Owner: Next step\n") || len(text) > maximumRequestBytes+maximumTitleCharacters {
		test.Fatal("a long conversation was not limited to its latest part", len(text))
	}
}
