package cast

import (
	"fmt"
)

func As[C any, T any](t T) (C, error) {
	var zero C

	switch c := any(t).(type) {
	case C:
		return c, nil
	case *C:
		if c != nil {
			return *c, nil
		}

		return zero, fmt.Errorf("unexpected nil *%T", t)
	}

	return zero, fmt.Errorf("unexpected type %T; want %T", t, zero)
}
