package cli

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/johnnymayodev/agents/agent-links/internal/ui"
)

func TestWizardOutcome(t *testing.T) {
	cases := []struct {
		name   string
		result ui.WizardResult
		want   string
	}{
		{name: "cancelled", result: ui.WizardResult{Cancelled: true}, want: "Cancelled. No changes made."},
		{name: "no changes", result: ui.WizardResult{NoChanges: true}, want: "No changes made."},
		{name: "applied", result: ui.WizardResult{Applied: true}, want: ""},
		{name: "unfinished", result: ui.WizardResult{}, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := wizardOutcome(tc.result); got != tc.want {
				t.Fatalf("wizardOutcome(%+v) = %q, want %q", tc.result, got, tc.want)
			}
		})
	}
}

func TestFinishWizard(t *testing.T) {
	cases := []struct {
		name       string
		result     ui.WizardResult
		want       string
		wantCalled bool
	}{
		{
			name:   "cancelled",
			result: ui.WizardResult{Cancelled: true},
			want:   "Cancelled. No changes made.\n",
		},
		{
			name:   "no changes",
			result: ui.WizardResult{NoChanges: true},
			want:   "No changes made.\n",
		},
		{
			name: "applied prints the summary before applying",
			result: ui.WizardResult{
				Applied: true,
				Review:  ui.Review{Summary: "Confirmation received; applying plan (create 1 symlink(s))."},
			},
			want:       "Confirmation received; applying plan (create 1 symlink(s)).\napplied\n",
			wantCalled: true,
		},
		{name: "unfinished prints nothing", result: ui.WizardResult{}, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			called := false
			result := tc.result
			result.Review.Apply = func(stdout, _ io.Writer) error {
				called = true
				io.WriteString(stdout, "applied\n")
				return nil
			}
			if err := finishWizard(result, ui.Prompter{Out: &out, Err: io.Discard}); err != nil {
				t.Fatalf("finishWizard() error = %v", err)
			}
			if got := out.String(); got != tc.want {
				t.Fatalf("finishWizard() output = %q, want %q", got, tc.want)
			}
			if called != tc.wantCalled {
				t.Fatalf("finishWizard() called apply = %v, want %v", called, tc.wantCalled)
			}
		})
	}
}

func TestFinishWizardReturnsApplyError(t *testing.T) {
	wantErr := errors.New("apply failed")
	result := ui.WizardResult{
		Applied: true,
		Review: ui.Review{
			Summary: "summary",
			Apply:   func(io.Writer, io.Writer) error { return wantErr },
		},
	}
	var out strings.Builder
	if err := finishWizard(result, ui.Prompter{Out: &out, Err: io.Discard}); !errors.Is(err, wantErr) {
		t.Fatalf("finishWizard() error = %v, want %v", err, wantErr)
	}
	if got := out.String(); got != "summary\n" {
		t.Fatalf("finishWizard() output = %q, want %q", got, "summary\n")
	}
}

func TestLinkNoChangesLine(t *testing.T) {
	cases := []struct {
		name        string
		created     bool
		interactive bool
		want        string
	}{
		{name: "plain", created: false, interactive: false, want: "No changes made."},
		{name: "plain after setup", created: true, interactive: false, want: "No changes made."},
		{name: "interactive", created: false, interactive: true, want: "No changes made."},
		{name: "interactive after setup", created: true, interactive: true, want: "No links were changed."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := linkNoChangesLine(tc.created, tc.interactive); got != tc.want {
				t.Fatalf("linkNoChangesLine(%v, %v) = %q, want %q", tc.created, tc.interactive, got, tc.want)
			}
		})
	}
}
