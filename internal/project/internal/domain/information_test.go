package domain

import (
	"strings"
	"testing"
)

func filled(text string) map[string]bool {
	states := map[string]bool{}
	for _, section := range ReadInformation(text) {
		states[section.Name] = section.Filled
	}
	return states
}

func TestNewProjectInformationIsIncomplete(test *testing.T) {
	template := InformationTemplate()
	for name, done := range filled(template) {
		if done {
			test.Fatal("counted an empty section as filled", name)
		}
	}
	for name, done := range filled(strings.ReplaceAll(template, "\nTODO\n", "\r\nNone\r\n")) {
		if !done {
			test.Fatal("did not accept None as an answer", name)
		}
	}
}

func TestProjectInformationSectionStates(test *testing.T) {
	states := filled("## data\nPostgres\n## Commands\n```sh\n## not a heading\nmake test\n```\n## Architecture\nOne service\n- TODO: name the queue\n## Conventions\n<!-- only a comment\nover two lines -->\n## Off limits\nNot decided: ask Sam\n## Current goals\nBuild the TODO list screen\n")
	for name, expected := range map[string]bool{"Data": true, "Commands": true, "Architecture": false, "Conventions": false, "Off limits": true, "Current goals": true, "Design and UI": false} {
		if states[name] != expected {
			test.Errorf("%s: expected filled %v", name, expected)
		}
	}
}

func TestProjectInformationProblem(test *testing.T) {
	information := Information{Path: "info.md", Sections: ReadInformation("")}
	if information.Problem() != "" {
		test.Fatal("a project without the file was reported")
	}
	information.Exists = true
	if problem := information.Problem(); !strings.Contains(problem, "Fill in: Purpose and users, Current goals") {
		test.Fatal(problem)
	}
	information.Cut = true
	if !strings.Contains(information.Problem(), "too long") {
		test.Fatal("a cut file was not reported")
	}
}
