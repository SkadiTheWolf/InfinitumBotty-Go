package test

import (
	"regexp"

	ircc "github.com/SkadiTheWolf/InfinitumBotty-Go/irc_connection"
)

type TestMessageHandler struct {
	IrcConn ircc.IrcConnection
}

func NewTestMessageHandler(c ircc.IrcConnection) TestMessageHandler {
	return TestMessageHandler{IrcConn: c}
}

func (t *TestMessageHandler) TestHandle(msg string) error {
	saidTest, _ := regexp.MatchString("test", msg)
	if saidTest {
		t.IrcConn.ChannelSay("Test failed successfully")
	}
	return nil
}
