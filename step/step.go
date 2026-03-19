package step

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/jarlex/gommander/gerrors"
	"github.com/jarlex/gommander/httpclient"
	"github.com/jarlex/gommander/report"
	"github.com/jarlex/gommander/task"
)

type Step struct {
	Name            string       `json:"name"`            // Step Name
	NumPetitions    int          `json:"numPetitions"`    // Number of petitions
	ConcurrentUsers int          `json:"concurrentUsers"` // Concurrent users
	TasksNames      []string     `json:"tasks"`           // Concurrent users
	Tasks           []*task.Task // Orderer tasks
}

func Read(filePath string, tasks map[string]*task.Task) (*Step, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read step file %s: %w", filePath, err)
	}

	var s Step
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("parse step file %s: %w", filePath, err)
	}

	var valErrs []*gerrors.ValidationError
	if s.Name == "" {
		valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "name"})
	}
	if len(s.TasksNames) == 0 {
		valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "tasks"})
	}
	if s.ConcurrentUsers <= 0 {
		valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "concurrentUsers", Message: "must be > 0"})
	}
	if s.NumPetitions <= 0 {
		valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "numPetitions", Message: "must be > 0"})
	}
	if len(valErrs) > 0 {
		return nil, &gerrors.ValidationErrors{Errs: valErrs}
	}

	for _, taskName := range s.TasksNames {
		resolvedTask := tasks[taskName]
		if resolvedTask == nil {
			return nil, fmt.Errorf("step %s references unknown task %s", s.Name, taskName)
		}
		s.Tasks = append(s.Tasks, resolvedTask)
	}

	return &s, nil
}

func (s *Step) Execute(ctx context.Context, client *httpclient.Client, base string, w io.Writer, onResult func(report.RequestResult)) (*report.StepResult, error) {
	var wg sync.WaitGroup
	reqCh := make(chan report.RequestResult, s.ConcurrentUsers*2)
	wg.Add(s.ConcurrentUsers)

	var results []report.RequestResult
	doneCh := make(chan struct{})
	go func() {
		for r := range reqCh {
			if onResult != nil {
				onResult(r)
			}
			results = append(results, r)
		}
		close(doneCh)
	}()

	startTime := time.Now()

	for user := 0; user < s.ConcurrentUsers; user++ {
		go func(user int) {
			defer wg.Done()

			for petition := user; petition < s.NumPetitions; petition += s.ConcurrentUsers {
				var previousData map[string]interface{}

				for _, tsk := range s.Tasks {
					var duration time.Duration
					var status int
					var err error
					previousData, status, duration, err = tsk.Execute(ctx, client, base, previousData)

					reqCh <- report.RequestResult{
						StepName:       s.Name,
						TaskName:       tsk.Name,
						RequestName:    tsk.NameRequest,
						User:           user,
						Petition:       petition,
						Duration:       duration,
						StatusCode:     status,
						ExpectedStatus: tsk.ExpectedStatus,
						Err:            err,
					}

					if err != nil {
						// Break to next petition, skipping remaining tasks for this petition
						break
					}
				}
			}
		}(user)
	}

	wg.Wait()
	close(reqCh)
	<-doneCh

	res := &report.StepResult{
		Name:     s.Name,
		Results:  results,
		Duration: time.Since(startTime),
	}

	return res, nil
}
