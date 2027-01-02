// Package tasks provides MCP tools for FreeAgent tasks.
package tasks

import (
	"sync"

	"freeagent-mcp/internal/deletion"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fatasks "github.com/ohheyrj/go-freeagent/tasks"
)

// Options enables individual task writes. The zero value is read-only.
type Options struct{ Create, Update, Delete bool }

// Register adds task reads and any enabled writes. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerReads(server, client, mu)
	if opts.Create {
		registerCreateTask(server, client, mu)
	}
	if opts.Update {
		registerUpdateTask(server, client, mu)
	}
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_task",
			"Delete a FreeAgent task by its task ID.",
			"task_id", func(in getTaskInput) string { return in.TaskID }, fatasks.Delete)
	}
}

func registerReads(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListTasks(server, client, mu)
	registerGetTask(server, client, mu)
}
