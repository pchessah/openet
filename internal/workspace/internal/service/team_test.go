package service

import (
	"context"
	"testing"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/testkit"
	"github.com/meltus-bwire/openet/internal/workspace/internal/domain"
)

func wholeTeam(project *projectapi.Project) []string {
	var ids []string
	for _, member := range project.TechTeam() {
		ids = append(ids, member.ID)
	}
	return ids
}

func TestTechTeamJoinsAnEmptyProjectOnce(test *testing.T) {
	root, repo := testkit.Repo(test)
	project, err := projectapi.OpenProject(testEnv(), repo, root+"/state", 2)
	testkit.Check(test, err)
	defer project.Close()
	dedicated := agentapi.Agent{Provider: "codex", Sandbox: agentapi.Sandbox{Mode: "sbx", Network: "policy", Reuse: true}}
	native := agentapi.Agent{Provider: "codex"}
	if _, err := Apply(project, context.Background(), domain.Command{Action: "team-add", Targets: []string{"backend-developer"}, Profile: native}); err == nil {
		test.Fatal("a project without a lead accepted a team without a lead")
	}
	if _, err := Apply(project, context.Background(), domain.Command{Action: "team-add", Targets: []string{"lead", "unknown"}, Profile: native}); err == nil || len(project.Agents) != 0 {
		test.Fatal("an unknown member was accepted")
	}
	if _, err := Apply(project, context.Background(), domain.Command{Action: "team-add", Targets: wholeTeam(project), Profile: agentapi.Agent{Provider: "missing"}}); err == nil || len(project.Agents) != 0 {
		test.Fatal("an invalid provider left agents behind")
	}
	added := act(test, project, domain.Command{Action: "team-add", Targets: wholeTeam(project), Profile: dedicated}).([]int)
	if len(added) != 14 || len(project.Agents) != 14 {
		test.Fatalf("expected the whole team, got %d agents", len(project.Agents))
	}
	leads := 0
	desks := map[int]bool{}
	for _, agent := range project.Agents {
		if agent.Lead {
			leads++
		}
		if !agent.Clarify || agent.Instructions == "" {
			test.Fatalf("%s does not clarify first or has no instructions", agent.Role)
		}
		if agent.Sandbox.Reuse != (agent.Access == "edit") {
			test.Fatalf("%s has the wrong sandbox for its access", agent.Role)
		}
		desks[agent.Desk] = true
	}
	if leads != 1 || project.Agents[0].Role != "Tech lead" || !project.Agents[0].Lead || len(desks) != 14 {
		test.Fatal("wrong lead or shared desks")
	}
	if _, err := Apply(project, context.Background(), domain.Command{Action: "team-add", Targets: wholeTeam(project), Profile: native}); err == nil || len(project.Agents) != 14 {
		test.Fatal("adding the team twice duplicated agents")
	}
}

func TestTechTeamLeavesExistingAgentsAlone(test *testing.T) {
	project, _, _ := fixture(test)
	renamed := project.Agents[1]
	renamed.Name, renamed.Role = "Juma", "code reviewer"
	act(test, project, domain.Command{Action: "agent", Profile: renamed})
	before := append([]agentapi.Agent{}, project.Agents...)
	roster := project.RosterID
	act(test, project, domain.Command{Action: "team-add", Targets: wholeTeam(project), Profile: agentapi.Agent{Provider: "claude"}})
	if len(project.Agents) != 15 {
		test.Fatalf("expected 3 existing and 12 new agents, got %d", len(project.Agents))
	}
	for index, agent := range before {
		current := project.Agents[index]
		if current.Name != agent.Name || current.Role != agent.Role || current.Lead != agent.Lead || current.Provider != agent.Provider || current.Clarify != agent.Clarify || current.Desk != agent.Desk {
			test.Fatalf("an existing agent changed: %+v", current)
		}
	}
	names := map[string]string{}
	for _, agent := range project.Agents {
		names[agent.Name] = agent.Role
	}
	if names["Juma 2"] != "Backend developer" || project.RosterID == roster {
		test.Fatal("a taken name was not resolved or the roster was not refreshed")
	}
	if snapshot(project, false, "", "")["techTeam"] == nil {
		test.Fatal("the dashboard does not receive the team")
	}
}
