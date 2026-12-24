package service

import (
	"fmt"
	"slices"
	"strings"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
)

func historyEntry(earlier *projectapi.Task) string {
	if earlier.Feedback == "" {
		return ""
	}
	if len(earlier.Questions) > 0 {
		return "\nYour questions in " + earlier.ID + " and the owner's answers:\n" + earlier.Feedback
	}
	if earlier.Need != "" {
		return "\nResuming " + earlier.ID + " after blocker: " + earlier.Need + "\nUpdate: " + earlier.Feedback
	}
	return "\nReview feedback for " + earlier.ID + ": " + earlier.Feedback
}

func history(project *projectapi.Project, task *projectapi.Task) string {
	var entries []string
	seen := map[string]bool{task.ID: true}
	size, omitted := 0, 0
	for earlier := project.Task(task.Previous); earlier != nil && !seen[earlier.ID]; earlier = project.Task(earlier.Previous) {
		seen[earlier.ID] = true
		entry := historyEntry(earlier)
		if entry == "" {
			continue
		}
		if omitted > 0 || size+len(entry) > maximumHistoryBytes {
			omitted++
			continue
		}
		size += len(entry)
		entries = append(entries, entry)
	}
	if len(entries) == 0 {
		return ""
	}
	slices.Reverse(entries)
	heading := "\nAnswers and feedback from the owner on this task so far, oldest first. All of them still apply. The latest wins where two disagree."
	if omitted > 0 {
		heading += fmt.Sprintf(" The %d oldest entries were left out because the history is too long.", omitted)
	}
	return heading + strings.Join(entries, "")
}
