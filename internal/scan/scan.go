package scan

import "errors"

var ErrDisk = errors.New("not enough free disk")

type Source struct {
	Name    string
	List    func() (int, error)
	Present bool
}

type Result struct {
	Name   string
	Count  int
	Err    error
	Gone   bool
	Status string
}

// Run isolates failures: one source error does not stop the others.
// Missing sources are marked gone and are not deleted.
func Run(sources []Source, free, need uint64) ([]Result, error) {
	if free < need {
		return nil, ErrDisk
	}
	out := make([]Result, 0, len(sources))
	for _, src := range sources {
		if !src.Present {
			out = append(out, Result{Name: src.Name, Gone: true, Status: "gone"})
			continue
		}
		n, err := src.List()
		out = append(out, Result{Name: src.Name, Count: n, Err: err, Status: statusOf(err)})
	}
	return out, nil
}

func statusOf(err error) string {
	if err != nil {
		return "error"
	}
	return "ok"
}

// Notify writes the alert when the system notifier fails, and returns that error
// only after the alert is stored. A failed notification must not drop the RED.
func Notify(send func(string) error, log func(string) error, message string) error {
	err := send(message)
	if err == nil {
		return nil
	}
	if logErr := log(message); logErr != nil {
		return logErr
	}
	return err
}
