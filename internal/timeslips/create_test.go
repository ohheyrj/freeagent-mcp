package timeslips

import (
	"encoding/json"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func validCreateTimeslipInput() createTimeslipInput {
	return createTimeslipInput{
		UserID:    "1",
		ProjectID: "2",
		TaskID:    "3",
		DatedOn:   "2026-02-28",
		Hours:     "1.5",
	}
}

func TestValidateCreateTimeslipRejectsEmptyDate(t *testing.T) {
	input := validCreateTimeslipInput()
	input.DatedOn = ""

	err := validateCreateTimeslip(input)
	if err == nil || !strings.Contains(err.Error(), "dated_on") {
		t.Fatalf("expected a dated_on error for an empty date, got %v", err)
	}
}

func TestValidateCreateTimeslipRejectsInvalidDate(t *testing.T) {
	input := validCreateTimeslipInput()
	input.DatedOn = "2026-02-30"

	err := validateCreateTimeslip(input)
	if err == nil || !strings.Contains(err.Error(), "dated_on") {
		t.Fatalf("expected a dated_on error for an impossible date, got %v", err)
	}
}

func TestValidateCreateTimeslipAcceptsValidInput(t *testing.T) {
	input := validCreateTimeslipInput()
	if err := validateCreateTimeslip(input); err != nil {
		t.Fatalf("expected valid date to pass: %v", err)
	}
}

func TestValidateCreateTimeslipRejectsInvalidUserID(t *testing.T) {
	input := validCreateTimeslipInput()
	input.UserID = "abc"

	err := validateCreateTimeslip(input)
	if err == nil || !strings.Contains(err.Error(), "user_id") {
		t.Fatalf("expected a user_id error for a nonnumeric ID, got %v", err)
	}
}

func TestValidateCreateTimeslipRejectsInvalidProjectID(t *testing.T) {
	input := validCreateTimeslipInput()
	input.ProjectID = "abc"

	err := validateCreateTimeslip(input)
	if err == nil || !strings.Contains(err.Error(), "project_id") {
		t.Fatalf("expected a project_id error for a nonnumeric ID, got %v", err)
	}
}

func TestValidateCreateTimeslipRejectsInvalidTaskID(t *testing.T) {
	input := validCreateTimeslipInput()
	input.TaskID = "abc"

	err := validateCreateTimeslip(input)
	if err == nil || !strings.Contains(err.Error(), "task_id") {
		t.Fatalf("expected a task_id error for a nonnumeric ID, got %v", err)
	}
}

func TestValidateCreateTimeslipRejectsZeroHours(t *testing.T) {
	input := validCreateTimeslipInput()
	input.Hours = "0.00"

	err := validateCreateTimeslip(input)
	if err == nil || !strings.Contains(err.Error(), "hours") {
		t.Fatalf("expected an hours error for zero hours, got %v", err)
	}
}

func TestValidateCreateTimeslipRejectsScientificNotationHours(t *testing.T) {
	input := validCreateTimeslipInput()
	input.Hours = "1e2"

	err := validateCreateTimeslip(input)
	if err == nil || !strings.Contains(err.Error(), "hours") {
		t.Fatalf("expected an hours error, got %v", err)
	}
}

func TestCreateTimeslipCallsFreeAgent(t *testing.T) {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/timeslips" {
			t.Errorf("expected POST /timeslips, got %s %s", r.Method, r.URL.Path)
		}
		var payload struct {
			Timeslip struct {
				Hours string `json:"hours"`
			} `json:"timeslip"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode timeslip request: %v", err)
			return
		}
		if got := payload.Timeslip.Hours; got != "1.5" {
			t.Errorf("expected timeslip.hours to be %q, got %q", "1.5", got)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"timeslip":{"url":"https://example.test/v2/timeslips/42","dated_on":"2026-02-28","hours":"1.5"}}`)
	}))
	defer fake.Close()
	originalBaseURL := freeagent.BaseURL
	t.Cleanup(func() {
		freeagent.BaseURL = originalBaseURL
	})
	freeagent.BaseURL = fake.URL
	server := mcp.NewServer(&mcp.Implementation{Name: "freeagent-mcp"}, nil)
	faClient := &freeagent.Client{HTTPClient: fake.Client()}
	Register(server, faClient, &sync.Mutex{}, Options{Create: true})
	ctx := t.Context()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("connect server: %v", err)
	}
	defer serverSession.Close()

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
	session, err := mcpClient.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "create_timeslip",
		Arguments: validCreateTimeslipInput(),
	})
	if err != nil {
		t.Fatalf("call create_timeslip: %v", err)
	}
	if result.IsError {
		t.Fatal("create_timeslip returned a tool error")
	}
	output, ok := result.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("expected structured output, got %T", result.StructuredContent)
	}

	timeslip, ok := output["timeslip"].(map[string]any)
	if !ok {
		t.Fatal("expected a timeslip object in the response")
	}

	if got := timeslip["url"]; got != "https://example.test/v2/timeslips/42" {
		t.Errorf("expected the saved timeslip URL, got %v", got)
	}
}
