//go:build !linux

package ledger

import "fmt"

func lockFile(path string) (func(), error) {
	return nil, fmt.Errorf("ledger: file locking requires linux")
}
