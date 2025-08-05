package try

func Try[T interface{}](f func() (T, error), fe func(error) T) T {
	v, err := f()
	if err != nil {
		return fe(err)
	}
	return v
}

func TryUArgs[T interface{}](f func(...any) (T, error), fe func(error, ...any) T, args ...any) T {
	v, err := f(args...)
	if err != nil {
		return fe(err, args...)
	}
	return v
}

func TryArgs[TA interface{}, T interface{}](args TA, f func(TA) (T, error), fe func(error, TA) T) T {
	v, err := f(args)
	if err != nil {
		return fe(err, args)
	}
	return v
}
