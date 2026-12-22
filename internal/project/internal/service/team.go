package service

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/project/internal/domain"
)

// TechTeam lists the ready-made specialists and marks those the project already has. A role
// counts as present whatever the agent is called, and any lead fills the lead's role.
// @returns the team, with the lead first.
func (project *Project) TechTeam() []domain.TeamMember {
	team := domain.TechTeam()
	for position, member := range team {
		team[position].Present = slices.ContainsFunc(project.Agents, func(agent agentapi.Agent) bool {
			return strings.EqualFold(agent.Role, member.Role) || agent.Lead && member.ID == domain.LeadMember
		})
	}
	return team
}

// AddTeam adds the chosen specialists to the project. It skips roles the project already
// has and never changes an existing agent, so it is safe to repeat.
// @param chosen the IDs of the specialists to add
// @param base the provider, model, effort and execution settings of the new agents
// @returns the IDs of the added agents, and an error, with nothing added, when a choice is
// unknown, nobody new is chosen, an empty project gets no lead or the settings are invalid.
func (project *Project) AddTeam(chosen []string, base agentapi.Agent) ([]int, error) {
	team := project.TechTeam()
	for _, id := range chosen {
		if !slices.ContainsFunc(team, func(member domain.TeamMember) bool { return member.ID == id }) {
			return nil, errors.New("choose agents from the tech team")
		}
	}
	if len(project.Agents) == 0 && !slices.Contains(chosen, domain.LeadMember) {
		return nil, errors.New("include the tech lead, because this project has no lead yet")
	}
	var joining []agentapi.Agent
	for _, member := range team {
		if member.Present || !slices.Contains(chosen, member.ID) {
			continue
		}
		agent := member.Join(base)
		agent.Name = project.freeName(agent.Name)
		trial := agent
		trial.Desk = 1
		if err := trial.Prepare(); err != nil {
			return nil, err
		}
		joining = append(joining, agent)
	}
	if len(joining) == 0 {
		return nil, errors.New("choose at least one agent who is not in this project yet")
	}
	added := make([]int, 0, len(joining))
	for _, agent := range joining {
		id, err := project.Edit(agent, false)
		if err != nil {
			return added, err
		}
		added = append(added, id)
	}
	return added, nil
}

func (project *Project) freeName(name string) string {
	candidate := name
	for number := firstNameSuffix; slices.ContainsFunc(project.Agents, func(agent agentapi.Agent) bool { return strings.EqualFold(agent.Name, candidate) }); number++ {
		candidate = fmt.Sprintf("%s %d", name, number)
	}
	return candidate
}
