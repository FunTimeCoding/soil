package errors

import "log"

func Exit(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
