package render

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/pietro-a/etgsearch/internal/ansiterm"
	"github.com/pietro-a/etgsearch/internal/msg"
)

const (
	DefaultPageSize = 10 // Page size used for pagination
)

var (
	msgDateTpl    = "\u252c" + strings.Repeat("\u2500", 4) + "\u2524 " + ansiterm.Bold + "%v" + ansiterm.Reset + " \u251c" + strings.Repeat("\u2500", 50) + "\n"
	msgChannelTpl = "\u2514\u2500 %v\n\n"
	msgPageTpl    = "\u2514" + strings.Repeat("\u2500", 3) + ansiterm.Inverted + " Page %v / %v " + ansiterm.Reset + strings.Repeat("\u2500", 3) +
		ansiterm.Inverted + " Press Space to continue, q to quit " + ansiterm.Reset + strings.Repeat("\u2500", 3) + "\n"
)

func RenderAsMessageList(msgList []*msg.Message, pageSize int) {
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}

	var pgDone bool
	pgNum := int(math.Ceil(float64(len(msgList)) / float64(pageSize)))
msgListDone:
	for pg := range pgNum {
		for i := 0; i < pageSize; i++ {
			midx := pg*pageSize + i
			if midx == len(msgList)-1 {
				pgDone = true
			}
			if midx >= len(msgList) {
				break msgListDone
			}
			msg := msgList[midx]
			fmt.Printf(msgDateTpl, msg.Date.Local().Format(time.DateTime))
			ct := fmt.Sprintf("%v", msg.ChannelID)
			if msg.Channel != nil {
				ct = fmt.Sprintf("[@%v] %v", msg.Channel.Username, msg.Channel.Title)
			}
			fmt.Printf(msgChannelTpl, ct)
			fmt.Printf("%v\n\n", msgList[midx].Message)
		}
		if !pgDone {
			fmt.Printf(msgPageTpl, pg+1, pgNum)
		pager:
			for {
				if k, err := ansiterm.WaitForKey(); err == nil {
					switch k {
					case ' ':
						break pager
					case 'q', 'Q':
						break msgListDone
					}
				}
			}
			fmt.Printf(ansiterm.DeleteLastLine)
		}
	}
}

func RenderAsJSON(msgList []*msg.Message) error {
	b, err := json.Marshal(msgList)
	if err != nil {
		return err
	}

	fmt.Println(string(b))

	return nil
}
