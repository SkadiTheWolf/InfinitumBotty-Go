package lib

import "log"

func CheckErr(err error, stelle string) {

	if err != nil {
		log.Fatal("Fehler: ", err)
	}

}
