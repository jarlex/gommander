package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jarlex/gommander/httpclient"
	"github.com/jarlex/gommander/request"
)

type Task struct {
	Name           string   `json:"name"`
	PreviousData   []string `json:"previousData"`
	NextData       []string `json:"nextData"`
	ExpectedStatus int      `json:"expectedStatus"`
	NameRequest    string   `json:"request"`
	Request        *request.Request
}

type taskJSON struct {
	Name           string   `json:"name"`
	PreviousData   []string `json:"previousData"`
	NextData       []string `json:"nextData"`
	ExpectedStatus int      `json:"expectedStatus"`
	NameRequest    string   `json:"request"`
}

func Read(filePath string, requests map[string]*request.Request) (*Task, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read task file %s: %w", filePath, err)
	}

	var parsed taskJSON
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("parse task file %s: %w", filePath, err)
	}

	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		return nil, fmt.Errorf("decode task keys %s: %w", filePath, err)
	}

	if _, hasLegacy := keys["previusData"]; hasLegacy {
		return nil, fmt.Errorf("task %s uses legacy field 'previusData'; migrate to canonical 'previousData'", parsed.Name)
	}

	resolvedRequest := requests[parsed.NameRequest]
	if resolvedRequest == nil {
		return nil, fmt.Errorf("task %s references unknown request %s", parsed.Name, parsed.NameRequest)
	}

	t := Task{
		Name:           parsed.Name,
		PreviousData:   parsed.PreviousData,
		NextData:       parsed.NextData,
		ExpectedStatus: parsed.ExpectedStatus,
		NameRequest:    parsed.NameRequest,
		Request:        resolvedRequest,
	}

	return &t, nil
}

func (t *Task) Execute(ctx context.Context, client *httpclient.Client, base string, previousData map[string]interface{}) (map[string]interface{}, time.Duration, error) {
	if t.Request == nil {
		return nil, -1, fmt.Errorf("task %s has no request linked", t.Name)
	}

	if t.PreviousData != nil {
		for _, field := range t.PreviousData {
			value, ok := previousData[field]
			if !ok || value == "" {
				return nil, -1, fmt.Errorf("%s mandatory and not present in previousData", field)
			}
		}
	}

	resp, status, duration, err := t.Request.Execute(ctx, client, base, previousData)
	if err != nil {
		return nil, -1, err
	}

	if status != t.ExpectedStatus {
		return nil, -1, errors.New("Status not expected")
	}

	nextData := make(map[string]interface{})

	if t.NextData != nil {
		for _, field := range t.NextData {
			if resp[field] == "" {
				return nil, -1, fmt.Errorf("%s mandatory and not present in nextData", field)
			}
			nextData[field] = resp[field]
		}
	}

	return nextData, duration, nil
}
