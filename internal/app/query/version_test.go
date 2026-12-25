package query_test

import (
	"context"
	"testing"

	"github.com/OPAL-vpn/opal-core/internal/app/query"
)

type fixedBuildInfo query.BuildInfo

func (f fixedBuildInfo) BuildInfo() query.BuildInfo { return query.BuildInfo(f) }

func TestVersionHandlerReturnsWhatTheReaderReports(t *testing.T) {
	want := query.BuildInfo{Version: "1.0.0", Commit: "0123abc", GoVersion: "go1.27.5"}

	got, err := query.NewVersionHandler(fixedBuildInfo(want)).Handle(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestNewVersionHandlerPanicsWithoutReader(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("want a panic for a nil reader")
		}
	}()

	query.NewVersionHandler(nil)
}
