package service

import (
	"fmt"
	"strings"

	projectapi "github.com/meltus-bwire/openet/internal/project/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

func ownerRequest(project *projectapi.Project, plan *projectapi.Message) string {
	var entries []string
	for _, message := range project.Messages {
		if message == plan {
			break
		}
		if message.Room != "" || message.Route != "" || message.Task != "" || message.Pending {
			continue
		}
		if message.Agent == 0 && message.To == plan.Agent {
			entries = append(entries, "Owner: "+shared.Limit(message.Body, maximumOwnerMessageBytes)+"\n")
		} else if message.Agent == plan.Agent && len(entries) > 0 {
			entries = append(entries, "Lead: "+shared.Limit(message.Body, maximumPromptMessageBytes)+"\n")
			if message.Decision == decisionAccept {
				entries = append(entries, acceptedPlanNote)
			}
		}
	}
	size, start := 0, len(entries)
	for start > 0 && size+len(entries[start-1]) <= maximumRequestBytes {
		start--
		size += len(entries[start])
	}
	text := strings.Join(entries[start:], "")
	if start > 0 {
		text = fmt.Sprintf("[%d earlier entries left out]\n", start) + text
	}
	return text
}
