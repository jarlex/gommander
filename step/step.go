package step

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/jarlex/gommander/httpclient"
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

	for _, taskName := range s.TasksNames {
		resolvedTask := tasks[taskName]
		if resolvedTask == nil {
			return nil, fmt.Errorf("step %s references unknown task %s", s.Name, taskName)
		}
		s.Tasks = append(s.Tasks, resolvedTask)
	}

	return &s, nil
}

func (s *Step) Execute(ctx context.Context, client *httpclient.Client, base string) error {
	if s.ConcurrentUsers <= 0 {
		return fmt.Errorf("step %s requires concurrentUsers > 0", s.Name)
	}

	if s.NumPetitions < 0 {
		return fmt.Errorf("step %s requires numPetitions >= 0", s.Name)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, s.ConcurrentUsers)
	wg.Add(s.ConcurrentUsers)

	for user := 0; user < s.ConcurrentUsers; user++ {
		go func(user int) {
			defer wg.Done()

			for petition := user; petition < s.NumPetitions; petition += s.ConcurrentUsers {
				var previousData map[string]interface{}
				var totalTime int64
				totalTime = 0

				for _, tsk := range s.Tasks {
					var duration time.Duration
					var err error
					previousData, duration, err = tsk.Execute(ctx, client, base, previousData)
					if err != nil {
						errCh <- fmt.Errorf("%s|U%d|FAIL|%s|%d|%w", s.Name, user, tsk.Name, petition, err)
						return
					}
					fmt.Printf("%s|U%d|%d ns|T%s|%d\n", s.Name, user, duration.Nanoseconds(), tsk.Name, petition)
					totalTime = totalTime + duration.Nanoseconds()
				}

				fmt.Printf("T|%s|U%d|%d ns|%d\n", s.Name, user, totalTime, petition)
			}
		}(user)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			return err
		}
	}

	return nil
}
