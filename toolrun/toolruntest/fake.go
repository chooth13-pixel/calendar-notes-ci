package toolruntest

import (
	"strings"

	"github.com/chooth13-pixel/calendar-notes-ci/toolrun"
)

type Fake struct {
	calls   []string
	replies map[string]Reply
}

type Reply struct {
	Output   string
	ExitCode int
}

func New() *Fake {
	return &Fake{replies: map[string]Reply{}}
}

// Reply sets what a call returns, matched by its command exactly as Calls shows it.
func (f *Fake) Reply(command string, reply Reply) {
	f.replies[command] = reply
}

func (f *Fake) Run(name string, args ...string) error {
	_, err := f.answer(name, args)
	return err
}

func (f *Fake) Output(name string, args ...string) (string, error) {
	return f.answer(name, args)
}

// Calls returns each call as the tool's name and its arguments joined by spaces, such as "git branch --show-current".
func (f *Fake) Calls() []string {
	return f.calls
}

func (f *Fake) answer(name string, args []string) (string, error) {
	command := command(name, args)
	f.calls = append(f.calls, command)
	reply := f.replies[command]
	output := strings.TrimSpace(reply.Output)
	if reply.ExitCode == 0 {
		return output, nil
	}
	return output, &toolrun.ExitError{Command: command, Code: reply.ExitCode}
}

func command(name string, args []string) string {
	return strings.Join(append([]string{name}, args...), " ")
}
