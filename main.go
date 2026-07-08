package main

import (
	ircc "github.com/SkadiTheWolf/InfinitumBotty-Go/irc_connection"
	//sh "github.com/SkadiTheWolf/InfinitumBotty-Go/say_hi"
	"github.com/SkadiTheWolf/InfinitumBotty-Go/lib"
	"github.com/SkadiTheWolf/InfinitumBotty-Go/test"
)

func main() {
	c, err := ircc.NewIrcConnection("irc.libera.chat:6667", "BottyGoDev", "faust-bot")

	lib.CheckErr(err, "Connection Failed")

	//h := sh.NewSayHiMessageHandler(c)
	testMod := test.NewTestMessageHandler(c)

	c.Run(&testMod)

}
