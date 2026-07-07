package main

import (
	"fmt"
	"os"

	ircc "github.com/SkadiTheWolf/InfinitumBotty-Go/irc_connection"
	sh "github.com/SkadiTheWolf/InfinitumBotty-Go/say_hi"
)

func main() {
	c, err := ircc.NewIrcConnection("irc.libera.chat:6667", "BottyGoDev", "faust-bot")

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	h := sh.NewSayHiMessageHandler(c)
	c.Run(&h)
}
