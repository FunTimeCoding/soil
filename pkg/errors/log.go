package errors

import "log"

func Log(e error) {
	if e != nil {
		log.Println(e)
	}
}
