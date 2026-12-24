package domain

import (
	"regexp"
	"strings"
)

type InformationSection struct {
	Name   string `json:"name"`
	Hint   string `json:"hint"`
	Filled bool   `json:"filled"`
}

type Information struct {
	Path     string               `json:"path"`
	Exists   bool                 `json:"exists"`
	Cut      bool                 `json:"cut"`
	Sections []InformationSection `json:"sections"`
}

const (
	informationHeading = "## "
	informationFence   = "```"
	informationTodo    = "TODO"
	informationOpening = "# Project information\n\n<!-- Every agent receives this file before each run. Keep it short and true, and link to detail.\nReplace every TODO with the facts, \"None\" or \"Not decided: ...\".\nNever put passwords, keys or customer data here. -->\n"
)

var informationComment = regexp.MustCompile(`(?s)<!--.*?(-->|$)`)

var informationSections = []InformationSection{
	{Name: "Purpose and users", Hint: "What it does, who uses it and what matters most to them."},
	{Name: "Current goals", Hint: "What we are working towards now, and what is out of scope."},
	{Name: "Stack and versions", Hint: "Exact versions from the lock files, for example Angular 19.2 or Laravel 11.4."},
	{Name: "Commands", Hint: "Exact commands to install, run, lint, build, test and test one file."},
	{Name: "Architecture", Hint: "Main parts, how they talk to each other and where the entry points are."},
	{Name: "Data", Hint: "Where the data model lives, the main tables or collections, and what is sensitive."},
	{Name: "Design and UI", Hint: "Design system, brand guide, good screens to copy, screen sizes and accessibility target."},
	{Name: "Conventions", Hint: "Naming, folder layout, error handling, and one or two files that show the right way."},
	{Name: "Environments and release", Hint: "Local, staging and production, how a change reaches users and how to go back."},
	{Name: "Constraints and risks", Hint: "Performance targets, browsers, laws, budget, deadlines and parts that break easily."},
	{Name: "Off limits", Hint: "Files, systems and data the team must not touch."},
	{Name: "Sources of truth", Hint: "Specs, API documents, decision records and tickets, and which wins if two disagree."},
	{Name: "Working agreement", Hint: "How much the team may do before it asks, who approves releases and how you like updates."},
}

// ReadInformation checks which required sections of the project information are filled in.
// A section counts as filled when it has text besides comments and no line that is still
// marked TODO.
// @param text the Markdown text
// @returns the required sections in order, each with its state.
func ReadInformation(text string) []InformationSection {
	bodies := map[string][]string{}
	current, fenced := "", false
	for _, line := range strings.Split(informationComment.ReplaceAllString(text, ""), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, informationFence) {
			fenced = !fenced
			continue
		}
		if name, heading := strings.CutPrefix(line, informationHeading); heading && !fenced {
			current = strings.ToLower(strings.TrimSpace(name))
			continue
		}
		if line != "" {
			bodies[current] = append(bodies[current], line)
		}
	}
	sections := append([]InformationSection{}, informationSections...)
	for index := range sections {
		body := bodies[strings.ToLower(sections[index].Name)]
		sections[index].Filled = len(body) > 0
		for _, line := range body {
			if strings.HasPrefix(strings.TrimLeft(line, "-*+ "), informationTodo) {
				sections[index].Filled = false
			}
		}
	}
	return sections
}

// InformationTemplate builds an empty project information file with every required section.
// @returns the Markdown text.
func InformationTemplate() string {
	var text strings.Builder
	text.WriteString(informationOpening)
	for _, section := range informationSections {
		text.WriteString("\n" + informationHeading + section.Name + "\n<!-- " + section.Hint + " -->\n" + informationTodo + "\n")
	}
	return text.String()
}

// Problem says what is wrong with an existing project information file.
// @returns what to correct, or an empty string when the file is complete or absent.
func (information Information) Problem() string {
	if !information.Exists {
		return ""
	}
	if information.Cut {
		return information.Path + " is too long, so agents miss the end. Shorten it to 8 KiB."
	}
	var missing []string
	for _, section := range information.Sections {
		if !section.Filled {
			missing = append(missing, section.Name)
		}
	}
	if len(missing) == 0 {
		return ""
	}
	return information.Path + " is not complete. Fill in: " + strings.Join(missing, ", ") + "."
}
