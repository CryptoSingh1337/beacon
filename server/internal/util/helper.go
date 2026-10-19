package util

import "log"

func MustFatal(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func MustFatalWithReturn[T any](data T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return data
}

func MustPanicWithReturn[T any](data T, err error) T {
	if err != nil {
		panic(err)
	}
	return data
}
