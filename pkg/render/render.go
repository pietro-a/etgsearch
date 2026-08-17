package render

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/pietro-a/etgsearch/internal/ansiterm"
	"github.com/pietro-a/etgsearch/internal/msg"
	"github.com/pietro-a/etgsearch/internal/util"
)

const (
	DefaultPageSize = 10 // Page size used for pagination
)

const (
	msgDimSizeTpl  = "%vx%v, %.2f MB"
	msgDimTpl      = "%vx%v"
	msgSizeTpl     = "%.2f MB"
	msgPhotoTpl    = "Photo: %v"
	msgGalleryTpl  = "Photos: %v (%v)"
	msgImageTpl    = "Image: %v"
	msgVideoTpl    = "Video: %v (%v)"
	msgAudioTpl    = "Audio: %v (%v)"
	msgVoiceTpl    = "Voice message: %v (%v)"
	msgDocumentTpl = "Document: %v (%v)"

	msgUnknownMimeType = "unknown"
)

var (
	msgDateTpl    = "\u252c" + strings.Repeat("\u2500", 4) + "\u2524 " + ansiterm.Bold + "%v" + ansiterm.Reset + " \u251c" + strings.Repeat("\u2500", 50) + "\n"
	msgChannelTpl = "\u2514\u2500 %v\n"
	msgMediaTpl   = ansiterm.Inverted + " %v " + ansiterm.Reset + "\n\n"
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
			message := msgList[midx]
			fmt.Printf(msgDateTpl, message.Date.Local().Format(time.DateTime))
			ct := fmt.Sprintf("%v", message.ChannelID)
			if channel := message.Channel; channel != nil {
				var title string
				if channel.Title != nil {
					title = *channel.Title
				}
				ct = fmt.Sprintf("[@%v] %v", channel.Username, title)
			}
			fmt.Printf(msgChannelTpl, ct)
			if media := message.Media; media != nil && len(*media) > 0 {
				var mediaStr string
				switch (*media)[0].Type {
				case msg.MediaPhoto:
					if len(*media) == 1 {
						var sizeStr string
						sizeStr = fmt.Sprintf(msgDimSizeTpl, util.GetPtr((*media)[0].Width), util.GetPtr((*media)[0].Height), float64(util.GetPtr((*media)[0].Size))/1024/1024)
						mediaStr = fmt.Sprintf(msgPhotoTpl, sizeStr)
					} else {
						sizeList := make([]string, 0, len(*media))
						for _, m := range *media {
							var sizeStr string
							sizeStr = fmt.Sprintf(msgDimTpl, util.GetPtr(m.Width), util.GetPtr(m.Height))
							sizeList = append(sizeList, sizeStr)
						}
						mediaStr = fmt.Sprintf(msgGalleryTpl, len(*media), strings.Join(sizeList, ", "))
					}
				case msg.MediaImage:
					var sizeStr string
					sizeStr = fmt.Sprintf(msgDimSizeTpl, util.GetPtr((*media)[0].Width), util.GetPtr((*media)[0].Height), float64(util.GetPtr((*media)[0].Size))/1024/1024)
					mediaStr = fmt.Sprintf(msgImageTpl, sizeStr)
				case msg.MediaVideo:
					var sizeStr string
					sizeStr = fmt.Sprintf(msgDimSizeTpl, util.GetPtr((*media)[0].Width), util.GetPtr((*media)[0].Height), float64(util.GetPtr((*media)[0].Size))/1024/1024)
					mediaStr = fmt.Sprintf(msgVideoTpl, (*(*media)[0].Duration).String(), sizeStr)
				case msg.MediaAudio:
					var sizeStr string
					sizeStr = fmt.Sprintf(msgSizeTpl, float64(util.GetPtr((*media)[0].Size))/1024/1024)
					mediaStr = fmt.Sprintf(msgAudioTpl, (*(*media)[0].Duration).String(), sizeStr)
				case msg.MediaVoice:
					var sizeStr string
					sizeStr = fmt.Sprintf(msgSizeTpl, float64(util.GetPtr((*media)[0].Size))/1024/1024)
					mediaStr = fmt.Sprintf(msgVoiceTpl, (*(*media)[0].Duration).String(), sizeStr)
				case msg.MediaDocument:
					var sizeStr string
					sizeStr = fmt.Sprintf(msgSizeTpl, float64(util.GetPtr((*media)[0].Size))/1024/1024)
					var mimeType string
					if (*media)[0].MimeType == nil {
						mimeType = msgUnknownMimeType
					} else {
						mimeType = *(*media)[0].MimeType
					}
					mediaStr = fmt.Sprintf(msgDocumentTpl, mimeType, sizeStr)
				}
				fmt.Printf(msgMediaTpl, mediaStr)
			} else {
				fmt.Println()
			}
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
