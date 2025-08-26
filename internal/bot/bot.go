package bot

import (
    "os"
    "fmt"
    "sync"

    "github.com/bwmarrin/discordgo"
	"github.com/jereme-yang/os-bot/internal/utils"
)

var (
	BotToken string
    queue      []string
    queueMutex sync.Mutex
)

func Run() {
    dg, err := discordgo.New("Bot " + BotToken)
    if err != nil {
        fmt.Println("error creating Discord session,", err)
        return
    }

    ohQueueChannel := os.Getenv("OH_QUEUE_CHANNEL")

    dg.AddHandler(func(s *discordgo.Session, vs *discordgo.VoiceStateUpdate) {
        queueMutex.Lock()
        defer queueMutex.Unlock()

        // User joins the OH queue
        if vs.ChannelID == ohQueueChannel && (vs.BeforeUpdate == nil || vs.BeforeUpdate.ChannelID != ohQueueChannel) {
            if !utils.Contains(queue, vs.UserID) {
                queue = append(queue, vs.UserID)
            }
            utils.ReassignNicknames(s, vs.GuildID, queue)
        }

        // User leaves the OH queue
        if (vs.BeforeUpdate != nil && vs.BeforeUpdate.ChannelID == ohQueueChannel) && vs.ChannelID != ohQueueChannel {
            queue = utils.Remove(queue, vs.UserID)
            utils.RemoveQueueNumber(s, vs.GuildID, vs.UserID)
            utils.ReassignNicknames(s, vs.GuildID, queue)
        }
    })

    err = dg.Open()
    if err != nil {
        fmt.Println("error opening connection,", err)
        return
    }
    fmt.Println("Bot is now running. Press CTRL-C to exit.")
    select {}
}
