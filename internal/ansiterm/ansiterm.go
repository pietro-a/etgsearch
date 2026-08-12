package ansiterm

import (
	"os"

	"golang.org/x/term"
)

const (
	Reset = "\033[0m"

	Bold          = "\033[1m"
	Italic        = "\033[3m"
	Underline     = "\033[4m"
	Inverted      = "\033[7m"
	Strikethrough = "\033[9m"

	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	Gray    = "\033[37m"
	White   = "\033[97m"

	DeleteLastLine = "\033[1A\033[K"
)

func WaitForKey() (rune, error) {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return 0, err
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	var buf [1]byte
	_, err = os.Stdin.Read(buf[:])

	return rune(buf[0]), err
}
