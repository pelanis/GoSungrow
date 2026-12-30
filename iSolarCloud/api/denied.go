package api

import (
	"encoding/json"
	"strings"
	"sync"
)

const deniedStatus = "403 Forbidden"

var deniedAlternatives = map[string][]string{
	"/v1/powerStationService/getPsDetail": {
		"/v1/powerStationService/getPsDetailForSinglePage",
		"/v1/powerStationService/getPsDetailWithPsType",
	},
}

var deniedPaths sync.Map

func IsDenied(err error) bool {
	return err != nil && strings.Contains(err.Error(), deniedStatus)
}

func (w *Web) fetch(path string, body []byte) ([]byte, error) {
	alternatives := deniedAlternatives[path]
	if _, denied := deniedPaths.Load(path); !denied {
		response, err := w.post(path, body)
		if !IsDenied(err) || len(alternatives) == 0 {
			return response, err
		}
		deniedPaths.Store(path, true)
	}
	return w.fetchMerged(alternatives, body)
}

func (w *Web) fetchMerged(paths []string, body []byte) ([]byte, error) {
	var merged map[string]json.RawMessage
	fields := make(map[string]json.RawMessage)

	for _, path := range paths {
		response, err := w.post(path, body)
		if err != nil {
			return nil, err
		}

		var envelope, result map[string]json.RawMessage
		if err = json.Unmarshal(response, &envelope); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(envelope["result_data"], &result); err != nil || result == nil {
			return response, nil
		}

		if merged == nil {
			merged = envelope
		}
		for name, value := range result {
			if _, exists := fields[name]; !exists {
				fields[name] = value
			}
		}
	}

	data, err := json.Marshal(fields)
	if err != nil {
		return nil, err
	}
	merged["result_data"] = data
	return json.Marshal(merged)
}
