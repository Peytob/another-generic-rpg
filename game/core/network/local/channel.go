package local

func replaceOldest[T any](ch chan T, value T) bool {
	select {
	case ch <- value:
		return false
	default:
	}

	select {
	case <-ch:
	default:
	}

	select {
	case ch <- value:
	default:
	}

	return true
}
