//go:build !windows

package safeio

// The crypto code is portable. Refuse IO until a platform has an audited adapter.
type Pending struct{}

func Open(string, bool) (*Input, error)    { return nil, ErrPath }
func Stage(string) (*Pending, error)       { return nil, ErrPath }
func (*Pending) Write([]byte) (int, error) { return 0, ErrPath }
func (*Pending) Abort() error              { return ErrPath }
func (*Pending) Commit() error             { return ErrPath }
