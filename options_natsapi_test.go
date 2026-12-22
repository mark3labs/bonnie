package bonnie

import (
	"context"
	"strings"
	"testing"

	"github.com/mark3labs/bonnie/channel/natsapi"
	"github.com/mark3labs/bonnie/runtime"
)

func TestWithNATSAPIOption(t *testing.T) {
	t.Parallel()
	var c config
	WithNATSAPI(natsapi.Config{})(&c)
	if len(c.channels) != 1 {
		t.Fatalf("channels = %d, want 1", len(c.channels))
	}
	// An empty Config is rejected by natsapi.New when the channel is constructed.
	runner := runtime.NewRunner(runtime.NewMemoryJournal(), func(context.Context, *runtime.Session) (runtime.Agent, error) {
		return nil, nil
	})
	if _, err := c.channels[0](runner); err == nil || !strings.Contains(err.Error(), "nats-api") {
		t.Fatalf("channel build err = %v, want natsapi validation error", err)
	}
}
