package domain

import (
	"strings"
	"testing"
)

func TestClarificationNeedsAReasonedRecommendation(test *testing.T) {
	valid := func() Clarification {
		return Clarification{Understanding: "A form", Questions: []Question{{Text: "Which colour?", Options: []Option{{Label: "Blue", Reason: "Brand colour"}}}}}
	}
	if err := valid().Check(); err != nil {
		test.Fatal(err)
	}
	for name, spoil := range map[string]func(*Clarification){
		"no understanding": func(clarification *Clarification) { clarification.Understanding = " " },
		"no questions":     func(clarification *Clarification) { clarification.Questions = nil },
		"five questions":   func(clarification *Clarification) { clarification.Questions = make([]Question, 5) },
		"empty question":   func(clarification *Clarification) { clarification.Questions[0].Text = "" },
		"no options":       func(clarification *Clarification) { clarification.Questions[0].Options = nil },
		"no reason":        func(clarification *Clarification) { clarification.Questions[0].Options[0].Reason = "" },
		"option far too long": func(clarification *Clarification) {
			clarification.Questions[0].Options[0].Label = strings.Repeat("x", 201)
		},
		"reason with a NUL": func(clarification *Clarification) { clarification.Questions[0].Why = "a\x00" },
	} {
		clarification := valid()
		spoil(&clarification)
		if clarification.Check() == nil {
			test.Error("accepted", name)
		}
	}
}
