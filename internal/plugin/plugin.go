package plugin

import (
	"context"
	"github.com/linuxsuren/netweaver/internal/model"
)

type EventSink interface{ Emit(model.Event) }
type Extension interface {
	Name() string
	Run(context.Context, []string, EventSink) error
}
