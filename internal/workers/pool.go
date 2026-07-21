package workers

func SendUsers[T any] (
	jobs []T,
	worker func(T) error,
) error {
	//TODO: Implement General workers
	return nil
}