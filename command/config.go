package command

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jarlex/gommander/plan"
	"github.com/jarlex/gommander/request"
	"github.com/jarlex/gommander/step"
	"github.com/jarlex/gommander/task"
)

type Config struct {
	Plan     *plan.Plan
	Steps    map[string]*step.Step
	Tasks    map[string]*task.Task
	Requests map[string]*request.Request
}

func Read(planFolder string, planFilename ...string) (*Config, error) {
	conf := &Config{}
	conf.Requests = make(map[string]*request.Request)
	conf.Steps = make(map[string]*step.Step)
	conf.Tasks = make(map[string]*task.Task)

	// Read all Requests
	dir := filepath.Join(planFolder, "requests")
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read requests dir %s: %w", dir, err)
	}

	for _, f := range files {
		if f.IsDir() || filepath.Ext(f.Name()) != ".json" {
			continue
		}
		aRes, err := request.Read(filepath.Join(dir, f.Name()))
		if err != nil {
			return nil, err
		}
		conf.Requests[aRes.Name] = aRes
	}

	// Read all Tasks
	dir = filepath.Join(planFolder, "tasks")
	files, err = os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read tasks dir %s: %w", dir, err)
	}

	for _, f := range files {
		if f.IsDir() || filepath.Ext(f.Name()) != ".json" {
			continue
		}
		aTask, err := task.Read(filepath.Join(dir, f.Name()), conf.Requests)
		if err != nil {
			return nil, err
		}
		conf.Tasks[aTask.Name] = aTask
	}

	// Read all Steps
	dir = filepath.Join(planFolder, "steps")
	files, err = os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read steps dir %s: %w", dir, err)
	}

	for _, f := range files {
		if f.IsDir() || filepath.Ext(f.Name()) != ".json" {
			continue
		}
		aStep, err := step.Read(filepath.Join(dir, f.Name()), conf.Tasks)
		if err != nil {
			return nil, err
		}
		conf.Steps[aStep.Name] = aStep
	}

	// Read Plan
	planFile := planFolder
	if len(planFilename) > 0 {
		planFile = strings.Join([]string{planFile, planFilename[0]}, string(os.PathSeparator))
	} else {
		planFile = strings.Join([]string{planFile, "plan.json"}, string(os.PathSeparator))
	}
	conf.Plan, err = plan.Read(planFile, conf.Steps)
	if err != nil {
		return nil, err
	}

	return conf, nil
}
