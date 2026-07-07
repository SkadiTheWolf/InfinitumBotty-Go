package irc_connection

import (
	"bufio"
	"fmt"
	"net"
	"regexp"
)

type IrcConnection struct {
	connection net.Conn
	address    string
	nick       string
	channel    string
	reader     *bufio.Reader
}

type ircMessageHandler interface {
	Handle(string) error
}

func (c *IrcConnection) Run(rest ...ircMessageHandler) error {
	r, _ := regexp.Compile("^PING :([^\n]+)\n")
	defer c.connection.Close()
	for {
		for _, h := range rest {
			msg, err := c.reader.ReadString('\n')
			if err != nil {
				return err
			}
			if len(msg) > 0 {
				fmt.Printf(msg)
			}
			err = h.Handle(msg)
			if err != nil {
				return err
			}

			matches := r.FindStringSubmatch(msg)
			if len(matches) > 1 {
				c.Say("PONG " + matches[1])
			}
		}
	}
}

func (c *IrcConnection) Say(msg string) {
	fmt.Println(msg)
	fmt.Fprintf(c.connection, fmt.Sprintf("%s\n", msg))
}

func (c *IrcConnection) ChannelSay(msg string) {
	c.Say("PRIVMSG #" + c.channel + " :" + msg)
}

func NewIrcConnection(address string, nick string, channel string) (IrcConnection, error) {
	connection := IrcConnection{}
	connection.address = address
	connection.channel = channel
	connection.nick = nick
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return connection, err
	}
	connection.connection = conn
	readBuf := bufio.NewReader(connection.connection)

	connection.reader = readBuf
	connection.Say(fmt.Sprintf("NICK %s", connection.nick))
	connection.Say(fmt.Sprintf("USER InfinitumBottyDev 0 * %s", connection.nick))
	connection.Say(fmt.Sprintf("JOIN #%s", connection.channel))
	connection.Say(fmt.Sprintf("PRIVMSG #%s :I am here!", connection.channel))

	return connection, nil
}
