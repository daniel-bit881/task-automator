package task

import (
	"fmt"
	"time"
)

type Executor struct {}

func NewExecutor() *Executor {
	return &Executor{}
}

func (e *Executor) Execute(task func()) {
	task()
}

// Add function to register tasks with scheduler
func (e *Executor) RegisterTask(s *Scheduler, spec string, task func()) (cron.EntryID, error) {
	return s.AddTask(spec, task)
}
