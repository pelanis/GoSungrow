package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const (
	detailPath     = "/v1/powerStationService/getPsDetail"
	withTypePath   = "/v1/powerStationService/getPsDetailWithPsType"
	singlePagePath = "/v1/powerStationService/getPsDetailForSinglePage"
)

func fakeServer(t *testing.T, responses map[string]string) (*Web, *[]string) {
	t.Helper()
	deniedPaths = sync.Map{}
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		response, allowed := responses[r.URL.Path]
		if !allowed {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)

	web := &Web{}
	if err := web.SetUrl(server.URL); err != nil {
		t.Fatal(err)
	}
	return web, &paths
}

func TestFetchMergesAlternativesWhenDenied(t *testing.T) {
	web, paths := fakeServer(t, map[string]string{
		withTypePath:   `{"result_code":"1","result_data":{"today_energy":"9","month_energy":"2"}}`,
		singlePagePath: `{"result_code":"1","result_data":{"today_energy":"1","coal_reduce":"3"}}`,
	})

	for range [2]struct{}{} {
		body, err := web.fetch(detailPath, []byte(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		var response struct {
			Code string            `json:"result_code"`
			Data map[string]string `json:"result_data"`
		}
		if err = json.Unmarshal(body, &response); err != nil {
			t.Fatal(err)
		}
		if response.Code != "1" || response.Data["today_energy"] != "1" ||
			response.Data["month_energy"] != "2" || response.Data["coal_reduce"] != "3" {
			t.Fatalf("unexpected response: %s", body)
		}
	}

	want := strings.Join([]string{detailPath, singlePagePath, withTypePath, singlePagePath, withTypePath}, ",")
	if got := strings.Join(*paths, ","); got != want {
		t.Errorf("requests = %s, want %s", got, want)
	}
}

func TestFetchKeepsPrimaryResponseWhenAllowed(t *testing.T) {
	want := `{"result_data":{"today_energy":"1"}}`
	web, paths := fakeServer(t, map[string]string{detailPath: want})

	body, err := web.fetch(detailPath, []byte(`{}`))
	if err != nil || string(body) != want || len(*paths) != 1 {
		t.Errorf("body = %s, error = %v, requests = %v", body, err, *paths)
	}
}

func TestFetchReturnsErrorResponseUnchanged(t *testing.T) {
	want := `{"result_code":"er_token_login_invalid","result_data":null}`
	web, _ := fakeServer(t, map[string]string{withTypePath: want, singlePagePath: want})

	body, err := web.fetch(detailPath, []byte(`{}`))
	if err != nil || string(body) != want {
		t.Errorf("body = %s, error = %v", body, err)
	}
}

func TestFetchReportsDeniedPathWithoutAlternatives(t *testing.T) {
	web, _ := fakeServer(t, nil)

	_, err := web.fetch("/v1/other", []byte(`{}`))
	if !IsDenied(err) || !strings.Contains(err.Error(), "/v1/other") {
		t.Errorf("error = %v, want a denied error naming the path", err)
	}
}
