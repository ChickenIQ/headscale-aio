package hs

func Value[T any](res interface{ Result() (T, error) }, err error) (T, error) {
	if err != nil {
		var zero T
		return zero, err
	}

	return res.Result()
}

func Err[T any](res interface{ Result() (T, error) }, err error) error {
	_, err = Value(res, err)
	return err
}

func Empty(res interface{ Err() error }, err error) error {
	if err != nil {
		return err
	}

	return res.Err()
}

func orNil(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
