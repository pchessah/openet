package service

import (
	handoffapi "github.com/meltus-bwire/openet/internal/handoff/api"
	projectapi "github.com/meltus-bwire/openet/internal/project/api"

	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	"github.com/meltus-bwire/openet/internal/shared"
)

func execute(project *projectapi.Project, ctx context.Context, agent agentapi.Agent, task *projectapi.Task) {
	record := func(line string) {
		project.Mu.Lock()
		defer project.Mu.Unlock()
		task.Log = append(task.Log, shared.Limit(line, maximumLineBytes))
		if len(task.Log) > maximumLogLength {
			task.Log = task.Log[len(task.Log)-maximumLogEntries:]
		}
		project.Notify()
	}
	var result, diff, commit string
	var err error
	clarifying := needsClarifying(agent, task)
	if clarifying && informationMissing(project, task) {
		return
	}
	if project.Simulated {
		for _, line := range []string{"Preparing simulated workspace…", "Reading assignment…", "Simulating work…", "Preparing review…"} {
			record(line)
			if err = shared.Delay(ctx, executeWaitMilliseconds*time.Millisecond); err != nil {
				break
			}
		}
		result = "Simulation completed. No files changed."
		if clarifying {
			result = sampleQuestions
		} else if agent.Access == agentapi.AccessEdit {
			diff = projectapi.SampleDiff(task)
		}
	} else {
		result, diff, commit, err = run(project, ctx, agent, task, record)
	}
	project.Mu.Lock()
	defer project.Mu.Unlock()
	defer project.Archive(task)
	defer handoffapi.ReportTask(project, task)
	if task.State == projectapi.StateCanceled {
		return
	}
	if ctx.Err() != nil && !errors.Is(err, context.DeadlineExceeded) {
		err = ctx.Err()
	}
	if err != nil {
		task.State = projectapi.StateFailed
		task.Result = shared.Limit(err.Error(), maximumErrorBytes)
		project.Event(agent.ID, task.ID+" failed · "+shared.Limit(task.Result, maximumResultBytes))
		project.Say(agent.ID, task.ID+" needs attention. Check the run log.").Task = task.ID
		return
	}
	task.Result = result
	task.Diff = diff
	task.Commit = commit
	if clarifying {
		askOwner(project, task, clarificationOrText(result))
		return
	}
	if raw, asked := questionLine(result); asked && agent.Clarify {
		askOwner(project, task, clarificationOrText(raw))
		return
	}
	handoffapi.WorkerRequest(project, agent, task, result)
	if task.Need != "" {
		task.State = projectapi.StateBlocked
		project.Event(agent.ID, "Blocked · "+task.ID+" · "+task.Need)
		project.Say(agent.ID, "Waiting for help · "+task.Need).Task = task.ID
		return
	}
	task.State = projectapi.StateReview
	task.AwaitReview = project.Workflow.ReviewNew && task.Commit != "" && task.Commit != task.Base
	task.AwaitPublish = project.Workflow.AutoPublish && project.Workflow.Github && task.Commit != "" && task.Commit != task.Base
	project.Event(agent.ID, "Submitted "+task.ID+" for review")
	project.Say(agent.ID, task.Title+" is ready for review.").Task = task.ID
}

func run(project *projectapi.Project, ctx context.Context, agent agentapi.Agent, task *projectapi.Task, record func(string)) (string, string, string, error) {
	fail := func(failure error) (string, string, string, error) { return "", "", "", failure }
	base, err := shared.Git(project.Root, argumentRevParse, argumentHEAD)
	if err != nil {
		return fail(err)
	}
	start := base
	feedback := ""
	if task.Previous != "" {
		project.Mu.Lock()
		prev := project.Task(task.Previous)
		if prev != nil {
			if saved := lastCommitted(project, prev); saved != nil {
				start = saved.Commit
				base = saved.Base
			}
			feedback = history(project, task)
		}
		project.Mu.Unlock()
		if prev == nil {
			return fail(errors.New("previous review is unavailable"))
		}
	}
	name := strings.ToLower(task.ID) + "-" + shared.Nonce()[:worktreeIDLength]
	branch := branchPrefix + name
	folder := filepath.Join(project.Folder, folderTrees, name)
	clarifying := needsClarifying(agent, task)
	write := agent.Access == agentapi.AccessEdit && !clarifying
	project.Mu.Lock()
	task.Base = base
	task.Folder = folder
	if write {
		task.Branch = branch
	}
	err = project.Save()
	project.Mu.Unlock()
	if err != nil {
		return fail(err)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	if write {
		record("Creating local branch " + branch)
		_, err = shared.Git(project.Root, argumentWorktree, argumentAdd, flagB, branch, folder, start)
	} else {
		record("Creating temporary read-only checkout")
		_, err = shared.Git(project.Root, argumentWorktree, argumentAdd, flagDetach, folder, start)
		defer projectapi.RemoveWorktree(project.Root, filepath.Join(project.Folder, folderTrees), folder, task.ID)
	}
	if err != nil {
		return fail(err)
	}
	rule := "Read-only analysis. Do not modify files. Return findings with file references."
	if write {
		rule = "Work only in this assigned worktree. Do not switch branches, commit, push or open PRs. Implement and verify the task. Summarize edits, tests and remaining concerns."
	}
	doc, problem := project.AgentContext(agent)
	if problem != nil {
		return fail(problem)
	}
	if clarifying {
		return clarify(project, ctx, agent, folder, doc+projectapi.Identity(agent), assignmentText(task)+feedback, record)
	}
	project.Mu.Lock()
	route := handoffapi.RoutingPrompt(project) + "\nIf blocked on a human action such as account setup, finish with one line OPENET_ACTION followed by the exact steps needed. Never ask for secret values.\n"
	route += handoffapi.Followup(project, agent.ID)
	if task.Route != "" {
		route += "\nFor this dependency, include OPENET_REPLY followed by one short plain-text line summarizing the interface or blockers to relay back through the leads. No secrets or raw file contents.\n"
	}
	project.Mu.Unlock()
	if agent.Clarify {
		route += questionRule
	}
	answer, err := project.Env.Runner.Run(ctx, agent, folder, doc+projectapi.Identity(agent)+rule+route+assignmentText(task)+feedback, write, record)
	if err != nil {
		return fail(err)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	if !write {
		return answer, "", "", nil
	}
	current, err := shared.Git(folder, argumentBranch, flagShowCurrent)
	if err != nil || current != branch {
		return fail(errors.New("branch changed, inspect the worktree"))
	}
	record("Recording local changes…")
	if _, err = shared.Git(folder, argumentAdd, flagA, "--", "."); err != nil {
		return fail(err)
	}
	files, err := shared.Git(folder, argumentDiff, flagCached, flagNameOnly)
	if err != nil {
		return fail(err)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	if files != "" {
		if _, err = shared.Git(folder, flagC, argumentUserNameOpenet, flagC, argumentUserEmailOpenetLocalhost, argumentCommit, flagM, "["+task.ID+"] "+task.Title); err != nil {
			return fail(fmt.Errorf("could not record the edits: %w. They are preserved, uncommitted, in %s. Check this repository's commit hooks and signing settings, then commit there yourself or retry the task", err, folder))
		}
	}
	commit, err := shared.Git(folder, argumentRevParse, argumentHEAD)
	if err != nil {
		return fail(err)
	}
	diff, err := shared.Git(folder, argumentDiff, flagNoExtDiff, flagNoTextconv, base, argumentHEAD, "--")
	return answer, diff, commit, err
}

func assignmentText(task *projectapi.Task) string {
	text := "\n" + task.Title + "\n" + task.Details
	if task.Request != "" {
		text += requestHeading + task.Request
	}
	return text
}

func informationMissing(project *projectapi.Project, task *projectapi.Task) bool {
	project.Mu.Lock()
	defer project.Mu.Unlock()
	information, err := project.Information()
	problem := information.Problem()
	if err != nil {
		problem = err.Error()
	}
	if problem == "" || task.State == projectapi.StateCanceled {
		return false
	}
	task.Need = problem
	task.State = projectapi.StateBlocked
	project.Event(task.Agent, "Blocked · "+task.ID+" · "+task.Need)
	project.Say(task.Agent, "I need the project information before I start. "+task.Need).Task = task.ID
	handoffapi.ReportTask(project, task)
	project.Archive(task)
	return true
}

func lastCommitted(project *projectapi.Project, task *projectapi.Task) *projectapi.Task {
	seen := map[string]bool{}
	for task != nil && task.Commit == "" && !seen[task.ID] {
		seen[task.ID] = true
		task = project.Task(task.Previous)
	}
	if task == nil || task.Commit == "" {
		return nil
	}
	return task
}

func clarify(project *projectapi.Project, ctx context.Context, agent agentapi.Agent, folder, opening, assignment string, record func(string)) (string, string, string, error) {
	project.Mu.Lock()
	updates := handoffapi.Followup(project, agent.ID)
	project.Mu.Unlock()
	record("Reading the task and preparing questions…")
	prompt := opening + clarifyRule + updates + assignment
	answer, err := project.Env.Runner.Run(ctx, agent, folder, prompt, false, record)
	if err != nil {
		return "", "", "", err
	}
	if _, problem := parseClarification(answer); problem != nil {
		record("The questions were not usable, asking the agent once more…")
		answer, err = project.Env.Runner.Run(ctx, agent, folder, prompt+"\nYour last reply could not be used: "+problem.Error()+". Respond with JSON only.", false, record)
	}
	return answer, "", "", err
}
