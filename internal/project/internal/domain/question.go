package domain

import (
	"errors"

	"github.com/meltus-bwire/openet/internal/shared"
)

const (
	maximumQuestions               = 4
	maximumOptions                 = 4
	maximumQuestionCharacters      = 400
	maximumReasonCharacters        = 600
	maximumLabelCharacters         = 200
	maximumUnderstandingCharacters = 2000
)

type Option struct {
	Label  string `json:"label"`
	Reason string `json:"reason,omitempty"`
}

type Question struct {
	Text    string   `json:"question"`
	Why     string   `json:"why,omitempty"`
	Options []Option `json:"options,omitempty"`
}

type Clarification struct {
	Understanding string     `json:"understanding"`
	Questions     []Question `json:"questions"`
}

func optional(text string, count int) bool {
	return text == "" || shared.Valid(text, count)
}

// Check validates the questions an agent wants to ask, where the first option of each is
// the agent's recommendation.
// @returns an error naming the first problem, or nil when the owner can be asked.
func (clarification Clarification) Check() error {
	if !shared.Valid(clarification.Understanding, maximumUnderstandingCharacters) {
		return errors.New("state your understanding of the task in up to 2000 characters")
	}
	if len(clarification.Questions) == 0 || len(clarification.Questions) > maximumQuestions {
		return errors.New("ask one to four questions")
	}
	for _, question := range clarification.Questions {
		if !shared.Valid(question.Text, maximumQuestionCharacters) || !optional(question.Why, maximumReasonCharacters) {
			return errors.New("write each question in up to 400 characters and its reason in up to 600")
		}
		if len(question.Options) == 0 || len(question.Options) > maximumOptions {
			return errors.New("give each question one to four options, your recommendation first")
		}
		for _, option := range question.Options {
			if !shared.Valid(option.Label, maximumLabelCharacters) || !optional(option.Reason, maximumReasonCharacters) {
				return errors.New("write each option in up to 200 characters and its reason in up to 600")
			}
		}
		if question.Options[0].Reason == "" {
			return errors.New("explain why you recommend the first option")
		}
	}
	return nil
}
