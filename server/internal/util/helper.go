package util

import "log"

func MustFatal(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func MustFatalWithReturn[T any](data T, err error) T {
	MustFatal(err)
	return data
}
